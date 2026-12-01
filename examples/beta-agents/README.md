# Beta Agents with a local tool

Create a session, execute a local synthetic catalog lookup, print the answer, and delete the completed session.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager. Requires Beta Agents access and `gpt-6.2-sol`. The catalog is local synthetic data; no external inventory service is needed. A failed or interrupted session may need manual deletion in your project.

From the repository root:

```sh
cd examples/beta-agents
go run .
```

## Expected result

A tool-executed marker, an answer describing the blue notebook and seven units, and a session-deleted marker. See [tool handlers](tool-handlers.md), [tool errors](tool-errors.md), [typed output](typed-output.md), and [files](files.md) for additional recipes.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=beta-agents go test .. -run '^TestLiveExamples$/beta-agents$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
