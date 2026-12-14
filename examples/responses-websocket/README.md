# Responses over WebSocket

Run two turns on one WebSocket, continuing the first response in French.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager. Requires WebSocket access to the Responses API. The example has a 30-second deadline.

From the repository root:

```sh
cd examples/responses-websocket
go run .
```

## Expected result

A French greeting on stdout and a completed-status message on stderr. The test checks both, so a successful handshake alone cannot pass.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=responses-websocket go test .. -run '^TestLiveExamples$/responses-websocket$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
