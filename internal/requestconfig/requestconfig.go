package requestconfig

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/openai/openai-go/v4/packages/websocket"
	"io"
	"math"
	"math/rand"
	"mime"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/openai/openai-go/v4/internal"
	"github.com/openai/openai-go/v4/internal/apierror"
	"github.com/openai/openai-go/v4/internal/apiform"
	"github.com/openai/openai-go/v4/internal/apiquery"
	"github.com/tidwall/gjson"
)

// DefaultMaxServerDelay bounds fallback backoff, token exchange, and polling waits.
const DefaultMaxServerDelay = 8 * time.Second

// defaultMaxRetryAfterDelay is the maximum server-directed retry delay.
// Delays above this limit stop automatic retries.
const defaultMaxRetryAfterDelay = 2 * time.Minute

func getDefaultHeaders() map[string]string {
	return map[string]string{
		"User-Agent": fmt.Sprintf("OpenAI/Go %s", internal.PackageVersion),
	}
}

func encodePathParam(value string) string {
	switch value {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	}
	return url.PathEscape(value)
}

// FormatPath escapes path parameters and inserts them into a request path.
func FormatPath(format string, params ...string) string {
	args := make([]any, len(params))
	for i, param := range params {
		args[i] = encodePathParam(param)
	}
	return fmt.Sprintf(format, args...)
}

func getNormalizedOS() string {
	return normalizeOS(runtime.GOOS)
}

func normalizeOS(goos string) string {
	switch goos {
	case "ios":
		return "iOS"
	case "android":
		return "Android"
	case "darwin":
		return "MacOS"
	case "windows":
		return "Windows"
	case "freebsd":
		return "FreeBSD"
	case "openbsd":
		return "OpenBSD"
	case "linux":
		return "Linux"
	default:
		return fmt.Sprintf("Other:%s", goos)
	}
}

func getNormalizedArchitecture() string {
	switch runtime.GOARCH {
	case "386":
		return "x32"
	case "amd64":
		return "x64"
	case "arm":
		return "arm"
	case "arm64":
		return "arm64"
	default:
		return fmt.Sprintf("other:%s", runtime.GOARCH)
	}
}

func getPlatformProperties() map[string]string {
	return map[string]string{
		"X-Stainless-Lang":            "go",
		"X-Stainless-Package-Version": internal.PackageVersion,
		"X-Stainless-OS":              getNormalizedOS(),
		"X-Stainless-Arch":            getNormalizedArchitecture(),
		"X-Stainless-Runtime":         "go",
		"X-Stainless-Runtime-Version": runtime.Version(),
	}
}

type RequestOption interface {
	Apply(*RequestConfig) error
}

type RequestOptionFunc func(*RequestConfig) error
type PreRequestOptionFunc func(*RequestConfig) error

// requestFinalizer is an internal extension point for provider integrations
// that must inspect the fully configured request and install middleware after
// all client- and method-level options have been applied.
type requestFinalizer func(*RequestConfig) error

type requestFinalizerOption struct {
	finalize func(*RequestConfig) error
}

// noRetryError marks deterministic request setup or policy failures that
// cannot be fixed by replaying the same request. It deliberately remains an
// internal implementation detail so public error strings and wrapping stay
// unchanged.
type noRetryError struct {
	err error
}

func (e *noRetryError) Error() string { return e.err.Error() }
func (e *noRetryError) Unwrap() error { return e.err }
func (e *noRetryError) noRetry()      {}

// WithNoRetryError marks err as deterministic for the generic request retry
// loop while preserving its message and unwrap chain. This function is
// internal API and may change without notice.
func WithNoRetryError(err error) error {
	if err == nil {
		return nil
	}
	return &noRetryError{err: err}
}

func (o requestFinalizerOption) Apply(cfg *RequestConfig) error {
	cfg.finalizers = append(cfg.finalizers, o.finalize)
	return nil
}

// WithRequestFinalizer registers an internal provider finalizer. Finalizers run
// after every RequestOption has been applied and before request security is
// selected. This keeps provider authentication closest to the wire, including
// when callers add method-level middleware.
//
// This function is internal API and may change without notice.
func WithRequestFinalizer(finalize func(*RequestConfig) error) RequestOption {
	return requestFinalizerOption{finalize: finalize}
}

type environmentDefaultsDisabledOption []RequestOption

func (opts environmentDefaultsDisabledOption) Apply(cfg *RequestConfig) error {
	return cfg.Apply(opts...)
}

// WithEnvironmentDefaultsDisabled marks a provider-owned client that must not
// inherit ambient OPENAI_* configuration. The regular transport defaults still
// apply.
//
// This function is internal API and may change without notice.
func WithEnvironmentDefaultsDisabled(opts ...RequestOption) RequestOption {
	return environmentDefaultsDisabledOption(append([]RequestOption(nil), opts...))
}

// EnvironmentDefaultsDisabled reports whether opts contains the internal
// provider marker returned by WithEnvironmentDefaultsDisabled.
func EnvironmentDefaultsDisabled(opts ...RequestOption) bool {
	for _, opt := range opts {
		switch opt := opt.(type) {
		case environmentDefaultsDisabledOption:
			return true
		case optionLayer:
			if EnvironmentDefaultsDisabled(opt...) {
				return true
			}
		}
	}
	return false
}

func (s RequestOptionFunc) Apply(r *RequestConfig) error    { return s(r) }
func (s PreRequestOptionFunc) Apply(r *RequestConfig) error { return s(r) }

func NewRequestConfig(ctx context.Context, method string, u string, body any, dst any, opts ...RequestOption) (*RequestConfig, error) {
	started := time.Now()
	cfg, err := newRequestConfig(ctx, method, u, body, dst, opts...)
	if err != nil {
		if f, _ := completionOption(opts); f != nil {
			newCallObservation().finish(ctx, f, started, err)
		}
		return nil, err
	}
	if cfg.onCallFinished != nil {
		cfg.started = started
	}
	return cfg, nil
}

func newRequestConfig(ctx context.Context, method string, u string, body any, dst any, opts ...RequestOption) (*RequestConfig, error) {
	if err := validateRequestReference(u); err != nil {
		return nil, err
	}

	var reader io.Reader

	contentType := "application/json"
	hasSerializationFunc := false

	if body, ok := body.(json.Marshaler); ok {
		content, err := body.MarshalJSON()
		if err != nil {
			return nil, err
		}
		reader = bytes.NewBuffer(content)
		hasSerializationFunc = true
	}
	if body, ok := body.(apiform.Marshaler); ok {
		var (
			content []byte
			err     error
		)
		content, contentType, err = body.MarshalMultipart()
		if err != nil {
			return nil, err
		}
		reader = bytes.NewBuffer(content)
		hasSerializationFunc = true
	}
	if body, ok := body.(apiquery.Queryer); ok {
		hasSerializationFunc = true
		q, err := body.URLQuery()
		if err != nil {
			return nil, err
		}
		params := q.Encode()
		if params != "" {
			parsed, _ := url.Parse(u)
			if parsed.RawQuery != "" {
				parsed.RawQuery = parsed.RawQuery + "&" + params
				u = parsed.String()
			} else {
				u = u + "?" + params
			}
		}
	}
	if body, ok := body.([]byte); ok {
		reader = bytes.NewBuffer(body)
		hasSerializationFunc = true
	}
	if body, ok := body.(io.Reader); ok {
		reader = body
		hasSerializationFunc = true
	}

	// Fallback to json serialization if none of the serialization functions that we expect
	// to see is present.
	if body != nil && !hasSerializationFunc {
		buf := new(bytes.Buffer)
		enc := json.NewEncoder(buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(body); err != nil {
			return nil, err
		}
		reader = buf
	}

	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, err
	}
	if reader != nil {
		req.Header.Set("Content-Type", contentType)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Stainless-Retry-Count", "0")
	req.Header.Set("X-Stainless-Timeout", "0")
	for k, v := range getDefaultHeaders() {
		req.Header.Add(k, v)
	}

	for k, v := range getPlatformProperties() {
		req.Header.Add(k, v)
	}
	cfg := RequestConfig{
		MaxRetries:         2,
		MaxSavedErrorBytes: 4 << 20,
		Context:            ctx,
		Request:            req,
		HTTPClient:         http.DefaultClient,
		Body:               reader,
	}
	cfg.ResponseBodyInto = dst
	cfg.Security = Security{
		BearerAuth:      true,
		AdminAPIKeyAuth: true,
	}
	err = cfg.Apply(opts...)
	if err != nil {
		return nil, err
	}

	// Provider finalizers intentionally run after every regular option so they
	// can sign the final URL, headers, and serialized body on each attempt.
	for _, finalizer := range cfg.finalizers {
		if err := finalizer(&cfg); err != nil {
			return nil, err
		}
	}

	// This must run after `cfg.Apply(...)` above so we know which specific security scheme to add
	if err := cfg.configureCredentialTransport(); err != nil {
		if body, ok := cfg.Body.(io.Closer); ok {
			_ = body.Close()
		}
		return nil, err
	}
	ApplySecurity(cfg)

	// This must run after `cfg.Apply(...)` above in case the request timeout gets modified. We also only
	// apply our own logic for it if it's still "0" from above. If it's not, then it was deleted or modified
	// by the user and we should respect that.
	if req.Header.Get("X-Stainless-Timeout") == "0" {
		if cfg.RequestTimeout == time.Duration(0) {
			req.Header.Del("X-Stainless-Timeout")
		} else {
			req.Header.Set("X-Stainless-Timeout", strconv.Itoa(int(cfg.RequestTimeout.Seconds())))
		}
	}

	return &cfg, nil
}

// This interface is primarily used to describe an [*http.Client], but also
// supports custom HTTP implementations.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// RequestConfig represents all the state related to one request.
//
// Editing the variables inside RequestConfig directly is unstable api. Prefer
// composing the RequestOption instead if possible.
type RequestConfig struct {
	onRetry                    OnRetry
	onCallFinished             OnCallFinished
	started                    time.Time
	WebSocketRecovery          websocket.RecoveryOptions
	MaxRetries                 int
	MaxRetryDelay              time.Duration
	MaxSavedErrorBytes         int64
	RequestTimeout             time.Duration
	Context                    context.Context
	Request                    *http.Request
	BaseURL                    *url.URL
	endpointSelector           string
	endpointProvider           string
	configuredProviderEndpoint string
	dataResidencyEndpoint      bool
	authentication             authenticationState
	cloneError                 error
	queryChanges               map[string]bool
	requireSecureTransport     bool
	allowLoopbackHTTP          bool
	// DefaultBaseURL will be used if BaseURL is not explicitly overridden using
	// WithBaseURL.
	DefaultBaseURL *url.URL
	CustomHTTPDoer HTTPDoer
	HTTPClient     *http.Client
	Middlewares    []middleware
	APIKey         string
	AdminAPIKey    string
	Organization   string
	Project        string
	WebhookSecret  string
	finalizers     []requestFinalizer
	// Configure which security scheme(s) should be enabled for this request
	Security Security
	// If ResponseBodyInto not nil, then we will attempt to deserialize into
	// ResponseBodyInto. If Destination is a []byte, then it will return the body as
	// is.
	ResponseBodyInto any
	// ResponseInto copies the \*http.Response of the corresponding request into the
	// given address
	ResponseInto **http.Response
	Body         io.Reader
}

// middleware is exactly the same type as the Middleware type found in the [option] package,
// but it is redeclared here for circular dependency issues.
type middleware = func(*http.Request, middlewareNext) (*http.Response, error)

// middlewareNext is exactly the same type as the MiddlewareNext type found in the [option] package,
// but it is redeclared here for circular dependency issues.
type middlewareNext = func(*http.Request) (*http.Response, error)

func applyMiddleware(middleware middleware, next middlewareNext) middlewareNext {
	return func(req *http.Request) (res *http.Response, err error) {
		return middleware(req, next)
	}
}

func shouldRetry(req *http.Request, res *http.Response, err error) bool {
	// If there is no way to recover the Body, then we shouldn't retry.
	if !requestBodyReplayable(req) {
		return false
	}

	var deterministic interface{ noRetry() }
	if errors.As(err, &deterministic) {
		return false
	}

	// If there is no response, that indicates that there is a connection error
	// so we retry the request.
	if res == nil {
		return true
	}

	// If the header explicitly wants a retry behavior, respect that over the
	// http status code.
	if res.Header.Get("x-should-retry") == "true" {
		return true
	}
	if res.Header.Get("x-should-retry") == "false" {
		return false
	}

	return res.StatusCode == http.StatusRequestTimeout ||
		res.StatusCode == http.StatusConflict ||
		res.StatusCode == http.StatusTooManyRequests ||
		res.StatusCode >= http.StatusInternalServerError
}

func requestBodyReplayable(request *http.Request) bool {
	return request.Body == nil || request.Body == http.NoBody || request.GetBody != nil
}

func parseRetryAfterHeader(resp *http.Response, maxDelay time.Duration) (delay time.Duration, source string, exceedsLimit bool) {
	if resp == nil {
		return 0, "", false
	}
	if maxDelay <= 0 {
		maxDelay = defaultMaxRetryAfterDelay
	}

	type retryData struct {
		header string
		units  time.Duration

		// custom is used when the regular algorithm failed and is optional.
		// the returned duration is used verbatim (units is not applied).
		custom func(string) (time.Duration, bool)
	}

	nop := func(string) (time.Duration, bool) { return 0, false }

	// the headers are listed in order of preference
	retries := []retryData{
		{
			header: "retry-after-ms",
			units:  time.Millisecond,
			custom: nop,
		},
		{
			header: "retry-after",
			units:  time.Second,

			// retry-after values are expressed in either number of
			// seconds or an HTTP-date indicating when to try again
			custom: func(ra string) (time.Duration, bool) {
				t, err := time.Parse(time.RFC1123, ra)
				if err != nil && resp.StatusCode == http.StatusTooManyRequests {
					t, err = http.ParseTime(ra)
				}
				if err != nil {
					return 0, false
				}
				return time.Until(t), true
			},
		},
	}

	for _, retry := range retries {
		v := resp.Header.Get(retry.header)
		if resp.StatusCode == http.StatusTooManyRequests {
			v = strings.Trim(v, " \t")
			// ParseFloat also accepts Go literals such as 0x1p2 and 1_0.
			if strings.ContainsAny(v, "_xX") || strings.HasPrefix(v, "-") {
				continue
			}
		}
		if v == "" {
			continue
		}
		retryAfter, err := strconv.ParseFloat(v, 64)
		if errors.Is(err, strconv.ErrRange) && math.IsInf(retryAfter, 1) {
			// Numeric overflow is an excessive delay, not a missing header.
			return 0, retry.header, true
		}
		if err == nil {
			if math.IsNaN(retryAfter) || math.IsInf(retryAfter, 0) || retryAfter < 0 {
				continue
			}
			maximum := float64(maxDelay) / float64(retry.units)
			if retryAfter > maximum {
				return 0, retry.header, true
			}
			if retryAfter == maximum {
				// Avoid overflowing time.Duration when maxDelay is its largest value.
				return maxDelay, retry.header, false
			}
			return time.Duration(retryAfter * float64(retry.units)), retry.header, false
		}
		if d, ok := retry.custom(v); ok {
			if d <= 0 {
				return 0, retry.header, false
			}
			if d > maxDelay {
				return 0, retry.header, true
			}
			return d, retry.header, false
		}
	}

	return 0, "", false
}

// isBeforeContextDeadline reports whether the non-zero Time t is
// before ctx's deadline. If ctx does not have a deadline, it
// always reports true (the deadline is considered infinite).
func isBeforeContextDeadline(t time.Time, ctx context.Context) bool {
	d, ok := ctx.Deadline()
	if !ok {
		return true
	}
	return t.Before(d)
}

// bodyWithTimeout is an io.ReadCloser which can observe a context's cancel func
// to handle timeouts etc. It wraps an existing io.ReadCloser.
type bodyWithTimeout struct {
	stop func() // stops the time.Timer waiting to cancel the request
	rc   io.ReadCloser
}

func (b *bodyWithTimeout) Read(p []byte) (n int, err error) {
	n, err = b.rc.Read(p)
	if err == nil {
		return n, nil
	}
	if err == io.EOF {
		return n, err
	}
	return n, err
}

func (b *bodyWithTimeout) Close() error {
	err := b.rc.Close()
	b.stop()
	return err
}

// closeOnceReadCloser lets Execute clean up bodies when middleware returns an
// error before reaching the transport, without double-closing bodies that a
// transport has already closed.
type closeOnceReadCloser struct {
	io.ReadCloser
	once sync.Once
	err  error
}

func (b *closeOnceReadCloser) Close() error {
	b.once.Do(func() {
		b.err = b.ReadCloser.Close()
	})
	return b.err
}

// retryDelay returns the retry wait, its source and whether another attempt is allowed.
func retryDelay(res *http.Response, retryCount int, maxDelay time.Duration) (time.Duration, string, bool) {
	if retryAfterDelay, source, exceedsLimit := parseRetryAfterHeader(res, maxDelay); source != "" {
		return retryAfterDelay, source, !exceedsLimit
	}

	if maxDelay <= 0 {
		maxDelay = DefaultMaxServerDelay
	}

	backoff := 0.5 * float64(time.Second) * math.Pow(2, float64(retryCount))
	var delay time.Duration
	if math.IsInf(backoff, 0) || backoff >= float64(maxDelay) {
		delay = maxDelay
	} else {
		delay = time.Duration(backoff)
	}

	if jitterRange := int64(delay / 4); jitterRange > 0 {
		delay -= time.Duration(rand.Int63n(jitterRange))
	}
	return delay, "backoff", true
}

// WaitForDelay waits for delay to elapse or for ctx to be cancelled, whichever
// happens first. The timer is always released before returning.
func WaitForDelay(ctx context.Context, delay time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (cfg *RequestConfig) Execute() error {
	if cfg.onRetry == nil && cfg.onCallFinished == nil {
		return cfg.execute(nil)
	}
	started := cfg.started
	cfg.started = time.Time{} // Subsequent pages start their own clocks.
	if started.IsZero() {
		started = time.Now()
	}
	observation := newCallObservation()
	err := cfg.execute(observation)
	if cfg.onCallFinished != nil {
		observation.finish(cfg.Context, cfg.onCallFinished, started, err)
	}
	return err
}

func (cfg *RequestConfig) execute(observation *callObservation) (err error) {
	if cfg.cloneError != nil {
		return cfg.cloneError
	}
	if cfg.BaseURL == nil {
		if cfg.DefaultBaseURL != nil {
			cfg.BaseURL = cfg.DefaultBaseURL
		} else {
			return fmt.Errorf("requestconfig: base url is not set")
		}
	}

	cfg.Request.URL, err = cfg.BaseURL.Parse(strings.TrimLeft(cfg.Request.URL.String(), "/"))
	if err != nil {
		return err
	}

	if cfg.Body != nil && cfg.Request.Body == nil {
		switch body := cfg.Body.(type) {
		case *bytes.Buffer:
			b := body.Bytes()
			cfg.Request.ContentLength = int64(body.Len())
			cfg.Request.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(b)), nil }
			cfg.Request.Body, _ = cfg.Request.GetBody()
		case *bytes.Reader:
			snapshot := *body
			cfg.Request.ContentLength = int64(snapshot.Len())
			cfg.Request.GetBody = func() (io.ReadCloser, error) {
				reader := snapshot
				return io.NopCloser(&reader), nil
			}
			cfg.Request.Body, _ = cfg.Request.GetBody()
		default:
			if rc, ok := body.(io.ReadCloser); ok {
				cfg.Request.Body = rc
			} else {
				cfg.Request.Body = io.NopCloser(body)
			}
		}
	}

	var rejected rejectedBodies

	// Don't send the current retry count in the headers if the caller modified the header defaults.
	shouldSendRetryCount := cfg.Request.Header.Get("X-Stainless-Retry-Count") == "0"

	var res *http.Response
	parent := cfg.Request.Context()
	deadline, hasDeadline := parent.Deadline()
	// A middleware failure before dispatch can require another backoff.
	// Token renewal can refuse a wait even on the last permitted API retry.
	saveForAuth := func(retriesLeft int) bool {
		return hasDeadline && len(cfg.Middlewares) > 0 &&
			(retriesLeft > 1 || retriesLeft == 1 && cfg.authentication.retryScopeFactory != nil)
	}
	if saveForAuth(cfg.MaxRetries) && observation == nil {
		observation = &callObservation{}
	}
	transport := cfg.HTTPClient.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	pool, _ := transport.(*http.Transport)
	// A custom Doer or RoundTripper may hide a limit on the underlying pool.
	releaseForObserver := hasDeadline && cfg.onRetry != nil &&
		(cfg.CustomHTTPDoer != nil || pool == nil || pool.MaxConnsPerHost > 0)
	handler := cfg.newHTTPHandler(&rejected, observation)
	var pending *http.Response
	var pendingIncomplete bool
	var cancel context.CancelFunc
	var rejectedWait bool
	for retryCount := 0; retryCount <= cfg.MaxRetries; retryCount += 1 {
		ctx := parent
		saveOnRetry := saveForAuth(cfg.MaxRetries - retryCount)
		if cfg.RequestTimeout != time.Duration(0) && isBeforeContextDeadline(time.Now().Add(cfg.RequestTimeout), ctx) {
			ctx, cancel = context.WithTimeout(ctx, cfg.RequestTimeout)
		} else if saveOnRetry || releaseForObserver && retryCount < cfg.MaxRetries {
			ctx, cancel = context.WithCancel(ctx)
		}
		if cancel != nil {
			defer func() {
				// The cancel function is nil if it was handed off to be handled in a different scope.
				if cancel != nil {
					cancel()
				}
			}()
		}

		// Nested calls can inherit a request context from caller middleware.
		// Shadow its marker even if the nested client has no observer.
		var authRetry *authenticationRetry
		if cfg.onRetry != nil || pending != nil {
			authRetry = &authenticationRetry{}
		}
		if cfg.onRetry != nil {
			authRetry.results = make(authenticationResults)
		}
		if pending != nil {
			authRetry.deadline, authRetry.dispatched = deadline, &observation.dispatched
		}
		if authRetry != nil || authenticationRetryFrom(ctx) != nil {
			ctx = context.WithValue(ctx, authenticationRetryKey{}, authRetry)
		}
		req := cfg.Request.Clone(ctx)
		if req.Body != nil && req.Body != http.NoBody {
			req.Body = &closeOnceReadCloser{ReadCloser: req.Body}
		}
		if shouldSendRetryCount {
			req.Header.Set("X-Stainless-Retry-Count", strconv.Itoa(retryCount))
		}

		attemptBody := req.Body
		res, err = handler(req)
		if res != nil && res.StatusCode == http.StatusTooManyRequests && res.Body == nil {
			res.Body = http.NoBody
		}
		if pending != nil && (res != nil || observation.dispatched.Load()) {
			pending = nil
		}
		authResults, refused := authRetry.take()
		rejectedWait = pending != nil && len(refused) > 0 && refused.containsError(err)
		rejected.finishAttempt(err, req.Body, attemptBody)
		// An expired attempt can still retry while the caller's context is live.
		var delay time.Duration
		var retry bool
		var boundedWait bool
		var source, reason string
		contextErr := parent.Err()
		canRetry := retryCount < cfg.MaxRetries
		retryable := contextErr == nil && (canRetry || observation != nil) && shouldRetry(cfg.Request, res, err)
		if !rejectedWait && canRetry && retryable {
			delay, source, retry = retryDelay(res, retryCount, cfg.MaxRetryDelay)
			// Keep the 429 if either the delay cap or the deadline rules out the wait.
			rateLimited := res != nil && res.StatusCode == http.StatusTooManyRequests
			boundedWait = pending != nil || hasDeadline && rateLimited
			if rateLimited && !retry || boundedWait && !time.Now().Add(delay).Before(deadline) {
				rejectedWait = true
				retry = false
			}
		}
		if observation != nil {
			observation.response(res)
			switch {
			case retry:
				if cfg.onRetry != nil {
					reason = retryReason(ctx, res, err, authResults)
				}
			case rejectedWait || canRetry && retryable:
				observation.StopReason = "retry_delay_exceeded"
			case err != nil || res != nil && res.StatusCode >= 400:
				observation.stopped(requestBodyReplayable(cfg.Request), retryable)
			}
		}
		if !retry {
			if rejectedWait {
				contextErr = parent.Err()
			} else if contextErr == nil {
				contextErr = ctx.Err()
			}
			if contextErr != nil {
				if pending != nil && parent.Err() != nil {
					// Cancellation during credential setup is still before dispatch.
					observation.response(pending)
				}
				if res != nil && res.Body != nil {
					_ = res.Body.Close()
				}
				return contextErr
			}
			break
		}

		// Prepare next request and wait for the retry delay
		if cfg.Request.Body != nil && cfg.Request.Body != http.NoBody && cfg.Request.GetBody != nil {
			cfg.Request.Body, err = cfg.Request.GetBody()
			if err != nil {
				return err
			}
		}

		// Can't actually refresh the body, so we don't attempt to retry here
		if !requestBodyReplayable(cfg.Request) {
			break
		}

		// Keep the 429 available until the callback returns.
		if boundedWait && parent.Err() == nil {
			// An HTTP date is absolute. Preparation and the callback can
			// consume part of that wait, but must not shorten a numeric delay.
			var retryAt time.Time
			if source == "retry-after" {
				retryAt, _ = http.ParseTime(strings.Trim(res.Header.Get("Retry-After"), " \t"))
				if !retryAt.IsZero() {
					delay = max(0, time.Until(retryAt))
				}
			}
			// A Doer delegating to net/http returns the cancellable request.
			// Avoid a speculative read of a context-free synthetic response.
			canCancelRead := res != nil && res.Request != nil && res.Request.Context().Done() != nil
			if slack := time.Until(deadline) - delay; (saveOnRetry || releaseForObserver) && canCancelRead && cfg.MaxSavedErrorBytes > 0 && pending == nil && parent.Err() == nil && slack > 0 {
				// A callback may reuse a limited connection pool. Preserve
				// available bytes and release its slot before notifying.
				// Stop a slow read well before the next wait runs out of time.
				// Read one extra byte to detect overflow despite a misleading
				// Content-Length. Avoid an integer overflow at the largest limit.
				readLimit := min(cfg.MaxSavedErrorBytes, math.MaxInt64-1) + 1
				timer := time.AfterFunc(min(25*time.Millisecond, slack/2), cancel)
				data, readErr := io.ReadAll(io.LimitReader(res.Body, readLimit))
				timer.Stop()
				_ = res.Body.Close()
				oversized := int64(len(data)) > cfg.MaxSavedErrorBytes
				if oversized || errors.Is(readErr, io.ErrUnexpectedEOF) {
					// Never parse or retain a truncated copy.
					data = nil
				}
				res.Body = io.NopCloser(bytes.NewReader(data))
				pending, pendingIncomplete = res, readErr != nil || oversized
				if !retryAt.IsZero() {
					delay = max(0, time.Until(retryAt))
				}
			} else if slack > 0 && releaseForObserver && res != nil && (cfg.MaxSavedErrorBytes == 0 || !canCancelRead) {
				// Release the connection even if the copy is disabled or
				// the transport omits the cancellable request.
				_ = res.Body.Close()
				res.Body = http.NoBody
				pending, pendingIncomplete = res, true
			}
			if cfg.onRetry != nil && parent.Err() == nil && time.Now().Add(delay).Before(deadline) {
				observation.notifyRetry(cfg, reason, source, delay)
				if !retryAt.IsZero() {
					delay = max(0, time.Until(retryAt))
				}
			}
			if parent.Err() == nil && !time.Now().Add(delay).Before(deadline) {
				rejectedWait = true
				if cfg.Request.Body != nil {
					_ = cfg.Request.Body.Close()
				}
				if observation != nil {
					observation.StopReason = "retry_delay_exceeded"
				}
				break
			}
		}
		if res != nil && res.Body != nil {
			_ = res.Body.Close()
		}
		if boundedWait && saveOnRetry && pending == nil && res != nil {
			// A context-free body cannot be read safely. Keep only the response
			// metadata if credentials fail before the next dispatch.
			res.Body = http.NoBody
			pending, pendingIncomplete = res, true
		}

		if cancel != nil {
			cancel()
			cancel = nil
		}
		if !boundedWait && cfg.onRetry != nil && parent.Err() == nil {
			observation.notifyRetry(cfg, reason, source, delay)
		}
		waitErr := observation.wait(parent, delay)
		if waitErr == nil && boundedWait {
			waitErr = parent.Err()
		}
		if waitErr != nil {
			if boundedWait && cfg.Request.Body != nil {
				_ = cfg.Request.Body.Close()
			}
			return waitErr
		}
	}

	if rejectedWait && pending != nil {
		res, err = pending, nil
		observation.response(res)
	}

	// Save *http.Response if it is requested to, even if there was an error making the request. This is
	// useful in cases where you might want to debug by inspecting the response. Note that if err != nil,
	// the response should be generally be empty, but there are edge cases.
	if cfg.ResponseInto != nil {
		*cfg.ResponseInto = res
	}
	if responseBodyInto, ok := cfg.ResponseBodyInto.(**http.Response); ok {
		*responseBodyInto = res
	}

	// If there was a connection error in the final request or any other transport error,
	// return that early without trying to coerce into an APIError.
	if err != nil {
		return err
	}

	if res.StatusCode >= 400 {
		contents, readErr := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if readErr != nil {
			// A timeout or early disconnect must not hide a refused 429 wait.
			truncated := errors.Is(readErr, io.ErrUnexpectedEOF)
			if !rejectedWait || !truncated && !errors.Is(readErr, context.DeadlineExceeded) {
				return readErr
			}
			if contextErr := parent.Err(); contextErr != nil {
				return contextErr
			}
			if truncated {
				// Even valid JSON can be a prefix of the declared body.
				contents = nil
			}
		}

		// If there is an APIError, re-populate the response body so that debugging
		// utilities can conveniently dump the response without issue.
		res.Body = io.NopCloser(bytes.NewBuffer(contents))

		// Load the contents into the error format if it is provided.
		aerr := apierror.Error{Request: cfg.Request, Response: res, StatusCode: res.StatusCode}
		if (readErr != nil || res == pending && pendingIncomplete) && !gjson.ValidBytes(contents) {
			return &aerr
		}
		unwrapped := gjson.GetBytes(contents, "error").Raw
		if unwrapped != "" && unwrapped != "null" {
			err = aerr.UnmarshalJSON([]byte(unwrapped))
			if err != nil {
				return err
			}
		} else {
			// A non-API server can return an HTTP error without a usable API
			// error envelope. Preserve the response for diagnostics while
			// supplying only the HTTP details that are known to the SDK.
			aerr.Code = fmt.Sprintf("http_%d", res.StatusCode)
			aerr.Message = fmt.Sprintf("unexpected HTTP %d %s response", res.StatusCode, http.StatusText(res.StatusCode))
			aerr.Type = "http_error"
		}
		return &aerr
	}

	if cfg.ResponseBodyInto == nil && cfg.ResponseInto == nil {
		// No caller owns this body. Close without reading so an unexpected body
		// cannot delay a successful no-result operation. The deferred cancel
		// releases the request timeout in this scope.
		if res.Body != nil {
			_ = res.Body.Close()
		}
		return nil
	}

	_, intoCustomResponseBody := cfg.ResponseBodyInto.(**http.Response)
	if cfg.ResponseBodyInto == nil || intoCustomResponseBody {
		// We aren't reading the response body in this scope, but whoever is will need the
		// cancel func from the context to observe request timeouts.
		// Put the cancel function in the response body so it can be handled elsewhere.
		if cancel != nil {
			res.Body = &bodyWithTimeout{rc: res.Body, stop: cancel}
			cancel = nil
		}
		return nil
	}

	contents, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err != nil {
		return fmt.Errorf("error reading response body: %w", err)
	}

	// If we are not json, return plaintext
	contentType := res.Header.Get("content-type")
	mediaType, _, _ := mime.ParseMediaType(contentType)
	isJSON := strings.Contains(mediaType, "application/json") || strings.HasSuffix(mediaType, "+json")
	if !isJSON {
		switch dst := cfg.ResponseBodyInto.(type) {
		case *string:
			*dst = string(contents)
		case **string:
			tmp := string(contents)
			*dst = &tmp
		case *[]byte:
			*dst = contents
		default:
			return fmt.Errorf("expected destination type of 'string' or '[]byte' for responses with content-type '%s' that is not 'application/json'", contentType)
		}
		return nil
	}

	switch dst := cfg.ResponseBodyInto.(type) {
	// If the response happens to be a byte array, deserialize the body as-is.
	case *[]byte:
		*dst = contents
	default:
		err = json.NewDecoder(bytes.NewReader(contents)).Decode(cfg.ResponseBodyInto)
		if err != nil {
			return fmt.Errorf("error parsing response json: %w", err)
		}
	}

	return nil
}

func ExecuteNewRequest(ctx context.Context, method string, u string, body any, dst any, opts ...RequestOption) error {
	cfg, err := NewRequestConfig(ctx, method, u, body, dst, opts...)
	if err != nil {
		return err
	}
	return cfg.Execute()
}

func (cfg *RequestConfig) SetHeader(key, value string) {
	cfg.recordOptionHeader(key, value, headerSet)
	cfg.Request.Header.Set(key, value)
	cfg.authentication.recordHeader(key)
}

func (cfg *RequestConfig) AddHeader(key, value string) {
	cfg.recordOptionHeader(key, value, headerAdd)
	cfg.Request.Header.Add(key, value)
	cfg.authentication.recordHeader(key)
}

func (cfg *RequestConfig) DelHeader(key string) {
	cfg.recordOptionHeader(key, "", headerDelete)
	cfg.Request.Header.Del(key)
	cfg.authentication.recordHeader(key)
}

func (cfg *RequestConfig) SetAPIKey(value string) {
	cfg.APIKey = value
	cfg.authentication.recordAPIKey()
}

func (cfg *RequestConfig) SetAdminAPIKey(value string) {
	cfg.AdminAPIKey = value
	cfg.authentication.recordAdminAPIKey()
}

func (cfg *RequestConfig) Apply(opts ...RequestOption) error {
	for _, opt := range opts {
		err := opt.Apply(cfg)
		if err != nil {
			return err
		}
	}
	return nil
}

// PreRequestOptions is used to collect all the options which need to be known before
// a call to [RequestConfig.ExecuteNewRequest], such as path parameters
// or global defaults.
// PreRequestOptions will return a [RequestConfig] with the options applied.
//
// Only request option functions of type [PreRequestOptionFunc] are applied.
func PreRequestOptions(opts ...RequestOption) (RequestConfig, error) {
	cfg := RequestConfig{}
	err := applyPreRequestOptions(&cfg, opts)
	return cfg, err
}

func applyPreRequestOptions(cfg *RequestConfig, opts []RequestOption) error {
	for _, opt := range opts {
		switch opt := opt.(type) {
		case PreRequestOptionFunc:
			if err := opt.Apply(cfg); err != nil {
				return err
			}
		case optionLayer:
			if err := applyPreRequestOptions(cfg, opt); err != nil {
				return err
			}
		case environmentDefaultsDisabledOption:
			if err := applyPreRequestOptions(cfg, opt); err != nil {
				return err
			}
		}
	}
	return nil
}

// WithDefaultBaseURL returns a RequestOption that sets the client's default Base URL.
// This is always overridden by setting a base URL with WithBaseURL.
// WithBaseURL should be used instead of WithDefaultBaseURL except in internal code.
func WithDefaultBaseURL(baseURL string) RequestOption {
	u, err := url.Parse(baseURL)
	return RequestOptionFunc(func(r *RequestConfig) error {
		if err != nil {
			return err
		}
		r.DefaultBaseURL = u
		return nil
	})
}

type Security struct {
	BearerAuth      bool
	AdminAPIKeyAuth bool
}

type authCredentialPreference int

const (
	authCredentialPreferenceNone authCredentialPreference = iota
	authCredentialPreferenceBearer
	authCredentialPreferenceAdmin
)

func WithSecurity(security Security) RequestOption {
	return RequestOptionFunc(func(r *RequestConfig) error {
		r.Security = security
		return nil
	})
}

// WithBearerAuthSecurity() should only be used within a method, not provided to at
// the client-level.
func WithBearerAuthSecurity() RequestOption {
	return RequestOptionFunc(func(r *RequestConfig) error {
		r.Security = Security{
			BearerAuth:      true,
			AdminAPIKeyAuth: false,
		}
		return nil
	})
}

// WithAdminAPIKeyAuthSecurity() should only be used within a method, not provided
// to at the client-level.
func WithAdminAPIKeyAuthSecurity() RequestOption {
	return RequestOptionFunc(func(r *RequestConfig) error {
		r.Security = Security{
			BearerAuth:      false,
			AdminAPIKeyAuth: true,
		}
		return nil
	})
}

// WithBearerAuthPreference() should only be used when a request supports multiple
// auth schemes and has no endpoint-specific security preference.
func WithBearerAuthPreference() RequestOption {
	return RequestOptionFunc(func(r *RequestConfig) error {
		r.authentication.preference = authCredentialPreferenceBearer
		return nil
	})
}

func ApplySecurity(r RequestConfig) {
	if key := r.staticBearerKey(); key != "" {
		r.Request.Header.Set("Authorization", "Bearer "+key)
	}
}

func (r *RequestConfig) staticBearerKey() string {
	if r.authentication.headerOverride {
		return ""
	}
	if r.authentication.preference == authCredentialPreferenceBearer && r.Security.BearerAuth && r.APIKey != "" {
		return r.APIKey
	}
	if r.Security.AdminAPIKeyAuth && r.AdminAPIKey != "" {
		return r.AdminAPIKey
	}
	if r.Security.BearerAuth {
		return r.APIKey
	}
	return ""
}
