// Observe two retry waits and the final call summary using a local HTTPS server.
// From this directory with Go 1.26 or later, no API key or other input required:
//
//	go run .
//
// To list models on the live API instead, set OPENAI_API_KEY and run go run . -live.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

func main() {
	live := flag.Bool("live", false, "use the live Models API (requires OPENAI_API_KEY)")
	flag.Parse()

	opts := []option.RequestOption{
		option.WithOnRetry(func(_ context.Context, e option.RetryEvent) {
			fmt.Printf("call=%s status=%d next=%d/%d wait=%s source=%s\n",
				e.CallID, e.StatusCode, e.NextAttempt, e.MaxAttempts, e.PlannedDelay, e.DelaySource)
		}),
		option.WithOnCallFinished(func(_ context.Context, e option.CallFinishedEvent) {
			fmt.Printf("call=%s status=%d outcome=%s sends=%d retries=%d waited=%s elapsed=%s\n",
				e.CallID, e.StatusCode, e.Outcome, e.AttemptsSent, e.RetriesSent, e.TotalWait, e.Elapsed)
		}),
	}

	var models openai.ModelService
	if *live {
		models = openai.NewClient(opts...).Models
	} else {
		server := retryServer()
		defer server.Close()
		// Construct the service directly to keep environment credentials out of the fixture.
		models = openai.NewModelService(append(opts,
			option.WithBaseURL(server.URL), option.WithHTTPClient(server.Client()),
			option.WithAPIKey("synthetic"),
		)...)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := models.List(ctx); err != nil {
		panic(errutil.Message(err))
	}
}

func retryServer() *httptest.Server {
	var attempts atomic.Int32
	return httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := attempts.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", fmt.Sprintf("req_fixture_%d", attempt))
		switch attempt {
		case 1:
			w.Header().Set("Retry-After-Ms", "25")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.Header().Set("Retry-After", "0.05")
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			_, _ = fmt.Fprint(w, `{"object":"list","data":[]}`)
		}
	}))
}
