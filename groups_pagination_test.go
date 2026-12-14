package openai_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"

	openai "github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/pagination"
)

type groupPageResponse struct {
	after, body string
}

func groupPages(t *testing.T, pages []groupPageResponse) openai.Client {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(calls.Add(1)) - 1
		if i >= len(pages) || r.URL.Query().Get("after") != pages[i].after {
			t.Errorf("unexpected request %d: %s", i, r.URL)
			http.Error(w, "unexpected cursor", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if pages[i].body == "" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if _, err := fmt.Fprint(w, pages[i].body); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(func() {
		server.Close()
		if got := int(calls.Load()); got != len(pages) {
			t.Errorf("got %d requests, want %d", got, len(pages))
		}
	})
	return openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAdminAPIKey("test"))
}

func TestGroupsEmptyPages(t *testing.T) {
	pages := []groupPageResponse{
		{"", `{"data":[],"has_more":true,"next":"a/+"}`},
		{"a/+", `{"data":[{"id":"first"}],"next":"b"}`},
		{"b", `{"data":[],"next":"c"}`},
		{"c", `{"data":[{"id":"second"}],"has_more":false,"next":"c"}`},
	}
	t.Run("manual", func(t *testing.T) {
		client := groupPages(t, pages)
		page, err := client.Admin.Organization.Groups.List(context.Background(), openai.AdminOrganizationGroupListParams{})
		for i, n := range []int{0, 1, 0, 1} {
			if err != nil || page == nil || len(page.Data) != n {
				t.Fatalf("expected %d groups on page %d, error %v", n, i, err)
			}
			page, err = page.GetNextPage()
		}
		if err != nil || page != nil {
			t.Fatalf("expected end of pages, error %v", err)
		}
	})
	t.Run("auto", func(t *testing.T) {
		client := groupPages(t, pages)
		iter := client.Admin.Organization.Groups.ListAutoPaging(context.Background(), openai.AdminOrganizationGroupListParams{})
		for i, id := range []string{"first", "second"} {
			if !iter.Next() || iter.Current().ID != id || iter.Index() != i+1 {
				t.Fatalf("expected %s at index %d, error %v", id, i+1, iter.Err())
			}
		}
		if iter.Next() || iter.Err() != nil || iter.Index() != 2 {
			t.Fatalf("expected end at index 2, error %v", iter.Err())
		}
	})
}

func TestGroupsPaginationStops(t *testing.T) {
	var empty []groupPageResponse
	for i := 0; i <= 100; i++ {
		empty = append(empty, groupPageResponse{strconv.Itoa(i), fmt.Sprintf(`{"data":[],"next":"%d"}`, i+1)})
	}
	for _, tc := range []struct {
		name  string
		pages []groupPageResponse
	}{
		{"missing cursor", []groupPageResponse{{"start", `{"data":[],"has_more":true}`}}},
		{"initial cursor", []groupPageResponse{{"start", `{"data":[{"id":"one"}],"next":"start"}`}}},
		{"cycle", []groupPageResponse{{"start", `{"data":[],"next":"a"}`}, {"a", `{"data":[],"next":"b"}`}, {"b", `{"data":[],"next":"a"}`}}},
		{"request error", []groupPageResponse{{"start", `{"data":[],"next":"a"}`}, {"a", ""}}},
		{"empty limit", empty},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := groupPages(t, tc.pages)
			iter := client.Admin.Organization.Groups.ListAutoPaging(context.Background(), openai.AdminOrganizationGroupListParams{After: openai.String(tc.pages[0].after)})
			if tc.name == "initial cursor" && (!iter.Next() || iter.Current().ID != "one") {
				t.Fatalf("missing first group: %v", iter.Err())
			}
			if iter.Next() {
				t.Fatal("expected pagination to stop")
			}
			err := iter.Err()
			index := iter.Index()
			if iter.Next() || iter.Index() != index || !errors.Is(iter.Err(), err) {
				t.Fatal("calling Next after pagination stopped changed the result")
			}
			switch tc.name {
			case "missing cursor":
				if err != nil {
					t.Fatal(err)
				}
			case "request error":
				var apiErr *openai.Error
				if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
					t.Fatalf("expected forbidden error, got %v", err)
				}
			case "empty limit":
				if err == nil || err.Error() != "pagination: too many consecutive empty pages" {
					t.Fatalf("expected empty page limit, got %v", err)
				}
			default:
				if !errors.Is(err, pagination.ErrRepeatedContinuationToken) {
					t.Fatalf("expected repeated cursor error, got %v", err)
				}
			}
		})
	}
}
