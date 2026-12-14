package bedrock

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/openai/openai-go/v4/option"
)

func TestNewClientOptionsRejectsNilContext(t *testing.T) {
	var nilContext context.Context
	_, err := newClientOptions(nilContext, Config{}, time.Now)
	if err == nil || !strings.Contains(err.Error(), "nil context") {
		t.Fatalf("error = %v", err)
	}
}

func TestProviderFinalizerRejectsConflictingOpenAIOptions(t *testing.T) {
	tests := []struct {
		name    string
		option  option.RequestOption
		message string
	}{
		{"API key", option.WithAPIKey("openai-key"), "OpenAI API key"},
		{"admin API key", option.WithAdminAPIKey("openai-admin-key"), "OpenAI API key"},
		{"base URL", option.WithBaseURL("https://other.example/v1"), "option.WithBaseURL"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transportCalls := 0
			client, err := NewClient(context.Background(), Config{
				APIKey:  "bedrock-key",
				BaseURL: "https://bedrock.example/openai/v1",
			},
				option.WithMaxRetries(0),
				test.option,
				option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					transportCalls++
					return successfulResponse(req), nil
				})}),
			)
			if err != nil {
				t.Fatal(err)
			}
			var response *http.Response
			err = client.Get(context.Background(), "/models", nil, &response)
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error = %v, want substring %q", err, test.message)
			}
			if transportCalls != 0 {
				t.Fatalf("transport calls = %d", transportCalls)
			}
		})
	}
}

type httpDoerFunc func(*http.Request) (*http.Response, error)

func (f httpDoerFunc) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestAuthenticatedModesRejectCustomHTTPDoer(t *testing.T) {
	clearAWSEnvironment(t)
	tests := []struct {
		name   string
		config Config
	}{
		{
			name: "SigV4",
			config: Config{
				AWSRegion:          "us-east-1",
				AWSAccessKeyID:     "access-key",
				AWSSecretAccessKey: "secret-key",
			},
		},
		{
			name:   "bearer",
			config: Config{APIKey: "bedrock-key", BaseURL: "https://bedrock.example/openai/v1"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			doerCalls := 0
			client, err := NewClient(context.Background(), test.config,
				option.WithMaxRetries(0),
				option.WithHTTPClient(httpDoerFunc(func(req *http.Request) (*http.Response, error) {
					doerCalls++
					return successfulResponse(req), nil
				})),
			)
			if err != nil {
				t.Fatal(err)
			}

			var response *http.Response
			err = client.Get(context.Background(), "/models", nil, &response)
			if err == nil || !strings.Contains(err.Error(), "custom HTTP doers cannot guarantee redirect safety") {
				t.Fatalf("error = %v", err)
			}
			if doerCalls != 0 {
				t.Fatalf("custom HTTP doer calls = %d", doerCalls)
			}
		})
	}
}

func TestSkipAuthAllowsExplicitGatewayCredentials(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "ambient-openai-key")
	tests := []struct {
		name          string
		option        option.RequestOption
		authorization string
	}{
		{"API key", option.WithAPIKey("gateway-key"), "Bearer gateway-key"},
		{"admin API key", option.WithAdminAPIKey("gateway-admin-key"), "Bearer gateway-admin-key"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var request *http.Request
			client, err := NewClient(context.Background(), Config{
				SkipAuth: true,
				BaseURL:  "http://127.0.0.1/openai/v1",
			}, test.option, option.WithHTTPClient(httpDoerFunc(func(req *http.Request) (*http.Response, error) {
				request = req
				return successfulResponse(req), nil
			})))
			if err != nil {
				t.Fatal(err)
			}
			var response *http.Response
			if err := client.Get(context.Background(), "/models", nil, &response); err != nil {
				t.Fatal(err)
			}
			if got := request.Header.Get("Authorization"); got != test.authorization {
				t.Fatalf("Authorization = %q, want %q", got, test.authorization)
			}
		})
	}
}

func TestEnvironmentBearerRefreshesAndFailsSafelyWhenRemoved(t *testing.T) {
	clearAWSEnvironment(t)
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", "first-token")

	var authorizations []string
	client, err := NewClient(context.Background(), Config{},
		option.WithMaxRetries(0),
		option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			authorizations = append(authorizations, req.Header.Get("Authorization"))
			return successfulResponse(req), nil
		})}),
	)
	if err != nil {
		t.Fatal(err)
	}

	var response *http.Response
	if requestErr := client.Get(context.Background(), "/models", nil, &response); requestErr != nil {
		t.Fatal(requestErr)
	}
	if setEnvErr := os.Setenv("AWS_BEARER_TOKEN_BEDROCK", "second-token"); setEnvErr != nil {
		t.Fatal(setEnvErr)
	}
	if requestErr := client.Get(context.Background(), "/models", nil, &response); requestErr != nil {
		t.Fatal(requestErr)
	}
	if got := strings.Join(authorizations, ","); got != "Bearer first-token,Bearer second-token" {
		t.Fatalf("authorizations = %q", got)
	}

	if unsetEnvErr := os.Unsetenv("AWS_BEARER_TOKEN_BEDROCK"); unsetEnvErr != nil {
		t.Fatal(unsetEnvErr)
	}
	err = client.Get(context.Background(), "/models", nil, &response)
	if err == nil || !strings.Contains(err.Error(), "failed to resolve a bearer credential") {
		t.Fatalf("error = %v", err)
	}
}

func TestCredentialWhitespaceIsTrimmed(t *testing.T) {
	t.Run("configured bearer credential", func(t *testing.T) {
		mode, provider, _, err := resolveAuthMode(Config{APIKey: " \tbedrock-token\n"})
		if err != nil {
			t.Fatal(err)
		}
		if mode != authModeBearer {
			t.Fatalf("auth mode = %v, want %v", mode, authModeBearer)
		}
		token, err := provider(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if token != "bedrock-token" {
			t.Fatalf("token = %q, want %q", token, "bedrock-token")
		}
	})

	t.Run("environment bearer credential", func(t *testing.T) {
		clearAWSEnvironment(t)
		t.Setenv("AWS_BEARER_TOKEN_BEDROCK", " \tbedrock-token\n")
		mode, provider, _, err := resolveAuthMode(Config{})
		if err != nil {
			t.Fatal(err)
		}
		if mode != authModeBearer {
			t.Fatalf("auth mode = %v, want %v", mode, authModeBearer)
		}
		token, err := provider(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if token != "bedrock-token" {
			t.Fatalf("token = %q, want %q", token, "bedrock-token")
		}
	})

	t.Run("static AWS credentials", func(t *testing.T) {
		provider := explicitAWSCredentialsProvider(Config{
			AWSAccessKeyID:     " access-key\n",
			AWSSecretAccessKey: "\tsecret-key ",
			AWSSessionToken:    " session-token\t",
		})
		credentials, err := provider.Retrieve(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if credentials.AccessKeyID != "access-key" {
			t.Fatalf("access key ID = %q, want %q", credentials.AccessKeyID, "access-key")
		}
		if credentials.SecretAccessKey != "secret-key" {
			t.Fatalf("secret access key = %q, want %q", credentials.SecretAccessKey, "secret-key")
		}
		if credentials.SessionToken != "session-token" {
			t.Fatalf("session token = %q, want %q", credentials.SessionToken, "session-token")
		}
	})

	t.Run("bearer provider output", func(t *testing.T) {
		var authorization string
		client, err := NewClient(context.Background(), Config{
			BaseURL: "https://bedrock.example/openai/v1",
			BedrockTokenProvider: func(context.Context) (string, error) {
				return " \tprovider-token\n", nil
			},
		}, option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			authorization = req.Header.Get("Authorization")
			return successfulResponse(req), nil
		})}))
		if err != nil {
			t.Fatal(err)
		}
		var response *http.Response
		if err := client.Get(context.Background(), "/models", nil, &response); err != nil {
			t.Fatal(err)
		}
		if authorization != "Bearer provider-token" {
			t.Fatalf("Authorization = %q, want %q", authorization, "Bearer provider-token")
		}
	})
}

func TestBearerProviderFailuresAreSafe(t *testing.T) {
	cause := errors.New("provider internals")
	tests := []struct {
		name     string
		provider TokenProvider
		message  string
		cause    error
	}{
		{
			name: "provider error",
			provider: func(context.Context) (string, error) {
				return "", cause
			},
			message: "failed to resolve a bearer credential",
			cause:   cause,
		},
		{
			name: "empty credential",
			provider: func(context.Context) (string, error) {
				return " ", nil
			},
			message: "must return a non-empty string",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transportCalls := 0
			client, err := NewClient(context.Background(), Config{
				BaseURL:              "https://bedrock.example/openai/v1",
				BedrockTokenProvider: test.provider,
			},
				option.WithMaxRetries(0),
				option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					transportCalls++
					return successfulResponse(req), nil
				})}),
			)
			if err != nil {
				t.Fatal(err)
			}
			var response *http.Response
			err = client.Get(context.Background(), "/models", nil, &response)
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error = %v, want substring %q", err, test.message)
			}
			if test.cause != nil && !errors.Is(err, test.cause) {
				t.Fatal("provider cause was not preserved")
			}
			if transportCalls != 0 {
				t.Fatalf("transport calls = %d", transportCalls)
			}
		})
	}
}

func TestBearerProviderFailuresRemainRetryable(t *testing.T) {
	var providerCalls, transportCalls int
	var retries []option.RetryEvent
	client, err := NewClient(context.Background(), Config{
		BaseURL: "https://bedrock.example/openai/v1",
		BedrockTokenProvider: func(context.Context) (string, error) {
			providerCalls++
			if providerCalls == 1 {
				return "", errors.New("temporary provider failure")
			}
			return "token", nil
		},
	},
		option.WithMaxRetries(1),
		option.WithMaxRetryDelay(time.Millisecond),
		option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
		option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			transportCalls++
			return successfulResponse(req), nil
		})}),
	)
	if err != nil {
		t.Fatal(err)
	}
	var response *http.Response
	if err := client.Get(context.Background(), "/models", nil, &response); err != nil {
		t.Fatal(err)
	}
	if len(retries) != 1 || retries[0].Reason != "authentication" || retries[0].Attempt != 0 || retries[0].NextAttempt != 1 {
		t.Fatalf("unexpected bearer retry: %+v", retries)
	}
	if providerCalls != 2 || transportCalls != 1 {
		t.Fatalf("provider calls = %d, transport calls = %d", providerCalls, transportCalls)
	}
}

func TestMissingDefaultCredentialsUsesActionableError(t *testing.T) {
	clearAWSEnvironment(t)
	credentialsPath, configPath := writeAWSFiles(t, "", "")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", credentialsPath)
	t.Setenv("AWS_CONFIG_FILE", configPath)

	_, err := NewClient(context.Background(), Config{AWSRegion: "us-east-1"})
	if err == nil || err.Error() != missingCredentialsMessage {
		t.Fatalf("error = %v", err)
	}
}

func TestMalformedAWSConfigUsesSafeError(t *testing.T) {
	clearAWSEnvironment(t)
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", dir)
	credentialsPath, _ := writeAWSFiles(t, "", "")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", credentialsPath)

	_, err := NewClient(context.Background(), Config{AWSRegion: "us-east-1", AWSProfile: "broken"})
	if err == nil || err.Error() != credentialResolutionMessage {
		t.Fatalf("error = %v", err)
	}
}

func TestExplicitAWSCredentialsWithRegionIgnoreMalformedAmbientConfig(t *testing.T) {
	clearAWSEnvironment(t)
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", dir)
	tests := []struct {
		name   string
		config Config
	}{
		{
			name: "static credentials",
			config: Config{
				AWSRegion:          "us-east-1",
				AWSAccessKeyID:     "access-key",
				AWSSecretAccessKey: "secret-key",
			},
		},
		{
			name: "credentials provider",
			config: Config{
				AWSRegion: "us-east-1",
				AWSCredentialsProvider: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
					return aws.Credentials{AccessKeyID: "access-key", SecretAccessKey: "secret-key"}, nil
				}),
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transportCalls := 0
			client, err := NewClient(context.Background(), test.config, option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				transportCalls++
				return successfulResponse(req), nil
			})}))
			if err != nil {
				t.Fatal(err)
			}
			var response *http.Response
			if err := client.Get(context.Background(), "/models", nil, &response); err != nil {
				t.Fatal(err)
			}
			if transportCalls != 1 {
				t.Fatalf("transport calls = %d", transportCalls)
			}
		})
	}
}

func TestCanonicalEndpointInfersSigningRegion(t *testing.T) {
	clearAWSEnvironment(t)
	var request *http.Request
	client, err := NewClient(context.Background(), Config{
		BaseURL:            "https://bedrock-mantle.eu-west-1.api.aws/openai/v1",
		AWSAccessKeyID:     "access-key",
		AWSSecretAccessKey: "secret-key",
	}, option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		request = req
		return successfulResponse(req), nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	var response *http.Response
	if err := client.Get(context.Background(), "/models", nil, &response); err != nil {
		t.Fatal(err)
	}
	if got := request.Header.Get("Authorization"); !strings.Contains(got, "/eu-west-1/bedrock-mantle/aws4_request") {
		t.Fatalf("Authorization = %q", got)
	}
}

type signerFunc func(context.Context, aws.Credentials, *http.Request, string, string, string, time.Time, ...func(*v4.SignerOptions)) error

func (f signerFunc) SignHTTP(
	ctx context.Context,
	credentials aws.Credentials,
	req *http.Request,
	payloadHash string,
	service string,
	region string,
	signingTime time.Time,
	options ...func(*v4.SignerOptions),
) error {
	return f(ctx, credentials, req, payloadHash, service, region, signingTime, options...)
}

func TestSigV4MiddlewareRejectsUnsafeRequests(t *testing.T) {
	baseURL, _ := url.Parse("https://bedrock-mantle.us-east-1.api.aws/openai/v1/")
	validCredentials := aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		return aws.Credentials{AccessKeyID: "access-key", SecretAccessKey: "secret-key"}, nil
	})
	tests := []struct {
		name    string
		request func() *http.Request
		config  aws.Config
		message string
	}{
		{
			name: "cross origin",
			request: func() *http.Request {
				req, _ := http.NewRequest(http.MethodGet, "https://attacker.example/models", nil)
				return req
			},
			config:  aws.Config{Region: "us-east-1", Credentials: validCredentials},
			message: "origin other than",
		},
		{
			name: "custom authorization",
			request: func() *http.Request {
				req, _ := http.NewRequest(http.MethodGet, "https://bedrock-mantle.us-east-1.api.aws/openai/v1/models", nil)
				req.Header.Set("Authorization", "Bearer custom")
				return req
			},
			config:  aws.Config{Region: "us-east-1", Credentials: validCredentials},
			message: "custom `Authorization` header",
		},
		{
			name: "endpoint region mismatch",
			request: func() *http.Request {
				req, _ := http.NewRequest(http.MethodGet, "https://bedrock-mantle.us-east-1.api.aws/openai/v1/models", nil)
				return req
			},
			config:  aws.Config{Region: "us-west-2", Credentials: validCredentials},
			message: "does not match",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transportCalls := 0
			response, err := sigV4Middleware(baseURL, test.config, v4.NewSigner(), time.Now)(test.request(), func(req *http.Request) (*http.Response, error) {
				transportCalls++
				return successfulResponse(req), nil
			})
			if response != nil {
				if closeErr := response.Body.Close(); closeErr != nil {
					t.Fatalf("close response body: %v", closeErr)
				}
			}
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error = %v, want substring %q", err, test.message)
			}
			if transportCalls != 0 {
				t.Fatalf("transport calls = %d", transportCalls)
			}
		})
	}
}

func TestSigV4MiddlewareCredentialAndSignerFailures(t *testing.T) {
	baseURL, _ := url.Parse("https://bedrock-mantle.us-east-1.api.aws/openai/v1/")
	cause := errors.New("internal failure")
	tests := []struct {
		name    string
		config  aws.Config
		signer  httpSigner
		message string
	}{
		{
			name: "credential provider failure",
			config: aws.Config{Region: "us-east-1", Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
				return aws.Credentials{}, cause
			})},
			signer:  v4.NewSigner(),
			message: credentialResolutionMessage,
		},
		{
			name: "empty credentials",
			config: aws.Config{Region: "us-east-1", Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
				return aws.Credentials{}, nil
			})},
			signer:  v4.NewSigner(),
			message: credentialResolutionMessage,
		},
		{
			name: "signer failure",
			config: aws.Config{Region: "us-east-1", Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
				return aws.Credentials{AccessKeyID: "access-key", SecretAccessKey: "secret-key"}, nil
			})},
			signer: signerFunc(func(context.Context, aws.Credentials, *http.Request, string, string, string, time.Time, ...func(*v4.SignerOptions)) error {
				return cause
			}),
			message: "failed to sign",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodPost, "https://bedrock-mantle.us-east-1.api.aws/openai/v1/responses", strings.NewReader("body"))
			contentLength := req.ContentLength
			response, err := sigV4Middleware(baseURL, test.config, test.signer, time.Now)(req, func(req *http.Request) (*http.Response, error) {
				t.Fatal("transport must not be called")
				return nil, nil
			})
			if response != nil {
				if closeErr := response.Body.Close(); closeErr != nil {
					t.Fatalf("close response body: %v", closeErr)
				}
			}
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error = %v, want substring %q", err, test.message)
			}
			if test.name != "empty credentials" && !errors.Is(err, cause) {
				t.Fatal("underlying cause was not preserved")
			}
			if req.ContentLength != contentLength {
				t.Fatalf("ContentLength = %d, want %d", req.ContentLength, contentLength)
			}
		})
	}
}

type testReadCloser struct {
	reader   io.Reader
	readErr  error
	closeErr error
	closed   bool
}

func (r *testReadCloser) Read(p []byte) (int, error) {
	if r.readErr != nil {
		return 0, r.readErr
	}
	return r.reader.Read(p)
}

func (r *testReadCloser) Close() error {
	r.closed = true
	return r.closeErr
}

func TestMaterializeReplayableBodyFailuresAndReset(t *testing.T) {
	readCause := errors.New("read failure")
	closeCause := errors.New("close failure")
	tests := []struct {
		name  string
		body  io.ReadCloser
		cause error
	}{
		{"read failure", &testReadCloser{reader: strings.NewReader("body"), readErr: readCause}, readCause},
		{"close failure", &testReadCloser{reader: strings.NewReader("body"), closeErr: closeCause}, closeCause},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := &http.Request{
				Body: test.body,
				GetBody: func() (io.ReadCloser, error) {
					return io.NopCloser(strings.NewReader("body")), nil
				},
			}
			_, err := materializeReplayableBody(req)
			if err == nil || !errors.Is(err, test.cause) {
				t.Fatalf("error = %v", err)
			}
			if !test.body.(*testReadCloser).closed {
				t.Fatal("request body was not closed")
			}
		})
	}

	req, _ := http.NewRequest(http.MethodPost, "https://bedrock.example/responses", strings.NewReader("replay me"))
	body, err := materializeReplayableBody(req)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "replay me" {
		t.Fatalf("body = %q", body)
	}
	replayed, err := req.GetBody()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if closeErr := replayed.Close(); closeErr != nil {
			t.Errorf("close replayed request body: %v", closeErr)
		}
	}()
	replayedBody, err := io.ReadAll(replayed)
	if err != nil {
		t.Fatal(err)
	}
	if string(replayedBody) != "replay me" {
		t.Fatalf("replayed body = %q", replayedBody)
	}
}

func TestBaseURLHelpers(t *testing.T) {
	if normalizeBaseURL(nil) != nil {
		t.Fatal("normalizeBaseURL(nil) must return nil")
	}
	if !sameBaseURL(nil, nil) || sameBaseURL(nil, &url.URL{}) {
		t.Fatal("unexpected nil base URL comparison")
	}
}

func TestRetryObserverAfterRecoveredBearerFailure(t *testing.T) {
	var providerCalls, sends int
	var retries []option.RetryEvent
	client, err := NewClient(t.Context(), Config{
		BaseURL: "https://bedrock.example/openai/v1",
		BedrockTokenProvider: func(context.Context) (string, error) {
			providerCalls++
			if providerCalls == 1 {
				return "", errors.New("temporary provider failure")
			}
			return "synthetic", nil
		},
	},
		option.WithMaxRetries(1),
		option.WithMaxRetryDelay(time.Millisecond),
		option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
			// The caller recovers from a token failure within the first SDK attempt.
			if providerCalls == 0 {
				if res, err := next(req.Clone(req.Context())); err == nil || res != nil {
					return res, err
				}
			}
			return next(req)
		}),
		option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			sends++
			if sends == 1 {
				return nil, context.DeadlineExceeded
			}
			return successfulResponse(req), nil
		})}),
		option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Models.List(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(retries) != 1 || retries[0].Reason != "timeout" || retries[0].Attempt != 1 || sends != 2 {
		t.Fatalf("unexpected transport retry: %+v", retries)
	}
}

func TestRetryObserverMiddlewareReplacesBearerFailure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		replace error
		want    string
	}{
		{"caller timeout", context.DeadlineExceeded, "timeout"},
		{"caller error", errors.New("unavailable"), "connection"},
		{"wrapped provider failure", nil, "authentication"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var retries []option.RetryEvent
			providerErr := errors.New("unavailable")
			client, err := NewClient(t.Context(), Config{
				BaseURL: "https://bedrock.example/openai/v1",
				BedrockTokenProvider: func(context.Context) (string, error) {
					return "", providerErr
				},
			},
				option.WithMaxRetries(1),
				option.WithMaxRetryDelay(time.Millisecond),
				option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
					res, err := next(req)
					if res != nil || !errors.Is(err, providerErr) {
						t.Fatal("expected credential failure")
					}
					if tc.replace != nil {
						return nil, tc.replace
					}
					return nil, fmt.Errorf("middleware: %w", err)
				}),
				option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					t.Fatal("unexpected transport call")
					return nil, nil
				})}),
				option.WithOnRetry(func(_ context.Context, e option.RetryEvent) { retries = append(retries, e) }),
			)
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.Models.List(t.Context())
			wantErr := tc.replace
			if wantErr == nil {
				wantErr = providerErr
			}
			if !errors.Is(err, wantErr) || len(retries) != 1 || retries[0].Attempt != 0 || retries[0].Reason != tc.want {
				t.Fatalf("unexpected error or retry: err=%v retries=%+v", err, retries)
			}
		})
	}
}
