package openai_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	openai "github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

type vectorBatchDoer func(*http.Request) (*http.Response, error)

func (f vectorBatchDoer) Do(req *http.Request) (*http.Response, error) {
	return f(req)
}

type vectorBatchContextKey struct{}

type vectorBatchResult struct {
	batch *openai.VectorStoreFileBatch
	err   error
}

func vectorBatchService(doer vectorBatchDoer) openai.VectorStoreFileBatchService {
	return openai.NewVectorStoreFileBatchService(
		option.WithBaseURL("https://vector-batches.example/v1"),
		option.WithAPIKey("synthetic-key"),
		option.WithMaxRetries(0),
		option.WithHTTPClient(doer),
		option.WithHeader("X-Service", "kept"),
		option.WithHeader("X-Precedence", "service"),
	)
}

func vectorBatchCallOptions() []option.RequestOption {
	return []option.RequestOption{
		option.WithHeader("X-Precedence", "method"),
		option.WithHeader("X-Call", "kept"),
	}
}

func vectorBatchUpload(contents string) openai.FileNewParams {
	return openai.FileNewParams{
		File:    strings.NewReader(contents),
		Purpose: openai.FilePurposeAssistants,
	}
}

func vectorBatchStage(req *http.Request) (string, error) {
	switch req.Method + " " + req.URL.Path {
	case "POST /v1/files":
		return "upload", nil
	case "POST /v1/vector_stores/vs_test/file_batches":
		return "create", nil
	case "GET /v1/vector_stores/vs_test/file_batches/batch_created":
		return "poll", nil
	default:
		return "", fmt.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
	}
}

func vectorBatchResponse(req *http.Request, body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

func vectorBatchResponseBody(stage string) string {
	switch stage {
	case "upload":
		return `{"id":"file_uploaded"}`
	case "create":
		return `{"id":"batch_created","status":"in_progress"}`
	default:
		return `{"id":"batch_created","status":"completed"}`
	}
}

func checkVectorBatchRequest(t *testing.T, req *http.Request, stage string) {
	t.Helper()
	if req.Context().Value(vectorBatchContextKey{}) != "kept" {
		t.Error("request lost the caller context")
	}
	for key, want := range map[string]string{
		"Authorization": "Bearer synthetic-key",
		"X-Service":     "kept",
		"X-Precedence":  "method",
		"X-Call":        "kept",
	} {
		if got := req.Header.Get(key); got != want {
			t.Errorf("%s on %s = %q, want %q", key, stage, got, want)
		}
	}
	if stage != "upload" {
		if got := req.Header.Get("OpenAI-Beta"); got != "assistants=v2" {
			t.Errorf("beta header on %s = %q", stage, got)
		}
	}
	if stage == "poll" {
		if got := req.Header.Get("X-Stainless-Poll-Helper"); got != "true" {
			t.Errorf("poll helper header = %q", got)
		}
		if got := req.Header.Get("X-Stainless-Poll-Interval"); got != "7" {
			t.Errorf("poll interval header = %q", got)
		}
	}
}

func readVectorBatchUpload(req *http.Request) (string, error) {
	mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil {
		return "", err
	}
	if mediaType != "multipart/form-data" {
		return "", fmt.Errorf("upload content type = %q", mediaType)
	}
	reader := multipart.NewReader(req.Body, params["boundary"])
	fields := map[string]string{}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		data, readErr := io.ReadAll(part)
		closeErr := part.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return "", err
		}
		fields[part.FormName()] = string(data)
	}
	if len(fields) != 2 || fields["purpose"] != "assistants" {
		return "", fmt.Errorf("unexpected upload fields: %#v", fields)
	}
	return fields["file"], nil
}

func TestVectorStoreFileBatchHelperNewAndPoll(t *testing.T) {
	ctx := context.WithValue(context.Background(), vectorBatchContextKey{}, "kept")
	var stages []string
	service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
		stage, err := vectorBatchStage(req)
		if err != nil {
			return nil, err
		}
		stages = append(stages, stage)
		checkVectorBatchRequest(t, req, stage)
		if stage == "create" {
			var got, want any
			if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
				return nil, err
			}
			if err := json.Unmarshal([]byte(`{"file_ids":["file_existing"],"attributes":{"tag":"kept"}}`), &want); err != nil {
				return nil, err
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("batch body = %#v, want %#v", got, want)
			}
		}
		return vectorBatchResponse(req, vectorBatchResponseBody(stage)), nil
	})
	result, err := service.NewAndPoll(ctx, "vs_test", openai.VectorStoreFileBatchNewParams{
		FileIDs: []string{"file_existing"},
		Attributes: map[string]openai.VectorStoreFileBatchNewParamsAttributeUnion{
			"tag": {OfString: openai.String("kept")},
		},
	}, 7, vectorBatchCallOptions()...)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.ID != "batch_created" || result.Status != openai.VectorStoreFileBatchStatusCompleted {
		t.Fatalf("result = %#v, want batch_created/completed", result)
	}
	if !slices.Equal(stages, []string{"create", "poll"}) {
		t.Fatalf("request stages = %v, want create then poll", stages)
	}
}

func TestVectorStoreFileBatchHelperConcurrentUploads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.WithValue(context.Background(), vectorBatchContextKey{}, "kept")
		started := make(chan string, 2)
		release := make(chan struct{})
		done := make(chan vectorBatchResult, 1)
		var mu sync.Mutex
		var completedUploads int
		var stages, createdIDs []string
		service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
			stage, err := vectorBatchStage(req)
			if err != nil {
				return nil, err
			}
			checkVectorBatchRequest(t, req, stage)
			switch stage {
			case "upload":
				contents, err := readVectorBatchUpload(req)
				if err != nil {
					return nil, err
				}
				started <- contents
				<-release
				mu.Lock()
				completedUploads++
				mu.Unlock()
				return vectorBatchResponse(req, `{"id":"file_`+contents+`"}`), nil
			case "create":
				mu.Lock()
				completed := completedUploads
				mu.Unlock()
				if completed != 2 {
					t.Errorf("created batch after %d uploads, want 2", completed)
				}
				var body struct {
					FileIDs []string `json:"file_ids"`
				}
				if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
					return nil, err
				}
				createdIDs = body.FileIDs
			}
			stages = append(stages, stage)
			return vectorBatchResponse(req, vectorBatchResponseBody(stage)), nil
		})
		existingIDs := []string{"file_existing_1", "file_existing_2"}
		go func() {
			batch, err := service.UploadAndPoll(ctx, "vs_test",
				[]openai.FileNewParams{vectorBatchUpload("alpha"), vectorBatchUpload("beta")},
				existingIDs, 7, vectorBatchCallOptions()...)
			done <- vectorBatchResult{batch, err}
		}()
		synctest.Wait()
		if got := len(started); got != 2 {
			t.Errorf("concurrent uploads started = %d, want 2", got)
		}
		close(release)
		result := <-done
		if result.err != nil {
			t.Fatal(result.err)
		}
		if result.batch == nil || result.batch.ID != "batch_created" || result.batch.Status != openai.VectorStoreFileBatchStatusCompleted {
			t.Fatalf("result = %#v, want batch_created/completed", result.batch)
		}
		close(started)
		var contents []string
		for value := range started {
			contents = append(contents, value)
		}
		slices.Sort(contents)
		if !slices.Equal(contents, []string{"alpha", "beta"}) {
			t.Errorf("uploaded contents = %v", contents)
		}
		if len(createdIDs) != 4 || !slices.Equal(createdIDs[:2], existingIDs) {
			t.Fatalf("batch file IDs = %v, want existing IDs first", createdIDs)
		}
		uploadedIDs := slices.Clone(createdIDs[2:])
		slices.Sort(uploadedIDs)
		if !slices.Equal(uploadedIDs, []string{"file_alpha", "file_beta"}) {
			t.Errorf("uploaded file IDs = %v", uploadedIDs)
		}
		if !slices.Equal(stages, []string{"create", "poll"}) {
			t.Errorf("request stages after uploads = %v", stages)
		}
	})
}

func TestVectorStoreFileBatchHelperErrors(t *testing.T) {
	tests := []struct {
		name   string
		stages []string
		call   func(*openai.VectorStoreFileBatchService) (*openai.VectorStoreFileBatch, error)
	}{
		{
			name:   "new and poll",
			stages: []string{"create", "poll"},
			call: func(service *openai.VectorStoreFileBatchService) (*openai.VectorStoreFileBatch, error) {
				return service.NewAndPoll(context.Background(), "vs_test", openai.VectorStoreFileBatchNewParams{
					FileIDs: []string{"file_existing"},
				}, 7)
			},
		},
		{
			name:   "upload and poll",
			stages: []string{"upload", "create", "poll"},
			call: func(service *openai.VectorStoreFileBatchService) (*openai.VectorStoreFileBatch, error) {
				return service.UploadAndPoll(context.Background(), "vs_test",
					[]openai.FileNewParams{vectorBatchUpload("synthetic")}, nil, 7)
			},
		},
	}
	for _, test := range tests {
		for failIndex, failStage := range test.stages {
			t.Run(test.name+"/"+failStage, func(t *testing.T) {
				failure := errors.New("synthetic transport failure")
				var stages []string
				service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
					stage, err := vectorBatchStage(req)
					if err != nil {
						return nil, err
					}
					stages = append(stages, stage)
					if stage == failStage {
						return nil, failure
					}
					return vectorBatchResponse(req, vectorBatchResponseBody(stage)), nil
				})
				result, err := test.call(&service)
				if result != nil || !errors.Is(err, failure) {
					t.Fatalf("result = %#v, error = %v; want nil and original failure", result, err)
				}
				wantError := failure.Error()
				if failStage == "poll" {
					wantError = "vector store file batch poll: received " + wantError
				}
				if err.Error() != wantError {
					t.Errorf("error = %q, want %q", err.Error(), wantError)
				}
				if want := test.stages[:failIndex+1]; !slices.Equal(stages, want) {
					t.Fatalf("request stages = %v, want %v", stages, want)
				}
			})
		}
	}
}

func TestVectorStoreFileBatchHelperEmptyFiles(t *testing.T) {
	for _, files := range [][]openai.FileNewParams{nil, {}} {
		calls := 0
		service := vectorBatchService(func(*http.Request) (*http.Response, error) {
			calls++
			return nil, errors.New("unexpected request")
		})
		result, err := service.UploadAndPoll(context.Background(), "vs_test", files, []string{"file_existing"}, 7)
		const want = "No `files` provided to process. If you've already uploaded files you should use `.NewAndPoll()` instead"
		if result != nil || err == nil || err.Error() != want || calls != 0 {
			t.Errorf("result = %#v, error = %v, requests = %d", result, err, calls)
		}
	}
}

func TestVectorStoreFileBatchHelperCancelsFailedUploads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		failure := errors.New("synthetic upload failure")
		releaseFailure := make(chan struct{})
		releaseOther := make(chan struct{})
		started := make(chan string, 2)
		done := make(chan vectorBatchResult, 1)
		service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
			stage, err := vectorBatchStage(req)
			if err != nil {
				return nil, err
			}
			if stage != "upload" {
				return nil, fmt.Errorf("unexpected %s after upload failure", stage)
			}
			contents, err := readVectorBatchUpload(req)
			if err != nil {
				return nil, err
			}
			started <- contents
			if contents == "failure" {
				<-releaseFailure
				return nil, failure
			}
			select {
			case <-req.Context().Done():
				return nil, req.Context().Err()
			case <-releaseOther:
				return vectorBatchResponse(req, `{"id":"file_other"}`), nil
			}
		})
		go func() {
			batch, err := service.UploadAndPoll(context.Background(), "vs_test",
				[]openai.FileNewParams{vectorBatchUpload("failure"), vectorBatchUpload("other")}, nil, 7)
			done <- vectorBatchResult{batch, err}
		}()
		synctest.Wait()
		if got := len(started); got != 2 {
			t.Errorf("concurrent uploads started = %d, want 2", got)
		}
		close(releaseFailure)
		synctest.Wait()
		var result vectorBatchResult
		select {
		case result = <-done:
		default:
			t.Error("failed upload did not cancel its sibling")
			close(releaseOther)
			result = <-done
		}
		if result.batch != nil || !errors.Is(result.err, failure) || result.err.Error() != failure.Error() {
			t.Fatalf("result = %#v, error = %v; want original upload failure", result.batch, result.err)
		}
	})
}

type vectorBatchResponseBodyTracker struct {
	io.Reader
	closes int
}

func (b *vectorBatchResponseBodyTracker) Close() error {
	b.closes++
	return nil
}

func TestVectorStoreFileBatchHelperClosesCanceledSiblingResponse(t *testing.T) {
	for _, withError := range []bool{false, true} {
		t.Run(fmt.Sprintf("response_with_error=%t", withError), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				failure := errors.New("synthetic upload failure")
				siblingStarted := make(chan struct{})
				body := &vectorBatchResponseBodyTracker{Reader: strings.NewReader(`{"id":"file_other"}`)}
				service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
					stage, err := vectorBatchStage(req)
					if err != nil {
						return nil, err
					}
					if stage != "upload" {
						t.Errorf("unexpected %s after upload failure", stage)
						return nil, failure
					}
					contents, err := readVectorBatchUpload(req)
					if err != nil {
						return nil, err
					}
					if contents == "failure" {
						<-siblingStarted
						return nil, failure
					}
					close(siblingStarted)
					<-req.Context().Done()
					response := vectorBatchResponse(req, "")
					response.Body = body
					if withError {
						return response, req.Context().Err()
					}
					return response, nil
				})
				batch, err := service.UploadAndPoll(context.Background(), "vs_test",
					[]openai.FileNewParams{vectorBatchUpload("failure"), vectorBatchUpload("other")}, nil, 7)
				if batch != nil || !errors.Is(err, failure) {
					t.Errorf("batch = %#v, error = %v; want original upload failure", batch, err)
				}
				if body.closes != 1 {
					t.Errorf("sibling response closed %d times, want 1", body.closes)
				}
			})
		})
	}
}

func TestVectorStoreFileBatchHelperCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		started := make(chan struct{}, 2)
		done := make(chan vectorBatchResult, 1)
		service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
			stage, err := vectorBatchStage(req)
			if err != nil {
				return nil, err
			}
			if stage != "upload" {
				return nil, fmt.Errorf("unexpected %s after cancellation", stage)
			}
			started <- struct{}{}
			<-req.Context().Done()
			return nil, req.Context().Err()
		})
		go func() {
			batch, err := service.UploadAndPoll(ctx, "vs_test",
				[]openai.FileNewParams{vectorBatchUpload("alpha"), vectorBatchUpload("beta")}, nil, 7)
			done <- vectorBatchResult{batch, err}
		}()
		synctest.Wait()
		if got := len(started); got != 2 {
			t.Errorf("concurrent uploads started = %d, want 2", got)
		}
		cancel()
		result := <-done
		if result.batch != nil || !errors.Is(result.err, context.Canceled) {
			t.Fatalf("result = %#v, error = %v; want context cancellation", result.batch, result.err)
		}
	})
}

type vectorBatchReadFunc func([]byte) (int, error)

func (f vectorBatchReadFunc) Read(p []byte) (int, error) { return f(p) }

func TestVectorStoreFileBatchHelperBoundsWork(t *testing.T) {
	for _, tc := range []struct {
		name              string
		concurrency, want int
	}{
		{"default", 0, 16},
		{"serial", 1, 1},
		{"lower", 8, 8},
		{"higher", 18, 18},
		{"clamped", 100, 20},
	} {
		for _, fail := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/failure=%t", tc.name, fail), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					const count = 20
					want := tc.want
					var mu sync.Mutex
					reads, requests := 0, 0
					release := make(chan struct{})
					done := make(chan vectorBatchResult, 1)
					failure := errors.New("synthetic failure")
					files := make([]openai.FileNewParams, count)
					for i := range files {
						files[i] = openai.FileNewParams{File: vectorBatchReadFunc(func([]byte) (int, error) {
							mu.Lock()
							reads++
							mu.Unlock()
							return 0, io.EOF
						}), Purpose: openai.FilePurposeAssistants}
					}
					service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
						stage, err := vectorBatchStage(req)
						if err != nil {
							return nil, err
						}
						if stage == "upload" {
							mu.Lock()
							requests++
							mu.Unlock()
							<-release
							if fail {
								return nil, failure
							}
						} else if fail {
							t.Errorf("unexpected %s after failure", stage)
						}
						return vectorBatchResponse(req, vectorBatchResponseBody(stage)), nil
					})
					client := openai.NewClient(service.Options...)
					batches := client.VectorStores.FileBatches
					batches.MaxUploadConcurrency = tc.concurrency
					go func() {
						batch, err := batches.UploadAndPoll(context.Background(), "vs_test", files, nil, 7, vectorBatchCallOptions()...)
						done <- vectorBatchResult{batch, err}
					}()
					synctest.Wait()
					if reads != want || requests != want {
						t.Errorf("before release: reads=%d requests=%d, want %d each", reads, requests, want)
					}
					close(release)
					result := <-done
					if fail {
						if !errors.Is(result.err, failure) || result.batch != nil || reads != want || requests != want {
							t.Fatalf("failure result=%v reads=%d requests=%d", result, reads, requests)
						}
					} else if result.err != nil || result.batch == nil || reads != count || requests != count {
						t.Fatalf("success result=%v reads=%d requests=%d", result, reads, requests)
					}
				})
			})
		}
	}
}

func TestVectorStoreFileBatchHelperRejectsInvalidConcurrency(t *testing.T) {
	for _, concurrency := range []int{-1, -100} {
		read := false
		service := vectorBatchService(func(*http.Request) (*http.Response, error) {
			t.Error("unexpected request for invalid concurrency")
			return nil, errors.New("unexpected request")
		})
		files := []openai.FileNewParams{{File: vectorBatchReadFunc(func([]byte) (int, error) {
			read = true
			return 0, io.EOF
		}), Purpose: openai.FilePurposeAssistants}}
		service.MaxUploadConcurrency = concurrency
		batch, err := service.UploadAndPoll(context.Background(), "vs_test", files, nil, 7)
		if batch != nil || err == nil || read {
			t.Fatalf("concurrency=%d batch=%v err=%v read=%t", concurrency, batch, err, read)
		}
	}
}

func TestVectorStoreFileBatchHelperCanceledQueue(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
		cancel()
		return nil, ctx.Err()
	})
	service.MaxUploadConcurrency = 1
	files := []openai.FileNewParams{
		vectorBatchUpload("active"),
		{File: vectorBatchReadFunc(func([]byte) (int, error) {
			t.Error("read queued file after caller cancellation")
			return 0, io.EOF
		}), Purpose: openai.FilePurposeAssistants},
	}
	batch, err := service.UploadAndPoll(ctx, "vs_test", files, nil, 7)
	if batch != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("batch=%v error=%v, want cancellation", batch, err)
	}
}

func TestVectorStoreFileBatchServiceConcurrencyIsScoped(t *testing.T) {
	service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
		stage, err := vectorBatchStage(req)
		if err != nil {
			return nil, err
		}
		return vectorBatchResponse(req, vectorBatchResponseBody(stage)), nil
	})
	client := openai.NewClient(service.Options...)
	if service.MaxUploadConcurrency != 16 || client.VectorStores.FileBatches.MaxUploadConcurrency != 16 {
		t.Fatalf("constructor default: service=%d client=%d, want 16", service.MaxUploadConcurrency, client.VectorStores.FileBatches.MaxUploadConcurrency)
	}
	batches := client.VectorStores.FileBatches
	batches.MaxUploadConcurrency = -1
	if _, err := batches.UploadAndPoll(context.Background(), "vs_test", []openai.FileNewParams{vectorBatchUpload("alpha")}, nil, 7); err == nil {
		t.Fatal("copied batch service accepted negative concurrency")
	}
	if _, err := client.VectorStores.FileBatches.UploadAndPoll(context.Background(), "vs_test", []openai.FileNewParams{vectorBatchUpload("beta")}, nil, 7); err != nil {
		t.Fatalf("copy changed parent batch service: %v", err)
	}
	if _, err := batches.NewAndPoll(context.Background(), "vs_test", openai.VectorStoreFileBatchNewParams{FileIDs: []string{"file_existing"}}, 7); err != nil {
		t.Fatalf("NewAndPoll rejected irrelevant upload concurrency: %v", err)
	}
}

func TestVectorStoreFileBatchHelperCanceledBeforeReading(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	read := false
	file := openai.FileNewParams{File: vectorBatchReadFunc(func([]byte) (int, error) {
		read = true
		return 0, io.EOF
	}), Purpose: openai.FilePurposeAssistants}
	service := vectorBatchService(func(*http.Request) (*http.Response, error) {
		t.Error("request after cancellation")
		return nil, context.Canceled
	})
	batch, err := service.UploadAndPoll(ctx, "vs_test", []openai.FileNewParams{file}, nil, 7)
	if batch != nil || !errors.Is(err, context.Canceled) || read {
		t.Fatalf("batch=%v error=%v read=%t", batch, err, read)
	}
}

func TestVectorStoreFileBatchHelperCancellationDuringRead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reads := 0
	file := openai.FileNewParams{File: vectorBatchReadFunc(func(p []byte) (int, error) {
		reads++
		if reads == 1 {
			p[0] = 'x'
			cancel()
			return 1, nil
		}
		return 0, io.EOF
	}), Purpose: openai.FilePurposeAssistants}
	service := vectorBatchService(func(*http.Request) (*http.Response, error) {
		t.Error("request after serialization cancellation")
		return nil, context.Canceled
	})
	batch, err := service.UploadAndPoll(ctx, "vs_test", []openai.FileNewParams{file}, nil, 7)
	if batch != nil || !errors.Is(err, context.Canceled) || reads != 1 {
		t.Fatalf("batch=%v error=%v reads=%d", batch, err, reads)
	}
}

func TestVectorStoreFileBatchHelperPreservesFileMetadataAndRetries(t *testing.T) {
	for _, test := range []struct {
		name                  string
		reader                io.Reader
		filename, contentType string
	}{
		{"file wrapper", openai.File(strings.NewReader("payload"), "report.txt", "text/plain"), "report.txt", "text/plain"},
		{"named reader", vectorBatchNamedReader{strings.NewReader("payload")}, "report.txt", "application/octet-stream"},
	} {
		t.Run(test.name, func(t *testing.T) {
			attempts := 0
			var original []byte
			service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
				stage, err := vectorBatchStage(req)
				if err != nil {
					return nil, err
				}
				if stage == "upload" {
					attempts++
					body, err := io.ReadAll(req.Body)
					if err != nil {
						return nil, err
					}
					if attempts == 1 {
						original = body
					} else if string(body) != string(original) {
						t.Error("retry changed multipart body")
					}
					_, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
					if err != nil {
						return nil, err
					}
					reader := multipart.NewReader(strings.NewReader(string(body)), params["boundary"])
					found := false
					for {
						part, err := reader.NextPart()
						if errors.Is(err, io.EOF) {
							break
						}
						if err != nil {
							return nil, err
						}
						if part.FormName() == "file" {
							found = true
							if part.FileName() != test.filename || part.Header.Get("Content-Type") != test.contentType {
								t.Errorf("filename=%q type=%q", part.FileName(), part.Header.Get("Content-Type"))
							}
						}
						if err := part.Close(); err != nil {
							return nil, err
						}
					}
					if !found {
						t.Error("file missing")
					}
					if attempts == 1 {
						response := vectorBatchResponse(req, `{"error":{"message":"retry"}}`)
						response.StatusCode = http.StatusTooManyRequests
						response.Header.Set("Retry-After-Ms", "1")
						return response, nil
					}
				}
				return vectorBatchResponse(req, vectorBatchResponseBody(stage)), nil
			})
			batch, err := service.UploadAndPoll(context.Background(), "vs_test", []openai.FileNewParams{{File: test.reader, Purpose: openai.FilePurposeAssistants}}, nil, 7, option.WithMaxRetries(1))
			if err != nil || batch == nil || attempts != 2 {
				t.Fatalf("batch=%v err=%v attempts=%d", batch, err, attempts)
			}
		})
	}
}

type vectorBatchNamedReader struct{ io.Reader }

func (vectorBatchNamedReader) Name() string { return filepath.Join("synthetic", "report.txt") }

type receiptBody struct {
	io.ReadCloser
	once       sync.Once
	beforeRead func()
}

func (r *receiptBody) Read(p []byte) (int, error) {
	r.once.Do(r.beforeRead)
	return r.ReadCloser.Read(p)
}

func TestVectorStoreFileBatchUploadErrorKeepsFailingResponse(t *testing.T) {
	for _, scope := range []string{"call", "service"} {
		for _, status := range []int{http.StatusOK, http.StatusRequestEntityTooLarge} {
			t.Run(scope+"/"+http.StatusText(status), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					checkCapturedUploadError(t, scope, status)
				})
			})
		}
	}
}

func checkCapturedUploadError(t *testing.T, scope string, status int) {
	t.Helper()
	readingA, readingB := make(chan struct{}), make(chan struct{})
	service := vectorBatchService(func(req *http.Request) (*http.Response, error) {
		text, err := readVectorBatchUpload(req)
		if err != nil {
			return nil, err
		}
		// Let B return while A is decoding. Both response pointers have
		// been assigned before A returns its error.
		if text == "B" {
			<-readingA
			res := vectorBatchResponse(req, vectorBatchResponseBody("upload"))
			res.Header.Set("X-Request-ID", "B")
			res.Body = &receiptBody{ReadCloser: res.Body, beforeRead: func() { close(readingB) }}
			return res, nil
		}
		body := `{"error":{"message":"File too large","type":"invalid_request_error"}}`
		if status == http.StatusOK {
			body = "{" // A decoder error has no API error response to fall back on.
		}
		res := vectorBatchResponse(req, body)
		res.StatusCode = status
		res.Header.Set("X-Request-ID", "A")
		res.Body = &receiptBody{ReadCloser: res.Body, beforeRead: func() { close(readingA); <-readingB }}
		return res, nil
	})
	var raw *http.Response
	opts := []option.RequestOption{option.WithResponseInto(&raw)}
	if scope == "service" {
		service.Options = append(service.Options, opts...)
		opts = nil
	}
	files := []openai.FileNewParams{vectorBatchUpload("A"), vectorBatchUpload("B")}
	batch, err := service.UploadAndPoll(t.Context(), "vs_test", files, nil, 1, opts...)
	if batch != nil || err == nil {
		t.Fatal("expected the original upload failure and no batch")
	}
	if raw == nil || raw.StatusCode != status || raw.Header.Get("X-Request-ID") != "A" {
		t.Fatalf("expected the response for A with status %d", status)
	}
	var apiErr *openai.Error
	if status == http.StatusOK {
		if errors.As(err, &apiErr) {
			t.Fatal("expected a decoder error")
		}
	} else if !errors.As(err, &apiErr) || raw != apiErr.Response {
		t.Fatal("saved response and API error do not match")
	}
}
