# Responses

Request a haiku using `gpt-6.2-sol`.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager.

From the repository root:

```sh
cd examples/responses
go run .
```

## Expected result

Generated text on stdout.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=responses go test .. -run '^TestLiveExamples$/responses$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
