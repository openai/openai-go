package requestconfig

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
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
				cfg := newBodyCloseRequestConfig(t, nil)
				cfg.Request = cfg.Request.WithContext(ctx)
				cfg.Request.Method = http.MethodGet
				cfg.RequestTimeout = time.Second
				cfg.MaxRetries = 1
				attempts := 0
				cfg.Middlewares = []middleware{func(req *http.Request, _ middlewareNext) (*http.Response, error) {
					attempts++
					res := &http.Response{Request: req, StatusCode: http.StatusNoContent, Body: http.NoBody}
					time.Sleep(750 * time.Millisecond)
					if attempts == 1 {
						res.StatusCode = http.StatusUnauthorized
						res.Header = http.Header{"Retry-After": {"2"}, "X-Should-Retry": {"true"}}
						if tt.cancel {
							time.AfterFunc(time.Second, cancel)
						}
					}
					return res, nil
				}}
				start := time.Now()
				var err error
				if tt.websocket {
					cfg.InstallRequestRetryScope(true)
					req, client, prepErr := cfg.PrepareWebSocket()
					if prepErr != nil {
						t.Fatal(prepErr)
					}
					var res *http.Response
					res, err = client.Do(req)
					if err == nil {
						if closeErr := res.Body.Close(); closeErr != nil {
							t.Fatal(closeErr)
						}
					}
				} else {
					err = cfg.Execute()
				}
				wantAttempts, wantElapsed := 2, 3500*time.Millisecond
				var wantErr error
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
				cfg := newBodyCloseRequestConfig(t, tt.body)
				cfg.MaxRetries = 1
				cfg.RequestTimeout = time.Second
				attempts := 0
				cfg.Middlewares = []middleware{func(req *http.Request, _ middlewareNext) (*http.Response, error) {
					attempts++
					if attempts <= tt.timeouts {
						<-req.Context().Done()
						return nil, req.Context().Err()
					}
					return &http.Response{Request: req, StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
				}}
				if err := cfg.Execute(); !errors.Is(err, tt.err) || attempts != tt.attempts {
					t.Fatalf("got %d attempts, error %v", attempts, err)
				}
			})
		})
	}
}
