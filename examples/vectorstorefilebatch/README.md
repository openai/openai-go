# Vector store file batches

Upload files, index a batch, verify the complete listing, then delete the store and uploaded Files API objects.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager. Provide one or more non-sensitive supported text documents. Uploads and indexing incur API/storage charges. Cleanup runs on ordinary errors as well as success, with its own deadline. A forced kill or cleanup request failure can leave resources in your project. The store also expires after one day of inactivity. The Files API purpose `assistants` is still used for vector-store ingestion; this example does not call the retired Assistants API.

From the repository root:

```sh
cd examples/vectorstorefilebatch
go run . -- /absolute/path/to/catalog.txt
```

## Expected result

Matching indexed and listed file counts plus a cleanup confirmation. The live test creates a synthetic text file and checks all three results.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=vectorstorefilebatch go test .. -run '^TestLiveExamples$/vectorstorefilebatch$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
