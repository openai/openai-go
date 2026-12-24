package openai_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/auth"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"
)

type retryDoer func(*http.Request) (*http.Response, error)

func (do retryDoer) Do(r *http.Request) (*http.Response, error) { return do(r) }

func retryResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestRetryObserverSequence(t *testing.T) {
	clearOpenAIEnvironment(t)
	synctest.Test(t, func(t *testing.T) {
		var retries []option.RetryEvent
		var finished []option.CallFinishedEvent
		var wire []string
		client := openai.NewClient(
			option.WithAPIKey("secret-key"),
			option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
				i := len(wire)
				if i != len(retries) || i >= 3 {
					t.Fatalf("unexpected send %d after %d notifications", i+1, len(retries))
				}
				wire = append(wire, fmt.Sprint(req.Header, req.URL))
				res := retryResponse([]int{429, 503, 200}[i], `{"data":[],"private":"secret-body"}`)
				res.Header.Set("X-Request-Id", fmt.Sprintf("req_%d", i+1))
				res.Header.Set("Set-Cookie", "secret-cookie")
				res.Header.Set("Retry-After", "0.5")
				res.Header.Set("Retry-After-Ms", []string{"0", "invalid", ""}[i])
				return res, nil
			})),
			option.WithOnRetry(func(_ context.Context, e option.RetryEvent) {
				retries = append(retries, e)
				time.Sleep(time.Second) // Callback time must be excluded from TotalWait.
				panic("observer failure")
			}),
			option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) {
				finished = append(finished, e)
				panic("observer failure")
			}),
		)
		page, err := client.Models.List(t.Context(), option.WithQuery("test", "secret-query"))
		if err != nil || page == nil || len(retries) != 2 || len(finished) != 1 {
			t.Fatalf("unexpected outcome: err=%v retries=%d finished=%d", err, len(retries), len(finished))
		}
		f := finished[0]
		if f.CallID == "" || f.StatusCode != 200 || f.RequestID != "req_3" || f.Outcome != "success" || f.StopReason != "success" ||
			f.AttemptsSent != 3 || f.RetriesSent != 2 || f.TotalWait != 500*time.Millisecond || f.Elapsed != 2500*time.Millisecond {
			t.Fatalf("unexpected summary: %+v", f)
		}
		for i, e := range retries {
			want := time.Duration(i) * 500 * time.Millisecond
			if e.CallID != f.CallID || e.Attempt != i+1 || e.NextAttempt != i+2 || e.MaxAttempts != 3 ||
				e.StatusCode != []int{429, 503}[i] || e.RequestID != fmt.Sprintf("req_%d", i+1) || e.Reason != "http" ||
				e.DelaySource != []string{"retry-after-ms", "retry-after"}[i] || e.PlannedDelay != want ||
				e.ServerDelay == nil || *e.ServerDelay != want {
				t.Fatalf("unexpected retry: %+v", e)
			}
		}
		events, err := json.Marshal([]any{retries, finished})
		if err != nil || strings.Contains(string(events), "secret-") || strings.Contains(strings.Join(wire, ""), f.CallID) {
			t.Fatal("unexpected private data in events or local ID on wire")
		}
	})
}

func TestRetryObserverInterruptedWait(t *testing.T) {
	clearOpenAIEnvironment(t)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var summary option.CallFinishedEvent
		sends, waits, completions := 0, 0, 0
		client := openai.NewClient(
			option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
				sends++
				res := retryResponse(429, "")
				res.Header.Set("Retry-After", "30")
				return res, nil
			})),
			option.WithOnRetry(func(_ context.Context, e option.RetryEvent) {
				waits++
				if e.PlannedDelay != 30*time.Second {
					t.Errorf("planned %v", e.PlannedDelay)
				}
				*e.ServerDelay = 0 // A snapshot cannot shorten the actual wait.
				time.AfterFunc(3*time.Second, cancel)
			}),
			option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { completions++; summary = e }),
		)
		_, err := client.Models.List(ctx)
		if !errors.Is(err, context.Canceled) || sends != 1 || waits != 1 || completions != 1 ||
			summary.Outcome != "cancelled" || summary.StopReason != "cancelled" || summary.AttemptsSent != 1 ||
			summary.RetriesSent != 0 || summary.StatusCode != 429 || summary.TotalWait != 3*time.Second {
			t.Fatalf("interrupted wait: %+v, err=%v", summary, err)
		}
	})
}

func TestRetryObserverTerminal(t *testing.T) {
	clearOpenAIEnvironment(t)
	for _, tc := range []struct {
		name, stop                     string
		status, maxRetries             int
		veto, excessive, stream, force bool
	}{
		{name: "disabled", status: 429, stop: "retries_exhausted"},
		{name: "bad request", status: 400, stop: "non_retryable"},
		{name: "server veto", status: 503, maxRetries: 2, veto: true, stop: "non_retryable"},
		{name: "excessive delay", status: 429, maxRetries: 2, excessive: true, stop: "retry_delay_exceeded"},
		{name: "unsafe replay", status: 503, maxRetries: 2, stream: true, stop: "streaming_body"},
		{name: "unsafe rate limit replay", status: 429, maxRetries: 2, stream: true, force: true, stop: "streaming_body"},
		{name: "forced retry disabled", status: 404, force: true, stop: "retries_exhausted"},
		{name: "decode failure", status: 200, maxRetries: 2, stop: "error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var finished []option.CallFinishedEvent
			client := openai.NewClient(
				option.WithMaxRetries(tc.maxRetries),
				option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
					if req.Body != nil {
						_ = req.Body.Close()
					}
					if tc.status == 200 {
						return retryResponse(200, "{"), nil
					}
					res := retryResponse(tc.status, `{"error":{"message":"fixture"}}`)
					if tc.veto {
						res.Header.Set("x-should-retry", "false")
					} else if tc.force {
						res.Header.Set("x-should-retry", "true")
					}
					if tc.excessive {
						res.Header.Set("Retry-After", "300")
					}
					return res, nil
				})),
				option.WithOnRetry(func(context.Context, option.RetryEvent) { t.Error("unexpected wait") }),
				option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) {
					finished = append(finished, e)
					panic("observer failure")
				}),
			)
			var body io.Reader
			if tc.stream {
				body = io.NopCloser(strings.NewReader("stream"))
			}
			var result any
			err := client.Post(t.Context(), "fixture", body, &result)
			var apiErr *openai.Error
			if err == nil || tc.status >= 400 && (!errors.As(err, &apiErr) || apiErr.StatusCode != tc.status) {
				t.Fatalf("expected original error for status %d, got %v", tc.status, err)
			}
			if len(finished) != 1 {
				t.Fatalf("got %d summaries", len(finished))
			}
			f := finished[0]
			if f.Outcome != "error" || f.StopReason != tc.stop || f.StatusCode != tc.status ||
				f.TotalWait != 0 || f.AttemptsSent != 1 || f.RetriesSent != 0 {
				t.Fatalf("unexpected completion: %+v", f)
			}
		})
	}
}

func TestRateLimitBeforeStreamHandoff(t *testing.T) {
	clearOpenAIEnvironment(t)
	for _, tc := range []struct {
		name          string
		initialStatus int
		veto          bool
		oversized     bool
	}{
		{name: "immediate stop", veto: true},
		{name: "oversized request", veto: true, oversized: true},
		{name: "stop after temporary 429", initialStatus: 429, veto: true},
		{name: "stop after explicit retry", initialStatus: 404, veto: true},
		{name: "exhausted after temporary 429", initialStatus: 429},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				sends := 0
				var retries []option.RetryEvent
				var finished []option.CallFinishedEvent
				code := "credit_balance_exhausted"
				body := `{"error":{"code":"credit_balance_exhausted","type":"insufficient_quota","message":"empty"}}`
				if tc.oversized {
					code = "rate_limit_exceeded"
					body = `{"error":{"code":"rate_limit_exceeded","message":"request too large"}}`
				}
				client := openai.NewClient(
					option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
						_ = req.Body.Close()
						sends++
						if sends == 1 && tc.initialStatus != 0 {
							res := retryResponse(tc.initialStatus, `{"error":{"code":"insufficient_quota"}}`)
							if tc.initialStatus == 404 {
								res.Header.Set("X-Should-Retry", "true")
							}
							res.Header.Set("Retry-After-Ms", "25")
							res.Header.Set("Retry-After", "1")
							res.Header.Set("X-Request-ID", "temporary")
							return res, nil
						}
						res := retryResponse(429, body)
						res.Header.Set("X-Request-ID", "final")
						res.Header.Set("X-Should-Retry", "true")
						if tc.veto {
							res.Header.Set("X-Should-Retry", "false")
							res.Header.Set("Retry-After", "300")
						}
						return res, nil
					})),
					option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
					option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { finished = append(finished, e) }),
				)
				maxRetries, stop := 2, "non_retryable"
				if !tc.veto {
					maxRetries, stop = 1, "retries_exhausted"
				}
				stream := client.Responses.NewStreaming(t.Context(), responses.ResponseNewParams{}, option.WithMaxRetries(maxRetries))
				defer func() { _ = stream.Close() }()
				var apiErr *openai.Error
				if !errors.As(stream.Err(), &apiErr) || apiErr.StatusCode != 429 || apiErr.Code != code ||
					apiErr.Response.Header.Get("X-Request-ID") != "final" {
					t.Fatalf("expected original final error, got %v", stream.Err())
				}
				contents, err := io.ReadAll(apiErr.Response.Body)
				if err != nil || string(contents) != body {
					t.Fatal("lost original error body")
				}
				wantSends := 1
				if tc.initialStatus != 0 {
					wantSends++
				}
				if sends != wantSends || len(retries) != sends-1 || len(finished) != 1 {
					t.Fatalf("sends=%d waits=%d completions=%d", sends, len(retries), len(finished))
				}
				f := finished[0]
				if f.StatusCode != 429 || f.RequestID != "final" || f.Outcome != "error" || f.StopReason != stop ||
					f.AttemptsSent != sends || f.RetriesSent != len(retries) || f.TotalWait != time.Duration(len(retries))*25*time.Millisecond {
					t.Fatalf("unexpected summary: %+v", f)
				}
				if len(retries) == 1 && (retries[0].CallID != f.CallID || retries[0].RequestID != "temporary" ||
					retries[0].DelaySource != "retry-after-ms" || retries[0].PlannedDelay != f.TotalWait) {
					t.Fatalf("unexpected wait: %+v", retries[0])
				}
			})
		})
	}
}

func TestRateLimitWithoutRetryAdvice(t *testing.T) {
	clearOpenAIEnvironment(t)
	synctest.Test(t, func(t *testing.T) {
		sends := 0
		var waits []option.RetryEvent
		client := openai.NewClient(
			option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
				sends++
				if sends == 1 {
					return retryResponse(429, `{"error":{"code":"insufficient_quota"}}`), nil
				}
				if sends == 2 {
					res := retryResponse(429, `{"error":{"code":"unknown"}}`)
					res.Header.Set("Retry-After", "invalid")
					res.Header.Set("X-Ratelimit-Reset-Requests", "90s")
					return res, nil
				}
				return retryResponse(200, `{"data":[]}`), nil
			})),
			option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { waits = append(waits, e) }),
		)
		if _, err := client.Models.List(t.Context()); err != nil || sends != 3 || len(waits) != 2 {
			t.Fatalf("expected recovery after two waits, got %d sends, %v", sends, err)
		}
		for i, wait := range waits {
			maxWait := (500 * time.Millisecond) << i
			if wait.DelaySource != "backoff" || wait.ServerDelay != nil || wait.PlannedDelay < maxWait*3/4 || wait.PlannedDelay > maxWait {
				t.Fatalf("unexpected backoff: %+v", wait)
			}
		}
	})
}

func TestRetryObserverTransport(t *testing.T) {
	clearOpenAIEnvironment(t)
	failure := errors.New("private transport error")
	var waits []option.RetryEvent
	var finished []option.CallFinishedEvent
	sends := 0
	client := openai.NewClient(
		option.WithMaxRetryDelay(time.Millisecond),
		option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
			sends++
			if sends == 1 {
				return nil, context.DeadlineExceeded
			}
			return nil, failure
		})),
		option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { waits = append(waits, e) }),
		option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { finished = append(finished, e) }),
	)
	_, err := client.Models.List(t.Context())
	if !errors.Is(err, failure) || len(waits) != 2 || len(finished) != 1 {
		t.Fatal("expected original connection error after two retries")
	}
	for i, e := range waits {
		if e.Reason != []string{"timeout", "connection"}[i] || e.ServerDelay != nil || e.DelaySource != "backoff" ||
			e.PlannedDelay <= 0 || e.PlannedDelay > time.Millisecond || e.RequestID != "" || e.StatusCode != 0 {
			t.Fatalf("unexpected transport wait: %+v", e)
		}
	}
	f := finished[0]
	if f.StopReason != "retries_exhausted" || f.AttemptsSent != 3 || f.RetriesSent != 2 || f.RequestID != "" || f.StatusCode != 0 {
		t.Fatalf("unexpected transport failure: %+v", f)
	}
}

func TestRetryObserverAuthentication(t *testing.T) {
	clearOpenAIEnvironment(t)
	var retries []option.RetryEvent
	var summary option.CallFinishedEvent
	issuer, api := 0, 0
	client := openai.NewClient(
		option.WithMaxRetryDelay(time.Millisecond),
		option.WithWorkloadIdentity(testWorkloadIdentity(&mockSubjectTokenProvider{
			token: "synthetic", tokenType: auth.SubjectTokenTypeJWT,
		})),
		option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
			if req.URL.Host == "auth.openai.com" {
				issuer++
				if issuer == 1 {
					return retryResponse(503, ""), nil
				}
				return retryResponse(200, fmt.Sprintf(`{"access_token":"synthetic-%d","expires_in":3600}`, issuer)), nil
			}
			api++
			if api == 1 {
				return retryResponse(401, ""), nil
			}
			return retryResponse(200, `{"data":[]}`), nil
		})),
		option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
		option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { summary = e }),
	)
	if _, err := client.Models.List(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(retries) != 2 || issuer != 3 || api != 2 || summary.AttemptsSent != 2 || summary.RetriesSent != 1 {
		t.Fatal("token exchanges must not count as API dispatches")
	}
	for i, e := range retries {
		if e.Reason != "authentication" || e.Attempt != i || e.NextAttempt != i+1 || e.ServerDelay != nil ||
			e.StatusCode != []int{0, 401}[i] || e.CallID != summary.CallID {
			t.Fatalf("unexpected authentication retry: %+v", e)
		}
	}
}

func TestRetryObserverOverrides(t *testing.T) {
	clearOpenAIEnvironment(t)
	var inheritedRetry, inheritedFinish, localRetry, localFinish int
	sends := 0
	client := openai.NewClient(
		option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
			sends++
			if sends%2 == 1 {
				res := retryResponse(429, "")
				res.Header.Set("Retry-After", "0")
				return res, nil
			}
			return retryResponse(200, `{"data":[]}`), nil
		})),
		option.WithOnRetry(func(context.Context, option.RetryEvent) { inheritedRetry++ }),
		option.WithOnCallFinished(func(context.Context, option.CallFinishedEvent) { inheritedFinish++ }),
	)
	for _, opts := range [][]option.RequestOption{
		{option.WithOnRetry(func(context.Context, option.RetryEvent) { localRetry++ })},
		{option.WithOnCallFinished(func(context.Context, option.CallFinishedEvent) { localFinish++ })},
		{option.WithOnRetry(nil), option.WithOnCallFinished(nil)},
	} {
		if _, err := client.Models.List(t.Context(), opts...); err != nil {
			t.Fatal(err)
		}
	}
	if inheritedRetry != 1 || inheritedFinish != 1 || localRetry != 1 || localFinish != 1 || sends != 6 {
		t.Fatal("overrides must be independent and scoped to one request")
	}
}

func TestRetryObserverBeforeDispatch(t *testing.T) {
	clearOpenAIEnvironment(t)
	var finished []option.CallFinishedEvent
	client := openai.NewClient(
		option.WithMaxRetries(0),
		option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
			if req.Context().Err() == nil {
				t.Fatal("unexpected live dispatch")
			}
			return nil, req.Context().Err()
		})),
		option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { finished = append(finished, e) }),
	)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.Models.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if err := client.Post(t.Context(), "fixture", make(chan int), nil); err == nil {
		t.Fatal("expected serialization error")
	}
	if err := client.Post(t.Context(), "fixture", make(chan int), nil, option.WithOnCallFinished(nil)); err == nil {
		t.Fatal("expected serialization error even with completion disabled")
	}
	failure := errors.New("middleware stopped request")
	_, err := client.Models.List(t.Context(), option.WithMiddleware(func(*http.Request, option.MiddlewareNext) (*http.Response, error) {
		return nil, failure
	}))
	if !errors.Is(err, failure) || len(finished) != 3 {
		t.Fatalf("unexpected middleware result or event count: %v, %d", err, len(finished))
	}
	for i, f := range finished {
		if f.Outcome != []string{"cancelled", "error", "error"}[i] || f.AttemptsSent != 0 || f.RetriesSent != 0 || f.TotalWait != 0 {
			t.Fatalf("unexpected pre-dispatch event: %+v", f)
		}
	}
}

func TestRetryObserverHandoff(t *testing.T) {
	clearOpenAIEnvironment(t)
	var finished []option.CallFinishedEvent
	client := openai.NewClient(
		option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
			if req.Body != nil {
				_ = req.Body.Close()
			}
			res := retryResponse(200, "data: {\n\n")
			res.Header.Set("Content-Type", "text/event-stream")
			return res, nil
		})),
		option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { finished = append(finished, e) }),
	)
	var raw *http.Response
	if err := client.Get(t.Context(), "fixture", nil, &raw); err != nil || len(finished) != 1 {
		t.Fatalf("expected completion at raw handoff: %v", err)
	}
	_ = raw.Body.Close()
	stream := client.Responses.NewStreaming(t.Context(), responses.ResponseNewParams{})
	defer func() { _ = stream.Close() }()
	if len(finished) != 2 {
		t.Fatal("missing completion at stream handoff")
	}
	if stream.Next() || stream.Err() == nil || len(finished) != 2 {
		t.Fatal("a late SSE decoding error must not replay or finish twice")
	}
	for _, f := range finished {
		if f.Outcome != "success" || f.AttemptsSent != 1 || f.RetriesSent != 0 || f.TotalWait != 0 {
			t.Fatalf("unexpected handoff: %+v", f)
		}
	}
}

func TestRetryObserverConcurrentPages(t *testing.T) {
	clearOpenAIEnvironment(t)
	var ids sync.Map
	client := openai.NewClient(
		option.WithHTTPClient(retryDoer(func(r *http.Request) (*http.Response, error) {
			if r.URL.Query().Get("after") == "" {
				return retryResponse(200, `{"data":[{"id":"job-1"}],"has_more":true}`), nil
			}
			return retryResponse(200, `{"data":[{"id":"job-2"}],"has_more":false}`), nil
		})),
		option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) {
			if _, duplicate := ids.LoadOrStore(e.CallID, true); duplicate || e.CallID == "" || e.AttemptsSent != 1 {
				t.Errorf("unexpected page summary: %+v", e)
			}
		}),
	)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			pager := client.FineTuning.Jobs.ListAutoPaging(t.Context(), openai.FineTuningJobListParams{})
			for pager.Next() {
			}
			if err := pager.Err(); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	count := 0
	ids.Range(func(_, _ any) bool { count++; return true })
	if count != 8 {
		t.Fatalf("got %d call IDs for eight pages", count)
	}
}

func TestRetryObserverMiddlewareBeforeAuthentication(t *testing.T) {
	clearOpenAIEnvironment(t)
	var retries []option.RetryEvent
	var calls int
	nested := openai.NewClient(
		option.WithMaxRetries(0),
		option.WithWorkloadIdentity(auth.WorkloadIdentity{}),
		option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
			t.Fatal("invalid nested credentials must fail before dispatch")
			return nil, nil
		})),
	)
	client := openai.NewClient(
		option.WithMaxRetries(3),
		option.WithMaxRetryDelay(time.Millisecond),
		option.WithMiddleware(func(req *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
			calls++
			switch calls {
			case 1:
				// A nested call without observers must not mark this attempt.
				if _, err := nested.Models.List(req.Context()); err == nil {
					t.Fatal("expected nested credential failure")
				}
				return nil, context.DeadlineExceeded
			case 2:
				return nil, errors.New("synthetic connection failure")
			case 3:
				response := retryResponse(http.StatusUnauthorized, "")
				response.Header.Set("X-Should-Retry", "true")
				response.Header.Set("Retry-After-Ms", "0")
				return response, nil
			default:
				return retryResponse(http.StatusOK, `{"data":[]}`), nil
			}
		}),
		option.WithWorkloadIdentity(testWorkloadIdentity(&mockSubjectTokenProvider{
			token: "synthetic", tokenType: auth.SubjectTokenTypeJWT,
		})),
		option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
			t.Fatal("caller middleware must short-circuit authentication and dispatch")
			return nil, nil
		})),
		option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
	)
	if _, err := client.Models.List(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(retries) != 3 {
		t.Fatalf("expected three middleware retries, got %d", len(retries))
	}
	for i, reason := range []string{"timeout", "connection", "http"} {
		if retries[i].Reason != reason || retries[i].Attempt != 0 {
			t.Fatalf("expected %s before dispatch, got %+v", reason, retries[i])
		}
	}
	if e := retries[2]; e.DelaySource != "retry-after-ms" || e.ServerDelay == nil || *e.ServerDelay != 0 {
		t.Fatalf("lost the middleware's delay hint: %+v", e)
	}
}

func TestRetryObserverBodyReadCancellationCause(t *testing.T) {
	clearOpenAIEnvironment(t)
	cause := errors.New("synthetic shutdown")
	for _, tc := range []struct {
		name    string
		readErr error
		want    string
	}{
		{"custom cause", cause, "cancelled"},
		{"context error", context.Canceled, "cancelled"},
		{"independent failure", io.ErrUnexpectedEOF, "error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			var finished []option.CallFinishedEvent
			client := openai.NewClient(
				option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
					response := retryResponse(http.StatusOK, "")
					response.Body = io.NopCloser(readerFunc(func([]byte) (int, error) {
						cancel(cause)
						return 0, tc.readErr
					}))
					return response, nil
				})),
				option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { finished = append(finished, e) }),
			)
			_, err := client.Models.List(ctx)
			if !errors.Is(err, tc.readErr) {
				t.Fatal("lost the response body error")
			}
			if len(finished) != 1 || finished[0].Outcome != tc.want || finished[0].StopReason != tc.want || finished[0].AttemptsSent != 1 {
				t.Fatalf("unexpected completion: %+v", finished)
			}
		})
	}
}

func TestRetryObserverAuthenticationInitialization(t *testing.T) {
	clearOpenAIEnvironment(t)
	var retries []option.RetryEvent
	client := openai.NewClient(
		option.WithMaxRetries(1),
		option.WithMaxRetryDelay(time.Millisecond),
		option.WithWorkloadIdentity(auth.WorkloadIdentity{}),
		option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
			t.Fatal("invalid workload identity must fail before dispatch")
			return nil, nil
		})),
		option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
	)
	if _, err := client.Models.List(t.Context()); err == nil {
		t.Fatal("expected invalid workload identity")
	}
	if len(retries) != 1 || retries[0].Reason != "authentication" || retries[0].Attempt != 0 {
		t.Fatalf("unexpected initialization retry: %+v", retries)
	}
}

type retryTimeoutProvider struct{ calls int }

func (*retryTimeoutProvider) TokenType() auth.SubjectTokenType { return auth.SubjectTokenTypeJWT }

func (p *retryTimeoutProvider) GetToken(ctx context.Context, _ auth.HTTPDoer) (string, error) {
	p.calls++
	if p.calls == 1 {
		short, cancel := context.WithTimeout(ctx, time.Millisecond)
		defer cancel()
		<-short.Done()
		return "", short.Err()
	}
	return "synthetic", nil
}

func TestRetryObserverRecoveredProviderTimeout(t *testing.T) {
	for _, tc := range []struct{ transport, result string }{
		{"http.Client", "wrapped"}, {"http.Client", "context"}, {"http.Client", "joined"},
		{"custom doer", "wrapped"}, {"custom doer", "context"}, {"custom doer", "joined"},
		{"custom doer", "normalized"},
	} {
		t.Run(tc.transport+"/"+tc.result, func(t *testing.T) {
			clearOpenAIEnvironment(t)
			synctest.Test(t, func(t *testing.T) {
				provider := &retryTimeoutProvider{}
				var retries []option.RetryEvent
				sends := 0
				do := func(req *http.Request) (*http.Response, error) {
					if req.URL.Host == "auth.openai.com" {
						return retryResponse(http.StatusOK, `{"access_token":"synthetic","expires_in":3600}`), nil
					}
					sends++
					if sends == 1 {
						if tc.result == "normalized" {
							return nil, fmt.Errorf("client timeout: %w", context.DeadlineExceeded)
						}
						<-req.Context().Done()
						return nil, req.Context().Err()
					}
					return retryResponse(http.StatusOK, `{"data":[]}`), nil
				}
				httpClient := option.WithHTTPClient(retryDoer(do))
				if tc.transport == "http.Client" {
					httpClient = option.WithHTTPClient(&http.Client{Transport: retryDelayRoundTripperFunc(do)})
				}
				client := openai.NewClient(
					httpClient, option.WithMaxRetries(1), option.WithRequestTimeout(time.Second),
					option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
						res, err := next(req)
						if errors.Is(err, context.DeadlineExceeded) && req.Context().Err() == nil {
							// Recover the provider timeout within the same SDK attempt.
							res, err = next(req)
							if !errors.Is(err, context.DeadlineExceeded) {
								t.Fatal("expected the API deadline to expire after token recovery")
							}
							switch tc.result {
							case "normalized":
								if req.Context().Err() != nil {
									t.Fatal("expected the SDK request context to remain live")
								}
								return res, context.DeadlineExceeded
							case "context":
								return res, req.Context().Err()
							case "joined":
								return res, errors.Join(err, context.Cause(req.Context()))
							default:
								return res, fmt.Errorf("middleware: %w", err)
							}
						}
						return res, err
					}),
					option.WithWorkloadIdentity(testWorkloadIdentity(provider)),
					option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
				)
				if _, err := client.Models.List(t.Context()); err != nil {
					t.Fatal(err)
				}
				if provider.calls != 2 || sends != 2 || len(retries) != 1 || retries[0].Reason != "timeout" || retries[0].Attempt != 1 {
					t.Fatalf("token calls %d, API sends %d, retries %+v", provider.calls, sends, retries)
				}
			})
		})
	}
}

func TestRetryObserverRecoveredUnauthorizedResponse(t *testing.T) {
	for want, wantSends := range map[string]int{"timeout": 3, "http": 2} {
		t.Run(want, func(t *testing.T) {
			clearOpenAIEnvironment(t)
			var retries []option.RetryEvent
			sends := 0
			client := openai.NewClient(
				option.WithMaxRetryDelay(time.Millisecond),
				option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
					res, err := next(req)
					if err != nil || res == nil || res.StatusCode != http.StatusUnauthorized {
						return res, err
					}
					_ = res.Body.Close()
					if want == "http" {
						r := retryResponse(http.StatusUnauthorized, "")
						r.Header.Set("X-Should-Retry", "true")
						r.Header.Set("Retry-After-Ms", "0")
						return r, nil
					}
					return next(req)
				}),
				option.WithWorkloadIdentity(testWorkloadIdentity(&mockSubjectTokenProvider{
					token: "synthetic", tokenType: auth.SubjectTokenTypeJWT,
				})),
				option.WithHTTPClient(retryDoer(func(req *http.Request) (*http.Response, error) {
					if req.URL.Host == "auth.openai.com" {
						return retryResponse(200, `{"access_token":"synthetic","expires_in":3600}`), nil
					}
					sends++
					switch sends {
					case 1:
						return retryResponse(http.StatusUnauthorized, ""), nil
					case 2:
						if want == "timeout" {
							return nil, context.DeadlineExceeded
						}
					}
					return retryResponse(http.StatusOK, `{"data":[]}`), nil
				})),
				option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
			)
			if _, err := client.Models.List(t.Context()); err != nil {
				t.Fatal(err)
			}
			if sends != wantSends || len(retries) != 1 || retries[0].Reason != want || retries[0].Attempt != 1 {
				t.Fatalf("unexpected retry after middleware recovered a 401: %+v", retries)
			}
		})
	}
}

func checkDirectRefreshRetry(t *testing.T, opts ...option.RequestOption) {
	t.Helper()
	var retries []option.RetryEvent
	var summary option.CallFinishedEvent
	client := openai.NewClient(append(opts,
		option.WithMaxRetries(1), option.WithMaxRetryDelay(time.Millisecond),
		option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
		option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) { summary = e }),
	)...)
	if _, err := client.Models.List(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(retries) != 1 || retries[0].Reason != "authentication" || retries[0].Attempt != 1 ||
		retries[0].StatusCode != 0 || summary.AttemptsSent != 2 || summary.RetriesSent != 1 {
		t.Fatalf("unexpected retry after failed token refresh: %+v, summary %+v", retries, summary)
	}
}

func TestRetryObserverDirectRefresh(t *testing.T) {
	clearOpenAIEnvironment(t)
	identity, err := auth.NewWorkloadIdentityAuth(testWorkloadIdentity(&mockSubjectTokenProvider{
		token: "synthetic", tokenType: auth.SubjectTokenTypeJWT,
	}))
	if err != nil {
		t.Fatal(err)
	}
	exchanges, sends := 0, 0
	issuer := retryDoer(func(*http.Request) (*http.Response, error) {
		exchanges++
		if exchanges == 2 {
			return retryResponse(http.StatusServiceUnavailable, ""), nil
		}
		return retryResponse(http.StatusOK, fmt.Sprintf(`{"access_token":"synthetic-%d","expires_in":3600}`, exchanges)), nil
	})
	checkDirectRefreshRetry(t,
		option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			return auth.WorkloadIdentityMiddleware(identity, issuer, req, next)
		}),
		option.WithHTTPClient(retryDoer(func(*http.Request) (*http.Response, error) {
			sends++
			if sends == 1 {
				return retryResponse(http.StatusUnauthorized, ""), nil
			}
			return retryResponse(http.StatusOK, `{"data":[]}`), nil
		})),
	)
	if exchanges != 3 || sends != 2 {
		t.Fatalf("token exchanges %d, API sends %d", exchanges, sends)
	}
}

func TestRetryObserverDirectX509Refresh(t *testing.T) {
	clearOpenAIEnvironment(t)
	config, issuer, api := newX509WorkloadIdentityIntegration(t)
	identity, err := auth.NewX509WorkloadIdentityAuth(config)
	if err != nil {
		t.Fatal(err)
	}
	var exchanges, sends atomic.Int32
	issuer.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := exchanges.Add(1)
		if n == 2 {
			// Suppress the issuer's internal retry so the SDK observes the refresh failure.
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, x509IntegrationTokenResponse(fmt.Sprintf("synthetic-direct-%d", n)))
	})
	api.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if sends.Add(1) == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"data":[]}`)
	})
	checkDirectRefreshRetry(t,
		option.WithBaseURL("https://mtls.api.openai.com/v1/"),
		option.WithHTTPClient(config.Transport),
		option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			return auth.X509WorkloadIdentityMiddleware(identity, config.Transport, req, next)
		}),
	)
	if exchanges.Load() != 3 || sends.Load() != 2 {
		t.Fatalf("token exchanges %d, API sends %d", exchanges.Load(), sends.Load())
	}
}

func TestRetryObserverAuthenticationInCustomDoer(t *testing.T) {
	checkCustomClientAuthentication(t, false)
}

func TestRetryObserverAuthenticationAfterURLRedaction(t *testing.T) {
	checkCustomClientAuthentication(t, true)
}

func checkCustomClientAuthentication(t *testing.T, redactURL bool) {
	t.Helper()
	clearOpenAIEnvironment(t)
	identity, err := auth.NewWorkloadIdentityAuth(testWorkloadIdentity(&mockSubjectTokenProvider{
		token: "synthetic", tokenType: auth.SubjectTokenTypeJWT,
	}))
	if err != nil {
		t.Fatal(err)
	}
	exchanges, sends := 0, 0
	issuer := retryDoer(func(*http.Request) (*http.Response, error) {
		exchanges++
		if exchanges == 1 {
			return retryResponse(http.StatusServiceUnavailable, ""), nil
		}
		return retryResponse(http.StatusOK, `{"access_token":"synthetic","expires_in":3600}`), nil
	})
	do := func(req *http.Request) (*http.Response, error) {
		return auth.WorkloadIdentityMiddleware(identity, issuer, req, func(*http.Request) (*http.Response, error) {
			sends++
			return retryResponse(http.StatusOK, `{"data":[]}`), nil
		})
	}
	if redactURL {
		redactions := 0
		checkDirectRefreshRetry(t,
			option.WithHTTPClient(&http.Client{Transport: retryDelayRoundTripperFunc(do)}),
			option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
				res, err := next(req)
				var urlErr *url.Error
				if errors.As(err, &urlErr) {
					redactions++
					return res, urlErr.Err
				}
				return res, err
			}),
		)
		if redactions != 1 {
			t.Fatalf("expected one redacted issuer error, got %d", redactions)
		}
	} else {
		checkDirectRefreshRetry(t, option.WithHTTPClient(retryDoer(do)))
	}
	if exchanges != 2 || sends != 1 {
		t.Fatalf("token exchanges %d, API sends %d", exchanges, sends)
	}
}
