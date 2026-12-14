package examples_test

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Every runnable directory must have an entry here and a README. Live tests
// execute the built program, rather than making a separate SDK request.
var exampleNames = []string{
	"audio-transcriptions", "azure", "azure-identity", "bedrock", "bedrock-runtime", "beta-agents",
	"deferred-tools", "image-generation", "image-streaming", "mutual-tls",
	"responses", "responses-streaming", "responses-websocket", "retries", "structured-outputs",
	"vectorstorefilebatch",
}

func TestExampleInventory(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	registered := map[string]bool{}
	for _, name := range exampleNames {
		registered[name] = true
	}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "internal" {
			continue
		}
		name := entry.Name()
		if !registered[name] {
			t.Errorf("%s has no live test registration", name)
		}
		delete(registered, name)
		for _, file := range []string{"main.go", "README.md"} {
			if _, err := os.Stat(filepath.Join(name, file)); err != nil {
				t.Errorf("%s needs %s", name, file)
			}
		}
	}
	for name := range registered {
		t.Errorf("registered example %s does not exist", name)
	}
}

func buildExample(t *testing.T, name string) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "example")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "go", "build", "-o", binary, ".")
	command.Dir = name
	if err := command.Run(); err != nil {
		t.Fatalf("build %s failed: %v", name, err)
	}
	return binary
}

func runExample(t *testing.T, binary, dir string, env []string, args ...string) (string, string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, binary, args...)
	command.Dir = dir
	command.Env = env
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	// Never include captured provider output or environment values in test logs.
	return stdout.String(), stderr.String(), err
}

func requireOutput(t *testing.T, output string, patterns ...string) {
	t.Helper()
	for _, pattern := range patterns {
		if !regexp.MustCompile(pattern).MatchString(output) {
			t.Errorf("program output did not match %q (output withheld)", pattern)
		}
	}
}

func checkPNG(t *testing.T, dir, name string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("missing generated image %s", name)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
		t.Fatalf("%s is not a valid nonempty PNG", name)
	}
}

func TestLiveExamples(t *testing.T) {
	selection := os.Getenv("OPENAI_LIVE_EXAMPLES")
	if selection == "" {
		t.Skip("set OPENAI_LIVE_EXAMPLES to comma-separated example names or all; incurs API charges")
	}
	selected := map[string]bool{}
	for _, name := range strings.Split(selection, ",") {
		selected[strings.TrimSpace(name)] = true
	}
	known := map[string]bool{"all": true}
	for _, name := range exampleNames {
		known[name] = true
	}
	for name := range selected {
		if !known[name] {
			t.Fatalf("unknown live example %q", name)
		}
	}
	for _, name := range exampleNames {
		t.Run(name, func(t *testing.T) {
			if !selected["all"] && !selected[name] {
				t.Skip("not selected")
			}
			required := []string{"OPENAI_API_KEY"}
			switch name {
			case "azure":
				required = []string{"AZURE_OPENAI_API_KEY", "AZURE_OPENAI_ENDPOINT", "AZURE_OPENAI_API_VERSION", "AZURE_OPENAI_DEPLOYMENT"}
			case "azure-identity":
				required = []string{"AZURE_OPENAI_ENDPOINT", "AZURE_OPENAI_DEPLOYMENT"}
			case "bedrock", "bedrock-runtime":
				required = []string{"AWS_REGION", "BEDROCK_MODEL"}
			case "mutual-tls":
				required = append(required, "OPENAI_MTLS_CERT", "OPENAI_MTLS_KEY")
			case "audio-transcriptions":
				required = append(required, "OPENAI_EXAMPLE_AUDIO_PATH", "OPENAI_EXAMPLE_TRANSCRIPT")
			}
			for _, key := range required {
				if os.Getenv(key) == "" {
					t.Fatalf("selected live test requires %s", key)
				}
			}
			dir := t.TempDir()
			var args []string
			if name == "retries" {
				args = []string{"-live"}
			}
			if name == "azure" {
				args = []string{"-endpoint", os.Getenv("AZURE_OPENAI_ENDPOINT"), "-api-version", os.Getenv("AZURE_OPENAI_API_VERSION"), "-deployment", os.Getenv("AZURE_OPENAI_DEPLOYMENT")}
			}

			if name == "audio-transcriptions" {
				path, err := filepath.Abs(os.Getenv("OPENAI_EXAMPLE_AUDIO_PATH"))
				if err != nil {
					t.Fatal("invalid audio fixture path")
				}
				args = []string{path}
			}
			if name == "vectorstorefilebatch" {
				path := filepath.Join(dir, "catalog.txt")
				if err := os.WriteFile(path, []byte("Item A123 is a blue notebook. There are seven in stock."), 0600); err != nil {
					t.Fatal(err)
				}
				args = []string{"--", path}
			}
			output, stderr, err := runExample(t, buildExample(t, name), dir, os.Environ(), args...)
			if err != nil {
				// Report only the sanitized status emitted by errutil, never raw output.
				status := regexp.MustCompile(`HTTP [0-9]{3}`).FindString(stderr)
				t.Fatalf("program failed (%v; %s); output withheld", err, status)
			}
			switch name {
			case "image-generation":
				checkPNG(t, dir, "image.png")
			case "image-streaming":
				checkPNG(t, dir, "final_image.png")
				partials, err := filepath.Glob(filepath.Join(dir, "partial_*.png"))
				if err != nil {
					t.Fatal(err)
				}
				for _, path := range partials {
					checkPNG(t, dir, filepath.Base(path))
				}
				requireOutput(t, output, "Final image completed")
			case "retries":
				requireOutput(t, output, "status=200 outcome=success sends=")
			case "structured-outputs":
				requireOutput(t, output, `Name: \S`, `Year: [12][0-9]{3}`, `Org: \S`, `Legacy: (positive|neutral|negative)`, `1\. \S`)
			case "beta-agents", "deferred-tools":
				if name == "beta-agents" {
					requireOutput(t, output, "Session deleted")
				}
				requireOutput(t, output, `Tool executed: lookup`, `(?i)blue notebook`, `(?i)(7|seven)`)
			case "vectorstorefilebatch":
				requireOutput(t, output, `Indexed 1 files`, `Listed 1 indexed files`, `Deleted vector store and uploaded files`)
			case "mutual-tls":
				requireOutput(t, stderr, `mutual TLS request succeeded`)
			case "responses-websocket":
				requireOutput(t, output, `(?i)bonjour`)
				requireOutput(t, stderr, `status completed`)
			case "audio-transcriptions":
				if !strings.Contains(strings.ToLower(output), strings.ToLower(os.Getenv("OPENAI_EXAMPLE_TRANSCRIPT"))) {
					t.Error("transcript does not contain expected fixture text (withheld)")
				}
			default:
				// Remove the echoed prompt so printing only the prompt cannot pass.
				if strings.HasPrefix(output, "> ") {
					_, output, _ = strings.Cut(output, "\n")
				}
				if len(strings.TrimSpace(output)) < 10 {
					t.Error("missing generated text")
				}
			}
		})
	}
}
