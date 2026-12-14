# Azure OpenAI with Microsoft Entra ID

Call Azure OpenAI Responses using `DefaultAzureCredential` from Azure Identity.

## Run

Use Go 1.26 or later. Sign in with an identity that can access your Azure OpenAI
deployment, for example with `az login`. Set `AZURE_OPENAI_ENDPOINT` and
`AZURE_OPENAI_DEPLOYMENT` for a deployment that supports Responses with API version
`2025-03-01-preview`.

From the repository root:

```sh
cd examples/azure-identity
go run .
```

## Expected result

The program prints a generated haiku to stdout.

## Test

With the same Azure setup, run the live test from this directory. This makes a
billable request.

```sh
OPENAI_LIVE_EXAMPLES=azure-identity go test .. -run '^TestLiveExamples$/azure-identity$' -count=1 -v -timeout=10m
```
