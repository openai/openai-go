# Safe example errors

`Message` emits only an HTTP status summary or a fixed generic failure message.
`Status` allows known progress states. These helpers intentionally omit raw
provider errors, URLs, headers, and bodies. This is a library, not a command.
Run `go test .` here.
