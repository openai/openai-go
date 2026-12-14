# Go SDK examples

Each example below is runnable with `cd examples/<name> && go run .` using
Go 1.26 or later. All commands share this module and use the SDK in the parent
checkout through the existing `replace` directive. Inputs, configuration,
expected results, and live-test commands are documented in each folder.
`internal/` contains shared error sanitization, not an example command.

## Programs

- [File transcription](audio-transcriptions/README.md): Upload a local recording with `gpt-transcribe` and print its transcript.
- [Azure OpenAI Responses](azure/README.md): Call an Azure OpenAI deployment using Azure credentials.
- [Azure OpenAI with Microsoft Entra ID](azure-identity/README.md): Authenticate to an Azure OpenAI deployment using Azure Identity.
- [Amazon Bedrock Mantle](bedrock/README.md): Call Responses through the Bedrock Mantle provider.
- [Amazon Bedrock Runtime](bedrock-runtime/README.md): Call Responses through Bedrock Runtime.
- [Beta Agents with a local tool](beta-agents/README.md): Create a session, execute a local synthetic catalog lookup, print the answer, and delete the completed session.
- [Deferred function tools](deferred-tools/README.md): Discover a deferred catalog tool, execute it locally, and submit its output for a final answer.
- [Image generation](image-generation/README.md): Generate one PNG using `gpt-image-2.6-flare`.
- [Streaming image generation](image-streaming/README.md): Receive partial images and a completed PNG using `gpt-image-2.6-flare`.
- [Mutual TLS](mutual-tls/README.md): List models using a dedicated HTTP client and a client certificate.
- [Responses](responses/README.md): Request a haiku using `gpt-6.2-sol`.
- [Streaming Responses](responses-streaming/README.md): Print text deltas from `gpt-6.2-sol` and consume the stream through its final completion event.
- [Responses over WebSocket](responses-websocket/README.md): Run two turns on one WebSocket, continuing the first response in French.
- [Retry notifications](retries/README.md) shows two retries and one summary over local HTTPS. A live Models request is optional.
- [Structured Outputs](structured-outputs/README.md): Generate a strict JSON schema from Go types and decode a `gpt-6.2-sol` response into a Go struct.
- [Vector store file batches](vectorstorefilebatch/README.md): Upload files, index a batch, verify the complete listing, then delete the store and uploaded Files API objects.

## Validation

From `examples/`:

```sh
go test ./...
go vet ./...
# Explicitly select live programs; these make billable API calls.
OPENAI_LIVE_EXAMPLES=responses,responses-streaming,structured-outputs go test . -run '^TestLiveExamples$' -count=1 -v -timeout=30m
```

`OPENAI_LIVE_EXAMPLES=all` selects every program, including image generation,
uploads, Beta Agents, and provider-specific tests. Allow up to two hours for all
programs (`-timeout=2h`). Tests are sequential and launch the actual compiled
commands, checking their stdout/stderr and generated artifacts. Ordinary
`go test ./...` never makes live requests. Unknown selections and missing
configuration fail rather than silently skipping selected coverage.

Set `OPENAI_API_KEY` for OpenAI examples. Unset `OPENAI_BASE_URL`,
`OPENAI_CUSTOM_HEADERS`, and `OPENAI_ADMIN_KEY` for standard public-API runs.
Azure uses sample defaults with command-line overrides; the live harness reads
AZURE_OPENAI_ENDPOINT, AZURE_OPENAI_API_VERSION, and AZURE_OPENAI_DEPLOYMENT
and passes them as flags. The Azure Identity example uses its own sign-in setup.
Bedrock and mTLS also need separate setup. See each program's README. Transcription
requires a non-sensitive recording at `OPENAI_EXAMPLE_AUDIO_PATH` and an expected
phrase in `OPENAI_EXAMPLE_TRANSCRIPT`. The vector-store test supplies its own
synthetic file and the program deletes uploaded files and its vector store.
Image tests validate decoded PNGs; they do not assess artistic quality. Text
checks validate structural/functional results rather than exact stochastic prose.
Beta Agents tests validate local tool execution and completed-session cleanup;
failed/interrupted sessions may need manual cleanup. No credentials or arbitrary
provider error bodies are printed by the test runner.

Dedicated Chat Completions examples have been removed to guide new integrations
toward Responses. Bedrock Runtime also uses Responses, including streaming.

## Model and lifecycle policy

Reviewed against the official documentation on December 1, 2026:

- Most text examples use [GPT-6.2 Sol](https://developers.openai.com/api/docs/models/gpt-6.2-sol).
- Images use [GPT-Image-2.6 Flare](https://developers.openai.com/api/docs/models/gpt-image-2.6-flare).
- Recordings use [gpt-transcribe](https://developers.openai.com/api/docs/guides/speech-to-text).
- Azure deployment names and Bedrock model/profile IDs are explicit configuration,
  since availability depends on provider, region, and account.
- Removed `video-generation`: Sora shut down September 24, 2026.
- Removed `fine-tuning`: its GPT-3.5 model shut down October 23, 2026;
  self-serve training is restricted and ends December 15, 2026.
- Removed `audio-text-to-speech`: the Speech API models are deprecated for
  January 6, 2027. The recommended Realtime replacement uses a different workflow.
  Removing the old playback example also removes its Linux exclusion and audio
  device dependency. It is not replaced with another deprecated Speech model.

See the [deprecation notices](https://developers.openai.com/api/docs/deprecations)
and [Bedrock guide](https://developers.openai.com/api/docs/guides/amazon-bedrock).
A documented model's availability still needs verification with your account.
