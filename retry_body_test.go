package openai_test

import (
	"bytes"
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

func TestBytesReaderRetryPreservesOffset(t *testing.T) {
	const payload = "request body"
	reader := bytes.NewReader([]byte("prefix" + payload))
	if _, err := reader.Seek(int64(len("prefix")), io.SeekStart); err != nil {
		t.Fatal(err)
	}

	var first io.ReadCloser
	transport := retryDelayRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.ContentLength != int64(len(payload)) {
			t.Errorf("ContentLength = %d, want %d", req.ContentLength, len(payload))
		}
		if first == nil {
			// An early response can arrive while the transport is still uploading.
			first = req.Body
			return &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Header:     http.Header{"Retry-After-Ms": {"1"}},
				Body:       http.NoBody,
			}, nil
		}

		var uploads sync.WaitGroup
		for i, body := range []io.ReadCloser{first, req.Body} {
			uploads.Go(func() {
				data, err := io.ReadAll(body)
				if closeErr := body.Close(); closeErr != nil {
					t.Error(closeErr)
				}
				if err != nil || string(data) != payload {
					t.Errorf("attempt %d read %q, %v; want %q", i+1, data, err, payload)
				}
			})
		}
		uploads.Wait()
		return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
	})
	client := openai.NewClient(option.WithAPIKey("test"), option.WithMaxRetries(1),
		option.WithHTTPClient(&http.Client{Transport: transport}))
	if err := client.Post(t.Context(), "upload", reader, nil); err != nil {
		t.Fatal(err)
	}
	if reader.Len() != len(payload) {
		t.Errorf("caller has %d unread bytes, want %d", reader.Len(), len(payload))
	}
}
