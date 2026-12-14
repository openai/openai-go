# Image generation

Generate one PNG using `gpt-image-2.6-flare`.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager. Requires image model access; organization verification may be required. Running overwrites `image.png` in the current directory.

From the repository root:

```sh
cd examples/image-generation
go run .
```

## Expected result

A nonempty `image.png`. The live test decodes the complete PNG and checks its dimensions.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=image-generation go test .. -run '^TestLiveExamples$/image-generation$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
