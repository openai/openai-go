package option

import (
	"context"
	"time"

	"github.com/openai/openai-go/v4/internal/requestconfig"
)

// RetryEvent describes an imminent SDK retry wait. Cancellation can still
// prevent NextAttempt. All fields are snapshots local to this callback.
type RetryEvent struct {
	// CallID identifies one SDK call and is never sent to the API.
	CallID string
	// StatusCode and RequestID are zero and empty when unavailable.
	StatusCode int
	RequestID  string
	// Attempt counts SDK attempts that reached the HTTP client. It can be
	// zero when authentication fails before the first API request.
	Attempt int
	// NextAttempt is the next potential API attempt, starting at one.
	NextAttempt int
	// MaxAttempts includes the initial attempt.
	MaxAttempts int
	// Reason is "http", "connection", "timeout", or "authentication".
	Reason string
	// ServerDelay is nil for SDK backoff. An explicit zero is an immediate retry.
	ServerDelay *time.Duration
	// PlannedDelay is the wait the SDK selected before notifying the callback.
	PlannedDelay time.Duration
	// DelaySource is "retry-after-ms", "retry-after", or "backoff".
	DelaySource string
}

// CallFinishedEvent summarizes one SDK HTTP call through decoding or handoff
// of a raw response or stream. Each page of a paginated operation is a call.
type CallFinishedEvent struct {
	// CallID matches any [RetryEvent] for this call.
	CallID string
	// StatusCode and RequestID describe the final attempt and are zero and
	// empty when unavailable.
	StatusCode int
	RequestID  string
	// Outcome is "success", "error", or "cancelled".
	Outcome string
	// StopReason is "success", "cancelled", "retries_exhausted", "streaming_body",
	// "retry_delay_exceeded", "non_retryable", or "error".
	StopReason string
	// AttemptsSent counts SDK attempts that reached the HTTP client. Retries
	// within middleware or a transport and HTTP redirects are excluded.
	AttemptsSent int
	// RetriesSent excludes the initial attempt and waits interrupted before dispatch.
	RetriesSent int
	// TotalWait measures time spent in SDK backoff, including interrupted waits.
	TotalWait time.Duration
	// Elapsed includes preparation, retry callbacks, waits and response handling.
	Elapsed time.Duration
}

// WithOnRetry calls f synchronously before each HTTP retry wait, including
// zero-length waits. It receives the caller's context, which is independent
// of the per-attempt timeout. A request option overrides the inherited callback, and
// nil disables it. Keep f fast and safe for concurrent calls. Panics in f are
// recovered and do not change the retry decision.
func WithOnRetry(f func(context.Context, RetryEvent)) RequestOption {
	if f == nil {
		return requestconfig.OnRetry(nil)
	}
	return requestconfig.OnRetry(func(ctx context.Context, e requestconfig.RetryEvent) { f(ctx, RetryEvent(e)) })
}

// WithOnCallFinished calls f synchronously once per SDK HTTP call, including
// failures and cancellation. Each page is a separate call. The caller's context
// may already be cancelled when f runs. A request option
// overrides the inherited callback, and nil disables it. Keep f fast and safe
// for concurrent calls. Panics in f are recovered.
func WithOnCallFinished(f func(context.Context, CallFinishedEvent)) RequestOption {
	if f == nil {
		return requestconfig.OnCallFinished(nil)
	}
	return requestconfig.OnCallFinished(func(ctx context.Context, e requestconfig.CallFinishedEvent) { f(ctx, CallFinishedEvent(e)) })
}
