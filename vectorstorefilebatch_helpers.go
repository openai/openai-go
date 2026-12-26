package openai

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"sync"

	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
)

// Create a vector store file batch and polls the API until the task is complete.
// Pass 0 for pollIntervalMs to enable default polling interval.
func (r *VectorStoreFileBatchService) NewAndPoll(ctx context.Context, vectorStoreId string, body VectorStoreFileBatchNewParams, pollIntervalMs int, opts ...option.RequestOption) (res *VectorStoreFileBatch, err error) {
	return newVectorStoreFileBatchAndPoll(r, ctx, vectorStoreId, body, pollIntervalMs, opts...)
}

// Uploads the given files concurrently and then creates a vector store file batch.
//
// If you've already uploaded certain files that you want to include in this batch
// then you can pass their IDs through the file_ids argument.
//
// Pass 0 for pollIntervalMs to enable default polling interval.
//
// If an upload fails, the helper returns its error and cancels sibling uploads.
// For parallel uploads, [option.WithResponseInto] is updated after the workers
// finish. On upload error it receives that upload's response when available.
func (r *VectorStoreFileBatchService) UploadAndPoll(ctx context.Context, vectorStoreID string, files []FileNewParams, fileIDs []string, pollIntervalMs int, opts ...option.RequestOption) (*VectorStoreFileBatch, error) {
	return uploadVectorStoreFileBatchAndPoll(r, ctx, vectorStoreID, files, fileIDs, pollIntervalMs, opts...)
}

const defaultVectorStoreFileBatchUploadConcurrency = 16

func newVectorStoreFileBatchAndPoll(r *VectorStoreFileBatchService, ctx context.Context, vectorStoreId string, body VectorStoreFileBatchNewParams, pollIntervalMs int, opts ...option.RequestOption) (res *VectorStoreFileBatch, err error) {
	batch, err := r.New(ctx, vectorStoreId, body, opts...)
	if err != nil {
		return nil, err
	}
	return r.PollStatus(ctx, vectorStoreId, batch.ID, pollIntervalMs, opts...)
}

func uploadVectorStoreFileBatchAndPoll(r *VectorStoreFileBatchService, ctx context.Context, vectorStoreID string, files []FileNewParams, fileIDs []string, pollIntervalMs int, opts ...option.RequestOption) (*VectorStoreFileBatch, error) {
	maxConcurrency := r.MaxUploadConcurrency
	if maxConcurrency < 0 {
		return nil, errors.New("vector store file batch: MaxUploadConcurrency must not be negative")
	}
	if maxConcurrency == 0 {
		maxConcurrency = defaultVectorStoreFileBatchUploadConcurrency
	}
	if len(files) <= 0 {
		return nil, errors.New("No `files` provided to process. If you've already uploaded files you should use `.NewAndPoll()` instead")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	uploadCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	filesService := NewFileService(r.Options...)

	uploadedFileIDs := make(chan string, len(files))
	type uploadResponse struct {
		target **http.Response
		reply  *http.Response
	}
	var failed, last uploadResponse
	var firstError error
	var failureOnce sync.Once
	wg := sync.WaitGroup{}

	// Bound active uploads, including multipart bodies buffered for retries.
	var next int
	var mu sync.Mutex
	workerCount := min(maxConcurrency, len(files))
	for range workerCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var local uploadResponse
			uploadOpts := opts
			if workerCount > 1 {
				// Concurrent requests must not write to the caller's shared pointer.
				uploadOpts = append(slices.Clone(opts), requestconfig.RequestOptionFunc(func(cfg *requestconfig.RequestConfig) error {
					if cfg.ResponseInto != nil {
						local.target = cfg.ResponseInto
						cfg.ResponseInto = &local.reply
					}
					return nil
				}))
			}
			for {
				mu.Lock()
				if next == len(files) || uploadCtx.Err() != nil {
					mu.Unlock()
					return
				}
				file := files[next]
				next++
				mu.Unlock()
				if file.File != nil {
					file.File = vectorBatchReader{uploadCtx, file.File}
				}
				local = uploadResponse{}
				fileObj, err := filesService.New(uploadCtx, file, uploadOpts...)
				if err != nil {
					failureOnce.Do(func() {
						firstError = err
						failed = local
						cancel()
					})
					return
				}
				if local.target != nil {
					mu.Lock()
					last = local
					mu.Unlock()
				}
				uploadedFileIDs <- fileObj.ID
			}
		}()
	}

	wg.Wait()
	close(uploadedFileIDs)

	if firstError != nil {
		if failed.target != nil {
			*failed.target = failed.reply
		}
		return nil, firstError
	}
	if last.target != nil {
		*last.target = last.reply
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	for id := range uploadedFileIDs {
		fileIDs = append(fileIDs, id)
	}

	return r.NewAndPoll(ctx, vectorStoreID, VectorStoreFileBatchNewParams{
		FileIDs: fileIDs,
	}, pollIntervalMs, opts...)
}

// Check cancellation between reads without taking ownership of caller readers.
// An already-blocked Read still needs to be released by its owner.
type vectorBatchReader struct {
	ctx context.Context
	io.Reader
}

func (r vectorBatchReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(p)
}

func (r vectorBatchReader) Filename() string {
	if named, ok := r.Reader.(interface{ Filename() string }); ok {
		return named.Filename()
	}
	if named, ok := r.Reader.(interface{ Name() string }); ok {
		return filepath.Base(named.Name())
	}
	return "anonymous_file"
}

func (r vectorBatchReader) ContentType() string {
	if typed, ok := r.Reader.(interface{ ContentType() string }); ok {
		return typed.ContentType()
	}
	return "application/octet-stream"
}
