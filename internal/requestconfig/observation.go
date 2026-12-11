package requestconfig

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"sync/atomic"
	"time"
)

// The option package converts these internal snapshots into its public types.
// Keep these snapshots independent of requests, response bodies and errors.
type RetryEvent struct {
	CallID       string
	StatusCode   int
	RequestID    string
	Attempt      int
	NextAttempt  int
	MaxAttempts  int
	Reason       string
	ServerDelay  *time.Duration
	PlannedDelay time.Duration
	DelaySource  string
}

type CallFinishedEvent struct {
	CallID       string
	StatusCode   int
	RequestID    string
	Outcome      string
	StopReason   string
	AttemptsSent int
	RetriesSent  int
	TotalWait    time.Duration
	Elapsed      time.Duration
}

type OnRetry func(context.Context, RetryEvent)
type OnCallFinished func(context.Context, CallFinishedEvent)

func (f OnRetry) Apply(cfg *RequestConfig) error {
	cfg.onRetry = f
	return nil
}

func (f OnCallFinished) Apply(cfg *RequestConfig) error {
	cfg.onCallFinished = f
	return nil
}

// Construction can fail before any options run. Find only the completion
// callback, respecting overrides without executing arbitrary options twice.
func completionOption(opts []RequestOption) (OnCallFinished, bool) {
	for i := len(opts) - 1; i >= 0; i-- {
		switch opt := opts[i].(type) {
		case OnCallFinished:
			return opt, true
		case optionLayer:
			if f, ok := completionOption(opt); ok {
				return f, true
			}
		case environmentDefaultsDisabledOption:
			if f, ok := completionOption(opt); ok {
				return f, true
			}
		}
	}
	return nil, false
}

// One observation per execution, never shared by request options or pages.
type callObservation struct {
	CallFinishedEvent
	dispatched atomic.Bool
}

func newCallObservation() *callObservation {
	return &callObservation{CallFinishedEvent: CallFinishedEvent{CallID: rand.Text(), StopReason: "error"}}
}

func notify[T any](ctx context.Context, f func(context.Context, T), event T) {
	// Only isolate the application callback, never SDK or transport panics.
	defer func() { _ = recover() }()
	f(ctx, event)
}

func (o *callObservation) response(res *http.Response) bool {
	// A middleware may call next more than once. Its own retries do not
	// consume the SDK retry budget or advance the SDK attempt number.
	dispatched := o.dispatched.Swap(false)
	if dispatched {
		o.AttemptsSent++
	}
	o.StatusCode, o.RequestID = 0, ""
	if res != nil {
		o.StatusCode = res.StatusCode
		o.RequestID = res.Header.Get("X-Request-Id")
	}
	return dispatched
}

func (o *callObservation) stopped(replayable, retryable bool) {
	switch {
	case !replayable:
		o.StopReason = "streaming_body"
	case !retryable:
		o.StopReason = "non_retryable"
	default:
		o.StopReason = "retries_exhausted"
	}
}

func retryReason(ctx context.Context, res *http.Response, err error, dispatched bool) string {
	if RequestRetryScopeFromContext(ctx) != nil && (!dispatched || res != nil && res.StatusCode == http.StatusUnauthorized) {
		return "authentication"
	}
	if res != nil {
		return "http"
	}
	var timeout interface{ Timeout() bool }
	if ctx.Err() == context.DeadlineExceeded || errors.As(err, &timeout) && timeout.Timeout() {
		return "timeout"
	}
	return "connection"
}

func (o *callObservation) wait(ctx context.Context, cfg *RequestConfig, reason, source string, delay time.Duration) error {
	if o == nil {
		return WaitForDelay(ctx, delay)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if cfg.onRetry != nil {
		// Workload identity middleware injects a zero delay to replay a 401.
		// This is an SDK decision, not a hint from the server.
		if reason == "authentication" && o.StatusCode == http.StatusUnauthorized && delay == 0 {
			source = "backoff"
		}
		attempt := o.AttemptsSent
		event := RetryEvent{
			CallID: o.CallID, StatusCode: o.StatusCode, RequestID: o.RequestID,
			Attempt: attempt, NextAttempt: attempt + 1, MaxAttempts: cfg.MaxRetries + 1,
			Reason: reason, PlannedDelay: delay, DelaySource: source,
		}
		if source != "backoff" {
			event.ServerDelay = new(delay)
		}
		notify(cfg.Context, cfg.onRetry, event)
	}
	start := time.Now()
	err := WaitForDelay(ctx, delay)
	o.TotalWait += time.Since(start)
	return err
}

func (o *callObservation) finish(ctx context.Context, f OnCallFinished, started time.Time, err error) {
	o.Outcome = "error"
	if err == nil {
		o.Outcome, o.StopReason = "success", "success"
	} else if ctx != nil && ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		o.Outcome, o.StopReason = "cancelled", "cancelled"
	}
	o.RetriesSent = max(0, o.AttemptsSent-1)
	o.Elapsed = time.Since(started)
	notify(ctx, f, o.CallFinishedEvent)
}
