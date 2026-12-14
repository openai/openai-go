# Structured Outputs

Generate a strict JSON schema from Go types and decode a `gpt-6.2-sol` response into a Go struct.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager.

From the repository root:

```sh
cd examples/structured-outputs
go run .
```

## Expected result

Name, construction year, organization, legacy enum, and numbered facts. Offline tests verify schema serialization and integer precision; live tests check populated program output.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=structured-outputs go test .. -run '^TestLiveExamples$/structured-outputs$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
