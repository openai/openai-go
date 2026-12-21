module example.com/openai-go-consumer

go 1.26.0

require github.com/openai/openai-go/v4 v4.0.0

require (
	github.com/coder/websocket v1.8.15 // indirect
	github.com/tidwall/gjson v1.21.2 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.3.1 // indirect
	github.com/tidwall/sjson v1.2.12 // indirect
)

replace github.com/openai/openai-go/v4 => ../../..
