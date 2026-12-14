# File transcription

Upload a local recording with `gpt-transcribe` and print its transcript.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager. Provide a non-sensitive recording in a supported format (for example WAV or MP3). The program closes the file after the request.

From the repository root:

```sh
cd examples/audio-transcriptions
go run . /absolute/path/to/speech.wav
```

## Expected result

A nonempty transcript on stdout. For live validation, set `OPENAI_EXAMPLE_AUDIO_PATH` to an absolute audio path and `OPENAI_EXAMPLE_TRANSCRIPT` to an expected phrase. The test checks the actual transcript.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=audio-transcriptions go test .. -run '^TestLiveExamples$/audio-transcriptions$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
