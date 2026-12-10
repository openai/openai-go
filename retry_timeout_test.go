package openai_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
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
