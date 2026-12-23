package openai_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/pagination"
)

func TestModelsListAutoPagingFetchesOnDemand(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"next page", http.StatusOK, `{"object":"list","data":[{"id":"second"}],"first_id":"second","has_more":false,"last_id":"second"}`},
		{"invalid cursor", http.StatusBadRequest, `{"error":{"message":"invalid cursor"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				body := `{"object":"list","data":[{"id":"first"}],"first_id":"first","has_more":true,"last_id":"first"}`
				switch n := requests.Add(1); n {
				case 1:
					if r.URL.Query().Has("after") {
						t.Errorf("unexpected initial cursor: %s", r.URL)
					}
				case 2:
					if got := r.URL.Query().Get("after"); got != "first" {
						t.Errorf("after = %q, want first", got)
					}
					w.WriteHeader(tc.status)
					body = tc.body
				default:
					t.Errorf("unexpected request %d", n)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if _, err := io.WriteString(w, body); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()

			client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAPIKey("test"))
			var pager *pagination.PageAutoPager[openai.Model] = client.Models.ListAutoPaging(t.Context())
			if got := requests.Load(); got != 1 {
				t.Fatalf("requests before iteration = %d, want 1", got)
			}
			if !pager.Next() || pager.Current().ID != "first" || pager.Index() != 1 || pager.Err() != nil {
				t.Fatalf("first item = %q, index = %d, err = %v", pager.Current().ID, pager.Index(), pager.Err())
			}
			if got := requests.Load(); got != 1 {
				t.Fatalf("requests after first item = %d, want 1", got)
			}

			if tc.status == http.StatusOK {
				if !pager.Next() || pager.Current().ID != "second" || pager.Index() != 2 || pager.Err() != nil {
					t.Fatalf("second item = %q, index = %d, err = %v", pager.Current().ID, pager.Index(), pager.Err())
				}
				if pager.Next() || pager.Err() != nil {
					t.Fatalf("expected end of list, err = %v", pager.Err())
				}
			} else {
				var apiErr *openai.Error
				if pager.Next() || !errors.As(pager.Err(), &apiErr) || apiErr.StatusCode != tc.status || pager.Index() != 1 {
					t.Fatalf("expected cursor error after first item, index = %d, err = %v", pager.Index(), pager.Err())
				}
			}
			if got := requests.Load(); got != 2 {
				t.Fatalf("total requests = %d, want 2", got)
			}
		})
	}
}

func TestModelsListAutoPagingRejectsInvalidContinuation(t *testing.T) {
	for _, tc := range []struct {
		name string
		next string
	}{
		{"missing cursor", `{"object":"list","data":[{"id":"b"}],"first_id":"b","last_id":null,"has_more":true}`},
		{"repeated cursor", `{"object":"list","data":[{"id":"b"}],"first_id":"b","last_id":"cursor","has_more":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				body := tc.next
				switch calls.Add(1) {
				case 1:
					body = `{"object":"list","data":[{"id":"a"}],"first_id":"a","last_id":"cursor","has_more":true}`
				case 2:
				default:
					t.Error("unexpected request after invalid continuation")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if _, err := io.WriteString(w, body); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAPIKey("test"))
			pager := client.Models.ListAutoPaging(t.Context())
			if !pager.Next() || pager.Current().ID != "a" || !pager.Next() || pager.Current().ID != "b" {
				t.Fatalf("expected both pages before the invalid continuation, got %v", pager.Err())
			}
			if pager.Next() || pager.Err() == nil || pager.Next() || calls.Load() != 2 {
				t.Fatalf("expected a terminal error after two requests, got %v after %d", pager.Err(), calls.Load())
			}
		})
	}
}

func TestModelsListPaginatedLastID(t *testing.T) {
	calls := 0
	transport := paginationHTTPDoerFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		var body string
		switch req.URL.Query().Get("after") {
		case "":
			body = `{"object":"list","data":[{"id":"alpha"},{"id":"omega"}],"first_id":"alpha","last_id":"omega","has_more":true}`
		case "omega":
			body = `{"object":"list","data":[],"first_id":null,"last_id":null,"has_more":false}`
		default:
			return nil, errors.New("unexpected model cursor")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    req,
		}, nil
	})
	client := openai.NewClient(option.WithAPIKey("test"), option.WithHTTPClient(transport))
	page, err := client.Models.ListPaginated(t.Context(), openai.ModelListParams{})
	if err != nil {
		t.Fatal(err)
	}
	if page.LastID != "omega" || !page.JSON.LastID.Valid() {
		t.Fatalf("LastID = %q, want omega", page.LastID)
	}
	next, err := page.GetNextPage()
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || next == nil || next.LastID != "" || next.JSON.LastID.Raw() != "null" {
		t.Fatalf("expected a null last_id on the empty page after two calls, got %d calls", calls)
	}
}

func TestModelsListLegacyResponse(t *testing.T) {
	const catalog = `{"object":"list","data":[{"id":"a"},{"id":"b"}]}`
	const firstPage = `{"object":"list","data":[{"id":"a"}],"first_id":"a","last_id":"a","has_more":true}`
	const lastPage = `{"object":"list","data":[{"id":"b"}],"first_id":"b","last_id":"b","has_more":false}`
	for _, tc := range []struct {
		name    string
		first   string
		next    string
		wantErr bool
	}{
		{"legacy", catalog, "", false},
		{"paginated", firstPage, lastPage, false},
		{"legacy after cursor", firstPage, catalog, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				body := tc.first
				if after := r.URL.Query().Get("after"); after != "" {
					if after != "a" || tc.next == "" {
						t.Errorf("unexpected cursor %q", after)
					}
					body = tc.next
				}
				if _, err := io.WriteString(w, body); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAPIKey("test"))

			page, err := client.Models.List(t.Context())
			if tc.wantErr {
				if err == nil || page != nil {
					t.Error("List accepted a full catalog after a cursor")
				}
			} else if err != nil || page == nil || len(page.Data) != 2 || page.Data[0].ID != "a" || page.Data[1].ID != "b" {
				t.Errorf("List did not return [a, b], err = %v", err)
			}

			pager := client.Models.ListAutoPaging(t.Context())
			if !pager.Next() || pager.Current().ID != "a" {
				t.Fatalf("expected first model a, err = %v", pager.Err())
			}
			if !tc.wantErr && (!pager.Next() || pager.Current().ID != "b") {
				t.Fatalf("expected second model b, err = %v", pager.Err())
			}
			if pager.Next() {
				t.Errorf("unexpected extra model %q", pager.Current().ID)
			}
			if (pager.Err() != nil) != tc.wantErr {
				t.Errorf("pager.Err() = %v, wantErr = %t", pager.Err(), tc.wantErr)
			}
		})
	}
}
