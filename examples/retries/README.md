# Retry notifications

Run the example from this directory with Go 1.26 or later. The default uses a
local HTTPS server and requires no credentials or external API access.

```sh
go run .
```

The Models service receives a 429, a 503 and a 200. Two notifications precede
the waits. The final line summarizes the same call. IDs and measured times vary.

```text
call=abc status=429 next=2/3 wait=25ms source=retry-after-ms
call=abc status=503 next=3/3 wait=50ms source=retry-after
call=abc status=200 outcome=success sends=3 retries=2 waited=76ms elapsed=80ms
```

Run the end-to-end test of the compiled example from this directory.

```sh
go test .. -run '^TestRetryNotifications$' -count=1
```

For an optional live request, set `OPENAI_API_KEY` and run `go run . -live`.
A healthy API normally returns just one summary with `sends=1 retries=0`.
The live test uses the same credentials and makes a real Models request.

```sh
OPENAI_LIVE_EXAMPLES=retries go test .. -run '^TestLiveExamples$' -count=1
```
