package openai_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	openai "github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/pagination"
)

func TestHealthAlertRuleEmptyContinuation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("enabled") != "true" {
			t.Errorf("lost filter: %s", r.URL)
		}
		var body string
		switch r.URL.Query().Get("page") {
		case "":
			body = `{"data":[],"has_more":true,"next":"cursor/+"}`
		case "cursor/+":
			body = `{"data":[{"id":"first"}],"has_more":true,"next":"empty"}`
		case "empty":
			body = `{"data":[],"has_more":true,"next":"last"}`
		case "last":
			body = `{"data":[{"id":"second"}],"has_more":false}`
		default:
			t.Errorf("unexpected cursor: %s", r.URL)
			http.Error(w, "bad cursor", 400)
			return
		}
		if _, err := fmt.Fprint(w, body); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAdminAPIKey("test"))
	iter := client.Admin.Organization.Health.AlertRules.ListAutoPaging(context.Background(), openai.AdminOrganizationHealthAlertRuleListParams{Enabled: openai.Bool(true)})
	for _, id := range []string{"first", "second"} {
		if !iter.Next() || iter.Current().ID != id {
			t.Fatalf("expected %s, got %s: %v", id, iter.Current().ID, iter.Err())
		}
	}
	if iter.Next() || iter.Err() != nil {
		t.Fatalf("expected terminal page: %v", iter.Err())
	}
}

func TestHealthAlertRuleRepeatedEmptyContinuation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprint(w, `{"data":[],"has_more":true,"next":"cursor"}`); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAdminAPIKey("test"))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	iter := client.Admin.Organization.Health.AlertRules.ListAutoPaging(ctx, openai.AdminOrganizationHealthAlertRuleListParams{})
	if iter.Next() || !errors.Is(iter.Err(), pagination.ErrRepeatedContinuationToken) {
		t.Fatalf("expected repeated cursor error, got %v", iter.Err())
	}
}

func TestHealthAlertRuleRepeatedPopulatedContinuation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		data := "[]"
		if r.URL.Query().Get("page") == "cursor" {
			data = `[{"id":"first"}]`
		}
		if _, err := fmt.Fprintf(w, `{"data":%s,"has_more":true,"next":"cursor"}`, data); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAdminAPIKey("test"))
	iter := client.Admin.Organization.Health.AlertRules.ListAutoPaging(context.Background(), openai.AdminOrganizationHealthAlertRuleListParams{})
	if !iter.Next() || iter.Current().ID != "first" {
		t.Fatalf("expected first item: %v", iter.Err())
	}
	if iter.Next() || !errors.Is(iter.Err(), pagination.ErrRepeatedContinuationToken) {
		t.Fatalf("expected repeated cursor error: %v", iter.Err())
	}
}

func TestHealthAlertRuleConsecutiveEmptyPages(t *testing.T) {
	for _, gap := range []int{100, 101} {
		t.Run(fmt.Sprintf("%d empty pages", gap), func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := int(requests.Add(1))
				w.Header().Set("Content-Type", "application/json")
				data := "[]"
				if n%(gap+1) == 0 {
					data = `[{"id":"rule"}]`
				}
				if _, err := fmt.Fprintf(w, `{"data":%s,"has_more":%t,"next":"cursor-%d"}`, data, n < 2*(gap+1), n); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAdminAPIKey("test"))
			iter := client.Admin.Organization.Health.AlertRules.ListAutoPaging(context.Background(), openai.AdminOrganizationHealthAlertRuleListParams{})
			if gap == 101 {
				if iter.Next() || iter.Err() == nil || requests.Load() != 101 {
					t.Fatalf("expected an error before following continuation 101, got %d requests, err %v", requests.Load(), iter.Err())
				}
				if iter.Next() || requests.Load() != 101 {
					t.Fatal("iterator advanced after failure")
				}
				return
			}
			for i := 0; i < 2; i++ {
				if !iter.Next() || iter.Current().ID != "rule" {
					t.Fatalf("missing item %d: %v", i, iter.Err())
				}
			}
			if iter.Next() || iter.Err() != nil {
				t.Fatalf("expected end of traversal: %v", iter.Err())
			}
		})
	}
}

func TestHealthAlertRuleLongTraversal(t *testing.T) {
	const pages = 512
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := 0
		if cursor := r.URL.Query().Get("page"); cursor != "" {
			if _, err := fmt.Sscanf(cursor, "cursor-%d", &n); err != nil {
				t.Error(err)
				http.Error(w, "bad cursor", 400)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprintf(w, `{"data":[{"id":"rule-%d"}],"has_more":%t,"next":"cursor-%d"}`, n, n+1 < pages, n+1); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	client := openai.NewClient(option.WithBaseURL(server.URL), option.WithUnsafeAllowHTTP(), option.WithAdminAPIKey("test"))
	iter := client.Admin.Organization.Health.AlertRules.ListAutoPaging(context.Background(), openai.AdminOrganizationHealthAlertRuleListParams{})
	for i := 0; i < pages; i++ {
		if !iter.Next() || iter.Current().ID != fmt.Sprintf("rule-%d", i) {
			t.Fatalf("missing rule %d: %v", i, iter.Err())
		}
	}
	if iter.Next() || iter.Err() != nil {
		t.Fatalf("expected terminal page: %v", iter.Err())
	}
}
