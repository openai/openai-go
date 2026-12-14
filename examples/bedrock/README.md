# Amazon Bedrock Mantle

Call Responses through the Bedrock Mantle provider.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `AWS_REGION` and `BEDROCK_MODEL`, and configure AWS credentials or `AWS_BEARER_TOKEN_BEDROCK`. For example, `openai.gpt-6-sol` is documented in `us-east-1`; verify your account has access. `OPENAI_API_KEY` is not needed.

From the repository root:

```sh
cd examples/bedrock
go run .
```

## Expected result

A generated haiku on stdout. Live validation requires a configured AWS account.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=bedrock go test .. -run '^TestLiveExamples$/bedrock$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
