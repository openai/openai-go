# Streaming image generation

Receive partial images and a completed PNG using `gpt-image-2.6-flare`.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager. Requires image model access. Running overwrites `final_image.png` and any returned `partial_*.png` files in the current directory. Up to three partial images are requested; the service may return fewer.

From the repository root:

```sh
cd examples/image-streaming
go run .
```

## Expected result

A valid `final_image.png` and optional partial PNGs. Live validation decodes all returned PNGs and checks the completion marker.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=image-streaming go test .. -run '^TestLiveExamples$/image-streaming$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
