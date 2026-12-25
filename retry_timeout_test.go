package openai_test

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/auth"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/realtime"
)

func TestRetryWaitUsesCallerContext(t *testing.T) {
	for _, tt := range []struct {
		name              string
		websocket, cancel bool
	}{{"HTTP", false, false}, {"caller cancels", false, true}, {"WebSocket auth", true, false}} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				secondHandshake := errors.New("second handshake reached")
				attempts := 0
				transport := retryDelayRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
					if req.URL.Host == "auth.openai.com" {
						return rootWorkloadResponse(http.StatusOK, `{"access_token":"synthetic-bearer","expires_in":3600}`), nil
					}
					attempts++
					res := &http.Response{Request: req, StatusCode: http.StatusNoContent, Body: http.NoBody}
					time.Sleep(750 * time.Millisecond)
					if attempts == 1 {
						res.StatusCode = http.StatusTooManyRequests
						if tt.websocket {
							res.StatusCode = http.StatusUnauthorized
						}
						res.Header = http.Header{"Retry-After": {"2"}}
						if tt.cancel {
							time.AfterFunc(time.Second, cancel)
						}
					}
					if tt.websocket && attempts == 2 {
						return nil, secondHandshake
					}
					return res, nil
				})
				start := time.Now()
				client := openai.NewClient(option.WithAPIKey("test"), option.WithBaseURL("https://api.openai.com/v1"),
					option.WithMaxRetries(1), option.WithRequestTimeout(time.Second), option.WithHTTPClient(&http.Client{Transport: transport}))
				var err, wantErr error
				if tt.websocket {
					// Authentication normally requests an immediate retry. Restore the
					// server delay from caller middleware after the rejection.
					provider := &mockSubjectTokenProvider{token: "synthetic-subject", tokenType: auth.SubjectTokenTypeJWT}
					_, err = client.Realtime.Connect(ctx, realtime.RealtimeConnectionOptions{},
						option.WithAPIKey(""),
						option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
							res, nextErr := next(req)
							if res != nil {
								res.Header.Del("Retry-After-Ms")
							}
							return res, nextErr
						}),
						option.WithWorkloadIdentity(testWorkloadIdentity(provider)))
					wantErr = secondHandshake
				} else {
					err = client.Post(ctx, "models", nil, nil)
				}
				wantAttempts, wantElapsed := 2, 3500*time.Millisecond

				if tt.cancel {
					wantAttempts, wantElapsed, wantErr = 1, 1750*time.Millisecond, context.Canceled
				}
				if !errors.Is(err, wantErr) || attempts != wantAttempts || time.Since(start) != wantElapsed {
					t.Fatalf("got %d attempts in %s, error %v", attempts, time.Since(start), err)
				}
			})
		})
	}
}

func TestRateLimitAttemptTimeoutDuringDeadlineRejection(t *testing.T) {
	clearOpenAIEnvironment(t)
	for _, tc := range []struct {
		name          string
		delay         string
		maxDelay      time.Duration
		notifications int
		cancel        bool
		nativeTimeout bool
		shortBody     string
	}{
		{name: "immediate", delay: "90"},
		{name: "delay limit", delay: "90", maxDelay: 30 * time.Second},
		{name: "Flex default limit", delay: "300"},
		{name: "after callback", delay: "4", notifications: 1},
		{name: "caller canceled", delay: "90", maxDelay: 30 * time.Second, cancel: true},
		{name: "HTTP client timeout", delay: "90", nativeTimeout: true},
		{name: "HTTP client timeout after callback", delay: "4", notifications: 1, nativeTimeout: true},
		{name: "caller canceled before HTTP client timeout", delay: "90", nativeTimeout: true, cancel: true},
		{name: "premature EOF", delay: "90", shortBody: `{"error":`},
		{name: "premature EOF before callback", delay: "4", notifications: 1, shortBody: `{"error":{"code":"untrusted"}}`},
		{name: "caller canceled before premature EOF", delay: "90", shortBody: `{"error":`, cancel: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var ctx context.Context
				var cancel context.CancelFunc
				if tc.delay == "300" {
					ctx, cancel = context.WithCancel(t.Context())
				} else {
					ctx, cancel = context.WithTimeout(t.Context(), 10*time.Second)
				}
				defer cancel()
				if tc.cancel {
					time.AfterFunc(500*time.Millisecond, cancel)
				}
				conn, server := net.Pipe()
				defer func() { _ = conn.Close() }()
				go func() {
					defer func() { _ = server.Close() }()
					if _, err := http.ReadRequest(bufio.NewReader(server)); err != nil {
						t.Error(err)
						return
					}
					prefix := `{"error":`
					if tc.shortBody != "" {
						prefix = tc.shortBody
					}
					_, _ = io.WriteString(server, "HTTP/1.1 429 Too Many Requests\r\n"+
						"Retry-After: "+tc.delay+"\r\nX-Request-ID: limited\r\nContent-Length: 100\r\n\r\n"+prefix)
					if tc.shortBody != "" {
						if tc.cancel {
							cancel()
						}
						return
					}
					// The attempt expires before the rest of the body arrives.
					_, _ = io.Copy(io.Discard, server)
				}()
				transport := &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
					return conn, nil
				}}
				if tc.shortBody != "" {
					transport.MaxConnsPerHost = 1
				}
				defer transport.CloseIdleConnections()
				httpClient := &http.Client{Transport: transport}
				if tc.nativeTimeout {
					httpClient.Timeout = time.Second
				}
				notifications := 0
				var finished option.CallFinishedEvent
				client := openai.NewClient(
					option.WithBaseURL("http://127.0.0.1/v1"),
					option.WithHTTPClient(httpClient),
					option.WithOnRetry(func(context.Context, option.RetryEvent) {
						notifications++
						time.Sleep(7 * time.Second)
					}),
					option.WithOnCallFinished(func(_ context.Context, event option.CallFinishedEvent) { finished = event }),
				)
				var options []option.RequestOption
				if !tc.nativeTimeout {
					options = append(options, option.WithRequestTimeout(time.Second))
				}
				if tc.maxDelay != 0 {
					options = append(options, option.WithMaxRetryDelay(tc.maxDelay))
				}
				_, err := client.Models.List(ctx, options...)
				if tc.cancel {
					if !errors.Is(err, context.Canceled) || notifications != 0 || finished.AttemptsSent != 1 {
						t.Fatalf("expected caller cancellation, got %v, %+v", err, finished)
					}
					return
				}
				var apiErr *openai.Error
				if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.Response.Header.Get("X-Request-ID") != "limited" {
					t.Fatalf("expected the original 429, got %v", err)
				}
				if tc.notifications == 0 || tc.shortBody != "" {
					want := `{"error":`
					if tc.shortBody != "" {
						want = ""
					}
					data, readErr := io.ReadAll(apiErr.Response.Body)
					if readErr != nil || string(data) != want || apiErr.Code != "" {
						t.Fatalf("unexpected partial error: %q, %v", data, readErr)
					}
				}
				if notifications != tc.notifications || finished.RequestID != "limited" || finished.StatusCode != 429 || finished.StopReason != "retry_delay_exceeded" ||
					finished.AttemptsSent != 1 || finished.TotalWait != 0 || ctx.Err() != nil {
					t.Fatalf("unexpected stop: %+v", finished)
				}
			})
		})
	}
}

func TestRetryExpiredAttempt(t *testing.T) {
	for _, tt := range []struct {
		name               string
		body               io.ReadCloser
		timeouts, attempts int
		err                error
	}{
		{"success", nil, 1, 2, nil},
		{"exhausted", nil, 2, 2, context.DeadlineExceeded},
		{"nonreplayable", io.NopCloser(strings.NewReader("payload")), 1, 1, context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				attempts := 0
				transport := retryDelayRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
					attempts++
					if attempts <= tt.timeouts {
						<-req.Context().Done()
						return nil, req.Context().Err()
					}
					return &http.Response{Request: req, StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
				})
				client := openai.NewClient(option.WithAPIKey("test"), option.WithBaseURL("https://api.openai.com/v1"),
					option.WithMaxRetries(1), option.WithRequestTimeout(time.Second), option.WithHTTPClient(&http.Client{Transport: transport}))
				if err := client.Post(context.Background(), "models", tt.body, nil); !errors.Is(err, tt.err) || attempts != tt.attempts {
					t.Fatalf("got %d attempts, error %v", attempts, err)
				}
			})
		})
	}
}

type slowRetryClose struct{ io.ReadCloser }

func (b slowRetryClose) Close() error {
	time.Sleep(60 * time.Millisecond)
	return b.ReadCloser.Close()
}

func TestRateLimitWaitAfterClosingTheResponse(t *testing.T) {
	clearOpenAIEnvironment(t)
	for _, tc := range []struct {
		name            string
		observed, date  bool
		budget, elapsed time.Duration
	}{
		{"date", false, true, 9050 * time.Millisecond, 9 * time.Second},
		{"date with observer", true, true, 9050 * time.Millisecond, 9 * time.Second},
		{"relative", false, false, 9050 * time.Millisecond, 60 * time.Millisecond},
		{"relative with observer", true, false, 9050 * time.Millisecond, 60 * time.Millisecond},
		{"relative with more time", true, false, 9100 * time.Millisecond, 9060 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				ctx, cancel := context.WithTimeout(t.Context(), tc.budget)
				defer cancel()
				sends := 0
				client := openai.NewClient(option.WithHTTPClient(retryDoer(func(_ *http.Request) (*http.Response, error) {
					sends++
					if sends == 1 {
						res := retryResponse(429, `{"error":{"code":"rate_limit_exceeded"}}`)
						res.Header.Set("X-Request-ID", "limited")
						res.Header.Set("Retry-After", "9")
						if tc.date {
							res.Header.Set("Retry-After", start.Add(9*time.Second).UTC().Format(http.TimeFormat))
						}
						res.Body = slowRetryClose{res.Body}
						return res, nil
					}
					return retryResponse(200, `{"data":[]}`), nil
				})))
				var opts []option.RequestOption
				var planned time.Duration
				if tc.observed {
					opts = append(opts, option.WithOnRetry(func(_ context.Context, event option.RetryEvent) {
						planned = event.PlannedDelay
					}))
				}
				_, err := client.Models.List(ctx, opts...)
				if tc.elapsed == 60*time.Millisecond {
					var limited *openai.Error
					if !errors.As(err, &limited) || limited.StatusCode != 429 || limited.Response.Header.Get("X-Request-ID") != "limited" ||
						sends != 1 || time.Since(start) != 60*time.Millisecond || planned != 0 {
						t.Fatalf("sends=%d elapsed=%s planned=%s error=%v", sends, time.Since(start), planned, err)
					}
					return
				}
				if err != nil || sends != 2 || time.Since(start) != tc.elapsed || tc.observed && planned != tc.elapsed-60*time.Millisecond {
					t.Fatalf("sends=%d elapsed=%s planned=%s error=%v", sends, time.Since(start), planned, err)
				}
			})
		})
	}
}

func TestRateLimitRetryRequiresTimeBeforeDeadline(t *testing.T) {
	clearOpenAIEnvironment(t)
	for _, tc := range []struct {
		name                     string
		budget                   float64
		delay                    int
		retry                    bool
		milliseconds, dateFormat string
		callback                 time.Duration
		slowBody                 bool
		middleware               bool
		maxDelay                 time.Duration
	}{
		{name: "10 seconds left", budget: 11, delay: 90},
		{name: "backoff without hint", budget: 1.01},
		{name: "backoff with invalid hint", budget: 1.01, milliseconds: "invalid"},
		{name: "backoff after observer", budget: 2, callback: 990 * time.Millisecond},
		{name: "wait would end at deadline", budget: 91, delay: 90},
		{name: "invalid milliseconds", budget: 11, delay: 90, milliseconds: "1_0"},
		{name: "HTTP date", budget: 11, delay: 90, milliseconds: "0x1p2", dateFormat: http.TimeFormat},
		{name: "obsolete HTTP date", budget: 11, delay: 90, milliseconds: "NaN", dateFormat: time.ANSIC},
		{name: "time for another attempt", budget: 100, delay: 90, retry: true},
		{name: "slow observer", budget: 11, delay: 4, callback: 7 * time.Second},
		{name: "date after observer", budget: 11, delay: 9, dateFormat: http.TimeFormat, callback: 2 * time.Second, retry: true},
		{name: "date reached in observer", budget: 11, delay: 9, dateFormat: http.TimeFormat, callback: 9 * time.Second, retry: true},
		{name: "seconds after observer", budget: 11, delay: 9, callback: 2 * time.Second},
		{name: "slow interrupted body", budget: 11, delay: 4, slowBody: true, retry: true},
		{name: "slow body with middleware", budget: 11, delay: 4, slowBody: true, middleware: true, retry: true},
		{name: "milliseconds take precedence", budget: 11, delay: 90, milliseconds: "25", retry: true},
		{name: "Flex with longer retry limit", budget: 310, delay: 300, maxDelay: 5 * time.Minute, retry: true},
		{name: "Flex with shorter retry limit", budget: 310, delay: 300, maxDelay: 2 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), time.Duration(tc.budget*float64(time.Second)))
				defer cancel()
				delay := time.Duration(tc.delay) * time.Second
				body := `{"error":{"code":"rate_limit_exceeded","message":"try later"}}`
				var opts []option.RequestOption
				code := "rate_limit_exceeded"
				if tc.middleware {
					opts = append(opts, option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
						return next(req)
					}))
				}
				if tc.delay == 300 {
					body = `{"error":{"code":"flex_unavailable","type":"resource_unavailable","message":"try later"}}`
					code = "flex_unavailable"
					opts = append(opts, option.WithMaxRetryDelay(tc.maxDelay))
				}
				var retries []option.RetryEvent
				var finished []option.CallFinishedEvent
				sends := 0
				client := openai.NewClient(
					option.WithRequestTimeout(2*time.Second),
					option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
						sends++
						if sends == 1 {
							time.Sleep(time.Second)
							res := retryResponse(429, body)
							// A cancellable response permits saving the complete error
							// before releasing the connection to a slow callback.
							if tc.callback > 0 {
								res.Request = req
							}
							if tc.delay > 0 {
								res.Header.Set("Retry-After", strconv.Itoa(tc.delay))
							}
							if tc.dateFormat != "" {
								res.Header.Set("Retry-After", time.Now().Add(delay).UTC().Format(tc.dateFormat))
							}
							if tc.milliseconds != "" {
								res.Header.Set("Retry-After-Ms", tc.milliseconds)
							}
							res.Header.Set("X-Request-ID", "limited")
							if tc.slowBody {
								res.Body = io.NopCloser(readerFunc(func([]byte) (int, error) {
									time.Sleep(20 * time.Second)
									return 0, io.ErrUnexpectedEOF
								}))
							}
							return res, nil
						}
						res := retryResponse(200, `{"data":[]}`)
						res.Header.Set("X-Request-ID", "recovered")
						return res, nil
					})),
					option.WithOnRetry(func(_ context.Context, e option.RetryEvent) {
						retries = append(retries, e)
						time.Sleep(tc.callback)
					}),
					option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { finished = append(finished, e) }),
				)
				page, err := client.Models.List(ctx, opts...)
				if len(finished) != 1 {
					t.Fatalf("got %d completions", len(finished))
				}
				f := finished[0]
				if tc.retry {
					source := "retry-after"
					if tc.milliseconds == "25" {
						delay, source = 25*time.Millisecond, "retry-after-ms"
					}
					wait := delay
					if tc.dateFormat != "" {
						wait -= tc.callback
					}
					if err != nil || page == nil || sends != 2 || len(retries) != 1 ||
						f.Outcome != "success" || f.RequestID != "recovered" || f.StatusCode != 200 ||
						f.AttemptsSent != 2 || f.RetriesSent != 1 || f.TotalWait != wait || f.Elapsed != time.Second+tc.callback+wait {
						t.Fatalf("retry: %v, %+v", err, f)
					}
					e := retries[0]
					if e.CallID == "" || e.CallID != f.CallID || e.RequestID != "limited" || e.StatusCode != 429 ||
						e.DelaySource != source || e.ServerDelay == nil || *e.ServerDelay != delay || e.PlannedDelay != delay {
						t.Fatalf("unexpected wait: %+v", e)
					}
					return
				}
				var apiErr *openai.Error
				if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.Code != code ||
					apiErr.Response.Header.Get("X-Request-ID") != "limited" {
					t.Fatalf("expected original 429, got %v", err)
				}
				contents, readErr := io.ReadAll(apiErr.Response.Body)
				if readErr != nil || string(contents) != body {
					t.Fatal("error response body was lost")
				}
				expectedRetries := 0
				if tc.callback > 0 {
					expectedRetries = 1
				}
				if sends != 1 || len(retries) != expectedRetries || f.Outcome != "error" || f.StopReason != "retry_delay_exceeded" ||
					f.RequestID != "limited" || f.StatusCode != 429 || f.AttemptsSent != 1 || f.RetriesSent != 0 ||
					f.TotalWait != 0 || f.Elapsed != time.Second+tc.callback {
					t.Fatalf("unexpected stop: %+v", f)
				}
			})
		})
	}
}

func TestRateLimitDeadlineDuringX509Renewal(t *testing.T) {
	clearOpenAIEnvironment(t)
	t.Setenv("OPENAI_BASE_URL", "https://mtls.api.openai.com/v1/")
	for _, tc := range []struct {
		name         string
		budget       time.Duration
		maxDelay     time.Duration
		initial      bool
		afterTimeout int // issuer wait in seconds after a middleware timeout
		unhinted     int
		second503    bool
		last         bool
		unobserved   bool
		recover      bool
		cancel       bool
	}{
		{name: "issuer wait cannot fit", budget: 10 * time.Second, maxDelay: 2 * time.Minute},
		{name: "no observer", budget: 10 * time.Second, unobserved: true},
		{name: "last retry", last: true, budget: 10 * time.Second},
		{name: "last retry no observer", last: true, budget: 10 * time.Second, unobserved: true},
		{name: "issuer cap alone", budget: 2 * time.Minute},
		{name: "no deadline"},
		{name: "caller canceled", budget: 10 * time.Second, cancel: true},
		{name: "short issuer wait", budget: 10 * time.Second, recover: true},
		{name: "issuer backoff cannot fit", unhinted: 429, budget: 1010 * time.Millisecond},
		{name: "issuer backoff recovery", unhinted: 429, budget: 2 * time.Second, recover: true},
		{name: "issuer 503 backoff cannot fit", unhinted: 503, budget: 1010 * time.Millisecond},
		{name: "issuer 503 recovery", unhinted: 503, budget: 2 * time.Second, recover: true},
		{name: "issuer interrupted read backoff cannot fit", unhinted: 200, budget: 1010 * time.Millisecond},
		{name: "issuer interrupted read recovery", unhinted: 200, budget: 2 * time.Second, recover: true},
		{name: "initial issuer refusal", initial: true, budget: 10 * time.Second, maxDelay: 2 * time.Minute},
		{name: "initial unobserved", initial: true, budget: 10 * time.Second, maxDelay: 2 * time.Minute, unobserved: true},
		{name: "initial issuer recovery", initial: true, budget: 10 * time.Second, recover: true},
		{name: "initial issuer then 503", initial: true, second503: true, budget: 10 * time.Second, maxDelay: 2 * time.Minute},
		{name: "initial issuer then 503 recovery", initial: true, second503: true, budget: 100 * time.Second, maxDelay: 2 * time.Minute, recover: true},
		{name: "initial cancellation", initial: true, budget: 10 * time.Second, cancel: true},
		{name: "middleware timeout before token", initial: true, afterTimeout: 5, budget: 3 * time.Second},
		{name: "middleware timeout unobserved", initial: true, afterTimeout: 5, budget: 3 * time.Second, unobserved: true},
		{name: "middleware timeout with larger cap", initial: true, afterTimeout: 10, budget: 10 * time.Second, maxDelay: time.Minute},
		{name: "middleware timeout recovery", initial: true, afterTimeout: 5, budget: 10 * time.Second, recover: true},
		{name: "middleware timeout unobserved recovery", initial: true, afterTimeout: 5, budget: 10 * time.Second, recover: true, unobserved: true},
		{name: "middleware timeout cancellation", initial: true, afterTimeout: 5, budget: 10 * time.Second, cancel: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config, issuer, api := newX509WorkloadIdentityIntegration(t)
			run := func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				if tc.budget > 0 {
					var stop context.CancelFunc
					ctx, stop = context.WithTimeout(ctx, tc.budget)
					defer stop()
				}
				var exchanges, sends atomic.Int32
				priorSends := int32(1)
				if tc.initial {
					priorSends = 0
				}
				issuer.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					exchange := exchanges.Add(1)
					if tc.second503 && exchange == 2 {
						w.Header().Set("X-Request-ID", "issuer")
						w.Header().Set("Retry-After", "90")
						w.WriteHeader(503)
						return
					}
					if exchange == priorSends+1 {
						if tc.cancel && tc.afterTimeout == 0 {
							cancel()
						}
						w.Header().Set("X-Request-ID", "issuer")
						status := 429
						if tc.unhinted != 0 {
							status = tc.unhinted
							if status == 200 {
								w.Header().Set("Content-Length", "100")
							}
						} else if tc.second503 {
							w.Header().Set("Retry-After", "1")
						} else if tc.afterTimeout != 0 {
							w.Header().Set("Retry-After", strconv.Itoa(tc.afterTimeout))
						} else {
							w.Header().Set("Retry-After", "90")
							if tc.recover {
								w.Header().Set("Retry-After-Ms", "1")
							}
						}
						w.WriteHeader(status)
						_, _ = io.WriteString(w, `{"error":"issuer detail"}`)
						return
					}
					// The token expires during the API's one-second wait.
					_, _ = io.WriteString(w, `{"access_token":"synthetic-token","token_type":"Bearer","issued_token_type":"urn:ietf:params:oauth:token-type:access_token","expires_in":1}`)
				})
				const body = `{"error":{"code":"rate_limit_exceeded","message":"try later"}}`
				api.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					if sends.Add(1) == 1 && !tc.initial {
						w.Header().Set("X-Request-ID", "first")
						w.Header().Set("Retry-After", "1")
						w.WriteHeader(429)
						_, _ = io.WriteString(w, body)
						return
					}
					w.Header().Set("X-Request-ID", "last")
					_, _ = io.WriteString(w, `{"data":[]}`)
				})
				opts := []option.RequestOption{option.WithX509WorkloadIdentity(config)}
				if tc.afterTimeout != 0 {
					first := true
					opts = append(opts, option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
						if first {
							first = false
							return nil, context.DeadlineExceeded
						}
						return next(r)
					}))
					if tc.cancel {
						defer time.AfterFunc(time.Second, cancel).Stop()
					}
				}
				if tc.last {
					opts = append(opts, option.WithMaxRetries(1))
				}
				if tc.maxDelay > 0 {
					opts = append(opts, option.WithMaxRetryDelay(tc.maxDelay))
				}
				var finished option.CallFinishedEvent
				var retry option.RetryEvent
				notifications := 0
				if !tc.unobserved {
					opts = append(opts,
						option.WithOnRetry(func(_ context.Context, e option.RetryEvent) {
							retry = e
							notifications++
						}),
						option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { finished = e }),
					)
				}
				client := openai.NewClient(opts...)
				page, err := client.Models.List(ctx)
				wantExchanges := priorSends + 1
				issuerStatus := "429"
				if tc.second503 {
					wantExchanges++
					issuerStatus = "503"
					wantElapsed := time.Second
					if tc.recover {
						wantElapsed += 90 * time.Second
					}
					if finished.Elapsed != wantElapsed || finished.TotalWait != 0 {
						t.Fatalf("incorrect issuer wait: %+v", finished)
					}
				}
				if tc.unhinted != 0 {
					wantElapsed := time.Second
					if tc.recover {
						wantElapsed += 25 * time.Millisecond
					}
					if finished.Elapsed != wantElapsed || finished.TotalWait != time.Second {
						t.Fatalf("incorrect API or issuer wait: %+v", finished)
					}
				}
				wantNotifications := int(priorSends)
				if tc.afterTimeout != 0 && !tc.unobserved {
					wantNotifications++
					elapsed := retry.PlannedDelay
					if tc.recover {
						elapsed += time.Duration(tc.afterTimeout) * time.Second
					} else if tc.cancel {
						elapsed = time.Second
					}
					if retry.Attempt != 0 || retry.Reason != "timeout" || finished.Elapsed != elapsed || finished.TotalWait != retry.PlannedDelay {
						t.Fatalf("unexpected wait before first API send: %v, %+v, %+v", err, retry, finished)
					}
				}
				if !tc.unobserved && (notifications != wantNotifications || finished.AttemptsSent != int(sends.Load())) {
					t.Fatalf("unexpected API attempts: %d retries, %+v", notifications, finished)
				}
				if tc.recover {
					if err != nil || page == nil || sends.Load() != priorSends+1 || exchanges.Load() != wantExchanges+1 || !tc.unobserved && finished.RequestID != "last" {
						t.Fatalf("token renewal failed: %v, %+v", err, finished)
					}
					return
				}
				if sends.Load() != priorSends || exchanges.Load() != wantExchanges {
					t.Fatalf("unexpected API sends or exchanges: %d, %d", sends.Load(), exchanges.Load())
				}
				if tc.initial {
					if finished.StatusCode != 0 || finished.RequestID != "" || finished.RetriesSent != 0 || finished.TotalWait != retry.PlannedDelay {
						t.Fatalf("issuer counted as an API response: %+v", finished)
					}
					if tc.cancel {
						if !errors.Is(err, context.Canceled) || finished.Outcome != "cancelled" {
							t.Fatalf("expected cancellation, got %v, %+v", err, finished)
						}
					} else if ctx.Err() != nil || err == nil || err.Error() != "X.509 token exchange failed with HTTP status "+issuerStatus {
						t.Fatalf("expected the sanitized issuer error, got %v", err)
					}
					return
				}
				var apiErr *openai.Error
				switch {
				case tc.cancel:
					if !errors.Is(err, context.Canceled) || finished.Outcome != "cancelled" || finished.StatusCode != 429 || finished.RequestID != "first" {
						t.Fatalf("expected cancellation, got %v, %+v", err, finished)
					}
				case tc.budget == 0 || tc.budget > 90*time.Second:
					if err == nil || errors.As(err, &apiErr) || ctx.Err() != nil {
						t.Fatalf("expected the issuer error, got %v", err)
					}
				default:
					if ctx.Err() != nil || !errors.As(err, &apiErr) || apiErr.Code != "rate_limit_exceeded" ||
						apiErr.StatusCode != 429 || apiErr.Response.Header.Get("X-Request-ID") != "first" {
						t.Fatalf("expected the original API 429, got %v", err)
					}
					data, readErr := io.ReadAll(apiErr.Response.Body)
					if readErr != nil || string(data) != body || apiErr.Response.Request.Header.Get("Authorization") != "" {
						t.Fatal("original sanitized error was lost")
					}
					if !tc.unobserved && (finished.StatusCode != 429 || finished.RequestID != "first" || finished.StopReason != "retry_delay_exceeded") {
						t.Fatalf("unexpected stop: %+v", finished)
					}
				}
			}
			if tc.unhinted != 0 || tc.second503 || tc.last || tc.afterTimeout != 0 {
				// Close idle sockets so only the client timers advance the virtual clock.
				issuer.server.Config.SetKeepAlivesEnabled(false)
				api.server.Config.SetKeepAlivesEnabled(false)
				issued := time.Now()
				synctest.Test(t, func(t *testing.T) {
					// The loopback servers minted their TLS certificates on the real clock.
					time.Sleep(time.Until(issued))
					run(t)
				})
			} else {
				run(t)
			}
		})
	}
}

func TestRateLimitDeadlineSurvivesPreDispatchTimeout(t *testing.T) {
	clearOpenAIEnvironment(t)
	for _, kind := range []string{"backoff", "context-free", "large stop", "large recovery", "large terminal", "large callback", "large disabled", "recover", "cancel", "no hint", "no body", "no body on stop", "dispatched"} {
		t.Run(kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancel()
				sends, setups := 0, 0
				message := strings.Repeat("x", 128<<10)
				bytesRead := 0
				var retries []option.RetryEvent
				var end option.CallFinishedEvent
				client := openai.NewClient(
					option.WithMaxRetries(2),
					option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
						setups++
						if setups == 2 && kind != "dispatched" {
							if kind == "cancel" {
								cancel()
							}
							if kind == "backoff" || kind == "context-free" || kind == "large stop" {
								time.Sleep(5500 * time.Millisecond)
							}
							return nil, context.DeadlineExceeded
						}
						return next(req)
					}),
					option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
						sends++
						if sends == 1 {
							response := retryResponse(429, `{"error":{"code":"rate_limit_exceeded","message":"`+message+`"}}`)
							response.Header.Set("X-Request-ID", "limited")
							response.Request = req
							if strings.HasPrefix(kind, "large ") {
								// A decoded body can exceed its wire length. Even a
								// parseable prefix isn't a complete saved response.
								response.ContentLength = 512
								padding := readerFunc(func(p []byte) (int, error) {
									for i := range p {
										p[i] = ' '
									}
									return len(p), nil
								})
								body := io.MultiReader(response.Body, io.LimitReader(padding, 8<<20))
								response.Body = io.NopCloser(readerFunc(func(p []byte) (int, error) {
									n, err := body.Read(p)
									bytesRead += n
									return n, err
								}))
								if kind == "large terminal" {
									response.Header.Set("X-Should-Retry", "false")
								}
							}
							if kind == "context-free" {
								response.Request = req.WithContext(context.Background())
								response.Body = io.NopCloser(readerFunc(func([]byte) (int, error) {
									t.Fatal("unexpected read of a context-free response")
									return 0, io.EOF
								}))
							}
							if kind != "no hint" {
								response.Header.Set("Retry-After", "4")
							}
							if kind == "no body" {
								response.Body = nil
							}
							if kind == "no body on stop" {
								response.Header.Set("Retry-After", "90")
								response.Body = nil
							}
							return response, nil
						}
						if kind == "dispatched" {
							time.Sleep(5500 * time.Millisecond)
							return nil, context.DeadlineExceeded
						}
						return retryResponse(200, `{"data":[]}`), nil
					})),
					option.WithOnRetry(func(_ context.Context, event option.RetryEvent) {
						retries = append(retries, event)
						if kind == "large callback" || kind == "large disabled" {
							time.Sleep(7 * time.Second)
						}
					}),
					option.WithOnCallFinished(func(_ context.Context, event option.CallFinishedEvent) { end = event }),
				)
				var opts []option.RequestOption
				switch kind {
				case "large callback", "cancel":
					opts = append(opts, option.WithMaxSavedErrorBytes(9<<20))
				case "large disabled", "large terminal":
					opts = append(opts, option.WithMaxSavedErrorBytes(0))
				}
				_, err := client.Models.List(ctx, opts...)
				if kind != "large terminal" && kind != "large callback" && bytesRead > 4<<20+1 {
					t.Fatalf("read %d optional bytes", bytesRead)
				}
				switch kind {
				case "large callback":
					var apiErr *openai.Error
					if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.Code != "rate_limit_exceeded" ||
						apiErr.Message != message || bytesRead <= 8<<20 || sends != 1 || len(retries) != 1 ||
						end.RequestID != "limited" || end.StopReason != "retry_delay_exceeded" || end.TotalWait != 0 {
						t.Fatal("late callback lost the original error")
					}
					if n, readErr := io.Copy(io.Discard, apiErr.Response.Body); readErr != nil || n != int64(bytesRead) {
						t.Fatal("saved response body is incomplete")
					}
				case "large terminal":
					var apiErr *openai.Error
					if !errors.As(err, &apiErr) || apiErr.Code != "rate_limit_exceeded" || apiErr.Message != message ||
						bytesRead <= 8<<20 || sends != 1 || len(retries) != 0 || end.RequestID != "limited" {
						t.Fatal("ordinary error response was not preserved")
					}
				case "context-free", "no body on stop", "large stop", "large disabled":
					var apiErr *openai.Error
					if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.Code != "" ||
						apiErr.Response.Header.Get("X-Request-ID") != "limited" ||
						end.RequestID != "limited" || end.StopReason != "retry_delay_exceeded" || sends != 1 {
						t.Fatalf("expected original 429 metadata, saw %v, sends=%d end=%+v", err, sends, end)
					}
					if kind == "no body on stop" && (len(retries) != 0 || end.TotalWait != 0) {
						t.Fatalf("unexpected retry: notices=%v end=%+v", retries, end)
					}
					if kind == "large disabled" && (bytesRead != 0 || len(retries) != 1) {
						t.Fatal("optional read was disabled")
					}
					if kind == "large stop" {
						data, readErr := io.ReadAll(apiErr.Response.Body)
						if readErr != nil || len(data) != 0 || len(retries) != 1 {
							t.Fatal("oversized optional copy should preserve only response metadata")
						}
					}
				case "backoff":
					var apiErr *openai.Error
					if !errors.As(err, &apiErr) || apiErr.Code != "rate_limit_exceeded" || apiErr.Message != message ||
						end.RequestID != "limited" || end.StopReason != "retry_delay_exceeded" ||
						sends != 1 || len(retries) != 1 || end.TotalWait != 4*time.Second {
						t.Fatalf("expected original 429, saw %v, sends=%d notices=%v end=%+v", err, sends, retries, end)
					}
				case "dispatched":
					if !errors.Is(err, context.DeadlineExceeded) || sends != 2 || end.AttemptsSent != 2 || end.RequestID != "" {
						t.Fatalf("expected the new transport failure, got %v, %+v", err, end)
					}
				case "cancel":
					if !errors.Is(err, context.Canceled) || sends != 1 {
						t.Fatalf("expected caller cancellation, saw %v sends=%d", err, sends)
					}
				default:
					if err != nil || sends != 2 || len(retries) != 2 || retries[1].DelaySource != "backoff" {
						t.Fatalf("expected recovery, saw %v notices=%v sends=%d", err, retries, sends)
					}
				}
			})
		})
	}
}

func TestRateLimitRejectsNegativeSavedErrorAllowance(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected negative allowance to panic")
		}
	}()
	option.WithMaxSavedErrorBytes(-1)
}

func TestRateLimitReleasesSharedTransportBeforeBackoff(t *testing.T) {
	clearOpenAIEnvironment(t)
	for _, during := range []string{"backoff", "callback", "wrapped transport callback", "wrapped without request", "delegating doer callback", "delegating doer without request"} {
		t.Run(during, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancel()
				transport := &http.Transport{
					MaxConnsPerHost: 1,
					DialContext: func(context.Context, string, string) (net.Conn, error) {
						conn, server := net.Pipe()
						go func() {
							defer func() { _ = server.Close() }()
							req, err := http.ReadRequest(bufio.NewReader(server))
							if err != nil {
								t.Error(err)
								return
							}
							if req.URL.Path == "/independent" {
								_, _ = io.WriteString(server, "HTTP/1.1 204 No Content\r\nConnection: close\r\n\r\n")
								return
							}
							_, _ = io.WriteString(server, "HTTP/1.1 429 Too Many Requests\r\nRetry-After: 4\r\n"+
								"X-Request-ID: limited\r\nContent-Length: 100\r\n\r\n"+`{"error":`)
							_, _ = io.Copy(io.Discard, server)
						}()
						return conn, nil
					},
				}
				defer transport.CloseIdleConnections()
				httpClient := &http.Client{Transport: transport}
				if during == "wrapped transport callback" {
					httpClient.Transport = retryDelayRoundTripperFunc(transport.RoundTrip)
				}
				if during == "wrapped without request" || during == "delegating doer without request" {
					httpClient.Transport = retryDelayRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
						res, err := transport.RoundTrip(req)
						if res != nil {
							res.Request = nil
						}
						return res, err
					})
				}
				// Another request must be able to use the single connection slot
				// while this call is waiting, even if the first body never ends.
				slot := make(chan error, 1)
				probeSlot := func() {
					probe, stop := context.WithTimeout(ctx, time.Second)
					defer stop()
					req, err := http.NewRequestWithContext(probe, "GET", "http://127.0.0.1/independent", nil)
					if err == nil {
						var res *http.Response
						res, err = httpClient.Do(req)
						if err == nil {
							_ = res.Body.Close()
						}
					}
					slot <- err
				}
				var policy option.RequestOption
				if during != "backoff" {
					policy = option.WithOnRetry(func(context.Context, option.RetryEvent) {
						probeSlot()
						time.Sleep(7 * time.Second)
					})
				} else {
					time.AfterFunc(time.Second, probeSlot)
					policy = option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
						if req.Header.Get("X-Stainless-Retry-Count") == "1" {
							time.Sleep(5500 * time.Millisecond)
							return nil, context.DeadlineExceeded
						}
						return next(req)
					})
				}
				httpOption := option.WithHTTPClient(httpClient)
				if during == "delegating doer callback" || during == "delegating doer without request" {
					httpOption = option.WithHTTPClient(retryDoer(httpClient.Do))
				}
				client := openai.NewClient(option.WithBaseURL("http://127.0.0.1/v1"), httpOption, policy)
				maxRetries := 1
				if during == "backoff" {
					maxRetries = 2
				}
				_, err := client.Models.List(ctx, option.WithMaxRetries(maxRetries))
				if probeErr := <-slot; probeErr != nil {
					t.Fatalf("connection held during %s: %v", during, probeErr)
				}
				var apiErr *openai.Error
				if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.Response.Header.Get("X-Request-ID") != "limited" || ctx.Err() != nil {
					t.Fatalf("expected original status and ID, got %v", err)
				}
			})

		})
	}
}
