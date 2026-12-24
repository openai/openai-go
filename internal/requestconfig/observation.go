package requestconfig

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"reflect"
	"sync"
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

func (o *callObservation) response(res *http.Response) {
	// A middleware may call next more than once. Its own retries do not
	// consume the SDK retry budget or advance the SDK attempt number.
	if o.dispatched.Swap(false) {
		o.AttemptsSent++
	}
	o.StatusCode, o.RequestID = 0, ""
	if res != nil {
		o.StatusCode = res.StatusCode
		o.RequestID = res.Header.Get("X-Request-Id")
	}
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

type authenticationRetryKey struct{}

// Caller middleware may call next more than once, including concurrently.
// Only the result it returns should determine the retry reason.
type authenticationRetry struct {
	mu         sync.Mutex
	results    authenticationResults
	deadline   time.Time
	dispatched *atomic.Bool
	refused    authenticationResults
}

// As with rejectedBodies, compare the boxed values by identity. Provider
// errors may be non-comparable, and their text can contain sensitive data.
type authenticationResults map[reflect.Value]resultSource

type resultSource uint8

const (
	authenticationResult resultSource = iota + 1
	transportResult
)

func authenticationRetryFrom(ctx context.Context) *authenticationRetry {
	state, _ := ctx.Value(authenticationRetryKey{}).(*authenticationRetry)
	return state
}

func markAttemptResult(ctx context.Context, result any, source resultSource) {
	if state := authenticationRetryFrom(ctx); state != nil {
		state.mu.Lock()
		defer state.mu.Unlock()
		if state.results != nil {
			state.results[reflect.ValueOf(result)] = source
		}
	}
}

// MarkAuthenticationFailure returns the original credential error unchanged.
func MarkAuthenticationFailure(ctx context.Context, err error) error {
	markAttemptResult(ctx, err, authenticationResult)
	return err
}

// MarkAuthenticationReplay records the specific 401 returned for SDK replay.
func MarkAuthenticationReplay(ctx context.Context, res *http.Response) *http.Response {
	markAttemptResult(ctx, res, authenticationResult)
	return res
}

// AuthenticationWaitFits checks the caller's deadline while an API 429 is
// pending. Match the returned error because middleware can replace it or
// another caller can share the failed token exchange.
func AuthenticationWaitFits(ctx context.Context, err error, delay time.Duration) bool {
	state := authenticationRetryFrom(ctx)
	if state == nil {
		return true
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.dispatched == nil || state.dispatched.Load() || time.Now().Add(delay).Before(state.deadline) {
		return true
	}
	if state.refused == nil {
		state.refused = make(authenticationResults)
	}
	state.refused[reflect.ValueOf(err)] = authenticationResult
	return false
}

// Detach results before the request context can outlive the middleware call.
func (state *authenticationRetry) take() (authenticationResults, authenticationResults) {
	if state == nil {
		return nil, nil
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	results, refused := state.results, state.refused
	state.results, state.refused, state.dispatched = nil, nil, nil
	return results, refused
}

func (results authenticationResults) containsError(err error) bool {
	return results.matchError(err, nil)
}

// matchError follows only errors retained in the returned chain. A transport
// marker stops the search down that branch, even if a recovered credential
// failure used the same underlying sentinel.
func (results authenticationResults) matchError(err error, onMatch func(error)) bool {
	for err != nil {
		if source, ok := results[reflect.ValueOf(err)]; ok {
			if source != authenticationResult {
				return false
			}
			if onMatch != nil {
				onMatch(err)
			}
			return true
		}
		if joined, ok := err.(interface{ Unwrap() []error }); ok {
			found := false
			for _, child := range joined.Unwrap() {
				if results.matchError(child, onMatch) {
					if onMatch == nil {
						return true
					}
					found = true
				}
			}
			return found
		}
		err = errors.Unwrap(err)
	}
	return false
}

// Middleware may strip a *url.Error to redact the URL. Preserve the marked
// credential error inside that wrapper as well as the result of this dispatch.
func (results authenticationResults) recordDispatchError(ctx context.Context, err error) {
	source := transportResult
	if len(results) > 0 {
		results.matchError(err, func(credentialErr error) {
			markAttemptResult(ctx, credentialErr, authenticationResult)
			source = authenticationResult
		})
	}
	markAttemptResult(ctx, err, source)
	// Middleware may normalize a wrapped timeout to the deadline sentinel
	// even while the SDK context is live, after recovering a token timeout.
	if errors.Is(err, context.DeadlineExceeded) {
		markAttemptResult(ctx, context.DeadlineExceeded, source)
	}
}

func retryReason(ctx context.Context, res *http.Response, err error, results authenticationResults) string {
	if res != nil {
		if results[reflect.ValueOf(res)] == authenticationResult && res.StatusCode == http.StatusUnauthorized {
			return "authentication"
		}
		return "http"
	}
	if len(results) != 0 && results.containsError(err) {
		return "authentication"
	}
	var timeout interface{ Timeout() bool }
	if ctx.Err() == context.DeadlineExceeded || errors.As(err, &timeout) && timeout.Timeout() {
		return "timeout"
	}
	return "connection"
}

func (o *callObservation) notifyRetry(cfg *RequestConfig, reason, source string, delay time.Duration) {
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
}

func (o *callObservation) wait(ctx context.Context, delay time.Duration) error {
	if o == nil {
		return WaitForDelay(ctx, delay)
	}
	if err := ctx.Err(); err != nil {
		return err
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
	} else if ctx != nil && ctx.Err() != nil && (errors.Is(err, ctx.Err()) || errors.Is(err, context.Cause(ctx))) {
		o.Outcome, o.StopReason = "cancelled", "cancelled"
	}
	o.RetriesSent = max(0, o.AttemptsSent-1)
	o.Elapsed = time.Since(started)
	notify(ctx, f, o.CallFinishedEvent)
}
