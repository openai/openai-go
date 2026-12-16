package testutil

import (
	"net/http"
	"os"
	"strconv"
	"testing"
)

func CheckTestServer(t *testing.T, url string) bool {
	// Generated mock tests use fixture credentials and may dump failed requests.
	// Keep headers from the developer's shell out of those requests and logs.
	for _, name := range []string{"OPENAI_CUSTOM_HEADERS", "OPENAI_ORG_ID", "OPENAI_PROJECT_ID", "OPENAI_BASE_URL"} {
		if _, present := os.LookupEnv(name); present {
			t.Setenv(name, "") // Registers cleanup to restore the original value.
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	response, err := http.Get(url)
	if err != nil {
		const SKIP_MOCK_TESTS = "SKIP_MOCK_TESTS"
		if str, ok := os.LookupEnv(SKIP_MOCK_TESTS); ok {
			skip, err := strconv.ParseBool(str)
			if err != nil {
				t.Fatalf("strconv.ParseBool(os.LookupEnv(%s)) failed: %s", SKIP_MOCK_TESTS, err)
			}
			if skip {
				t.Skip("The test will not run without a mock server running against your OpenAPI spec")
				return false
			}
			t.Errorf("The test will not run without a mock server running against your OpenAPI spec. You can set the environment variable %s to true to skip running any tests that require the mock server", SKIP_MOCK_TESTS)
			return false
		}
	} else if closeErr := response.Body.Close(); closeErr != nil {
		t.Errorf("close mock-server response body: %v", closeErr)
		return false
	}
	return true
}
