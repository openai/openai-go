package consumer_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"sync/atomic"
	"testing"
	"time"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

// The caller, middleware and SDK can each retry independently. Each SDK call
// has its own budget, and httptrace still sees every underlying HTTP request.
func TestRetryHooksComposeWithMiddlewareAndHTTPTrace(t *testing.T) {
	var requests, writes atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch requests.Add(1) {
		case 1:
			w.WriteHeader(http.StatusServiceUnavailable)
		case 2, 3:
			w.Header().Set("Retry-After-Ms", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"error":{"message":"retry later"}}`)
		default:
			_, _ = io.WriteString(w, `{"data":[]}`)
		}
	}))
	defer server.Close()

	var waits []option.RetryEvent
	var calls []option.CallFinishedEvent
	trace := &httptrace.ClientTrace{
		WroteRequest: func(httptrace.WroteRequestInfo) { writes.Add(1) },
	}
	checkContext := func(ctx context.Context) {
		t.Helper()
		if _, ok := ctx.Deadline(); ok || ctx.Err() != nil || httptrace.ContextClientTrace(ctx) != trace {
			t.Error("observer lost the caller's trace or inherited an attempt timeout")
		}
	}
	models := openai.NewModelService(
		option.WithBaseURL(server.URL),
		option.WithHTTPClient(server.Client()),
		option.WithMaxRetries(1),
		option.WithRequestTimeout(10*time.Second),
		option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			res, err := next(req)
			if err != nil || res.StatusCode != http.StatusServiceUnavailable {
				return res, err
			}
			_ = res.Body.Close()
			return next(req.Clone(req.Context()))
		}),
		option.WithOnRetry(func(ctx context.Context, e option.RetryEvent) {
			checkContext(ctx)
			waits = append(waits, e)
		}),
		option.WithOnCallFinished(func(ctx context.Context, e option.CallFinishedEvent) {
			checkContext(ctx)
			calls = append(calls, e)
		}),
	)
	ctx := httptrace.WithClientTrace(context.Background(), trace)
	// The first call exhausts the SDK budget. The caller can still match the
	// original API error and decide whether to make a new call.
	_, err := models.List(ctx)
	var apiErr *openai.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected rate limit error, got %v", err)
	}
	if _, err := models.List(ctx, option.WithMaxRetries(0)); err != nil {
		t.Fatal(err)
	}
	if writes.Load() != 4 || requests.Load() != 4 || len(calls) != 2 || len(waits) != 1 {
		t.Fatalf("writes=%d requests=%d calls=%d waits=%d", writes.Load(), requests.Load(), len(calls), len(waits))
	}
	w := waits[0]
	if w.Attempt != 1 || w.NextAttempt != 2 || w.MaxAttempts != 2 || w.StatusCode != 429 || w.CallID != calls[0].CallID {
		t.Fatalf("middleware replay changed the SDK retry budget: %+v", w)
	}
	if calls[0].StopReason != "retries_exhausted" || calls[1].Outcome != "success" ||
		calls[0].AttemptsSent != 2 || calls[0].RetriesSent != 1 || calls[1].AttemptsSent != 1 ||
		calls[1].RetriesSent != 0 || calls[0].CallID == calls[1].CallID {
		t.Fatalf("unexpected call summaries: %+v", calls)
	}
}
