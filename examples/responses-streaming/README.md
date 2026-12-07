# Streaming Responses

Print text deltas from `gpt-6.2-sol` and consume the stream through its final completion event.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager.

From the repository root:

```sh
cd examples/responses-streaming
go run .
```

## Expected result

Generated text on stdout. Failed, incomplete, or prematurely ended streams fail the program.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=responses-streaming go test .. -run '^TestLiveExamples$/responses-streaming$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
