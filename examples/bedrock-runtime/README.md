# Amazon Bedrock Runtime

Call Responses through Bedrock Runtime.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `AWS_REGION` and `BEDROCK_MODEL` to a supported inference profile, for example `us.openai.gpt-6-sol` in `us-east-1`. Configure AWS credentials with `BEDROCK_AUTH=sigv4` (default), or set `BEDROCK_AUTH=bearer` and `AWS_BEARER_TOKEN_BEDROCK`. `OPENAI_API_KEY` is not needed. Set `BEDROCK_STREAM=1` to stream.

From the repository root:

```sh
cd examples/bedrock-runtime
go run .
```

## Expected result

Generated text on stdout. Run the live test once normally and once with `BEDROCK_STREAM=1` to cover both modes.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=bedrock-runtime go test .. -run '^TestLiveExamples$/bedrock-runtime$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
