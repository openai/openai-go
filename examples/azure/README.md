# Azure OpenAI Responses

Call an Azure OpenAI deployment using Azure credentials.

## Run

Requires Go 1.26 or later and this repository checkout. This folder is an
independent command in the shared `examples/go.mod` module; the module uses the
SDK source from the parent checkout. Sample endpoint, API version, and deployment defaults are visible in `main.go`;
change those defaults or override them with flags.

Set `AZURE_OPENAI_API_KEY` for a deployment supporting Responses. Configure the
non-secret endpoint, API version, and deployment using the flags below. The version and deployment are Azure configuration values, not public OpenAI model IDs. `OPENAI_API_KEY` is not needed.

From the repository root:

```sh
cd examples/azure
go run . -endpoint https://YOUR-RESOURCE.openai.azure.com -api-version YOUR-API-VERSION -deployment YOUR-DEPLOYMENT
```

## Expected result

A generated haiku on stdout. The live test reads `AZURE_OPENAI_ENDPOINT`, `AZURE_OPENAI_API_VERSION`, and
`AZURE_OPENAI_DEPLOYMENT` and passes them as flags. These environment variables
configure the test harness; the example itself reads only the API key from the
environment.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=azure go test .. -run '^TestLiveExamples$/azure$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
