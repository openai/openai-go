# Mutual TLS

List models using a dedicated HTTP client and a client certificate.

## Run

Requires Go 1.26 or later and this repository checkout (shared `examples/go.mod`).

Set `OPENAI_API_KEY` in your environment using your usual secret manager. Set `OPENAI_MTLS_CERT` and `OPENAI_MTLS_KEY` to absolute paths to your certificate chain and private key. Your organization must have mTLS configured. The chain contains the leaf first, then intermediates. The endpoint is fixed to `https://mtls.api.openai.com/v1`; server verification remains enabled, proxies are disabled, and redirects are refused.

From the repository root:

```sh
cd examples/mutual-tls
go run .
```

## Expected result

A success message with the model count on stderr. Existing offline tests exercise a real local TLS handshake with synthetic certificates; live validation requires your enrolled certificate.

## Test

Run `go test .` for offline checks. For a live test (incurs API charges):

```sh
OPENAI_LIVE_EXAMPLES=mutual-tls go test .. -run '^TestLiveExamples$/mutual-tls$' -count=1 -v -timeout=10m
```

See the [examples guide](../README.md#validation) for live-test configuration and cleanup.
