package apierror

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDumpMissingMetadata(t *testing.T) {
	for _, e := range []*Error{nil, {}} {
		if e.DumpRequest(true) != nil || e.DumpResponse(true) != nil {
			t.Error("expected nil when HTTP metadata is missing")
		}
	}
}

func TestDumpPartialMetadata(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "https://example.com", strings.NewReader("test request"))
	if err != nil {
		t.Fatal(err)
	}
	e := &Error{Request: req}
	if e.DumpResponse(false) != nil || !bytes.HasSuffix(e.DumpRequest(true), []byte("test request")) {
		t.Fatal("expected only the request dump")
	}

	rec := httptest.NewRecorder()
	rec.WriteHeader(http.StatusBadRequest)
	_, _ = rec.WriteString("test response")
	res := rec.Result()
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	e = &Error{Response: res}
	if e.DumpRequest(false) != nil || !bytes.HasSuffix(e.DumpResponse(true), []byte("test response")) {
		t.Fatal("expected only the response dump")
	}
}
