# OpenAI Go API Library

<!-- x-release-please-start-version -->

<a href="https://pkg.go.dev/github.com/openai/openai-go/v4"><img src="https://pkg.go.dev/badge/github.com/openai/openai-go.svg" alt="Go Reference"></a>

<!-- x-release-please-end -->

The OpenAI Go library provides convenient access to the [OpenAI REST API](https://platform.openai.com/docs)
from applications written in Go.

> [!WARNING]
> The latest version of this package has small and limited breaking changes.
> See the [changelog](CHANGELOG.md) for details.

## Installation

<!-- x-release-please-start-version -->

```go
import (
	"github.com/openai/openai-go/v4" // imported as openai
)
```

<!-- x-release-please-end -->

Or to pin an SDK version (see the Go compatibility note below):

<!-- x-release-please-start-version -->

```sh
go get -u 'github.com/openai/openai-go/v4@v4.16.1'
```

<!-- x-release-please-end -->

Upgrading from v3? Read the [v4 migration guide](docs/MIGRATION_4.0.0.md).

## Requirements

This version requires Go 1.26 or later. Use the latest patch release of Go
1.26 or Go 1.27; the HTTP/2 security fixes require Go 1.26.9 or Go 1.27.2
or later patches in those release lines.

If your application must remain on Go 1.25, pin SDK v3.74.0, the final
compatible release. For Go 1.22–1.24, pin SDK v3.44.0. These older SDK
releases receive no guaranteed fixes or security backports, and v3.74.0
retains the affected HTTP/2 dependency. Upgrade your Go toolchain to use
the security update.

See the [Go version support policy](GO_VERSION_POLICY.md) for the supported
release window and upgrade guidance.

## Usage

The full API of this library can be found in [api.md](api.md).

The primary API for interacting with OpenAI models is the [Responses API](https://platform.openai.com/docs/api-reference/responses). You can generate text from the model with the code below.

```go
package main

import (
	"context"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"
)

func main() {
	ctx := context.Background()
	client := openai.NewClient(
		option.WithAPIKey("My API Key"), // defaults to os.LookupEnv("OPENAI_API_KEY")
	)

	question := "Write me a haiku about computers"

	resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
		Model: openai.ChatModelGPT6_2Sol,
	})

	if err != nil {
		panic(err)
	}

	println(resp.OutputText())
}
```

<details>
<summary>Multi-turn Responses</summary>

```go
response, err := client.Responses.New(ctx, responses.ResponseNewParams{
	Model: openai.ChatModelGPT6_2Sol,
	Input: responses.ResponseNewParamsInputUnion{
		OfString: openai.String("What is the capital of France?"),
	},
})
if err != nil {
	panic(err)
}
fmt.Println("First response:", response.OutputText())

// Use PreviousResponseID to continue the conversation
response, err = client.Responses.New(ctx, responses.ResponseNewParams{
	Model:              openai.ChatModelGPT6_2Sol,
	PreviousResponseID: openai.String(response.ID),
	Input: responses.ResponseNewParamsInputUnion{
		OfString: openai.String("And what is the population of that city?"),
	},
})
if err != nil {
	panic(err)
}
fmt.Println("Second response:", response.OutputText())
```
</details>

<details>
<summary>Conversations</summary>

```go
conv, err := client.Conversations.New(ctx, conversations.ConversationNewParams{})
if err != nil {
	panic(err)
}
fmt.Println("Created conversation:", conv.ID)

response, err := client.Responses.New(ctx, responses.ResponseNewParams{
	Model: openai.ChatModelGPT6_2Sol,
	Input: responses.ResponseNewParamsInputUnion{
		OfString: openai.String("Hello! Remember that my favorite color is blue."),
	},
	Conversation: responses.ResponseNewParamsConversationUnion{
		OfConversationObject: &responses.ResponseConversationParam{
			ID: conv.ID,
		},
	},
})
if err != nil {
	panic(err)
}
fmt.Println("First response:", response.OutputText())

// Continue the conversation
response, err = client.Responses.New(ctx, responses.ResponseNewParams{
	Model: openai.ChatModelGPT6_2Sol,
	Input: responses.ResponseNewParamsInputUnion{
		OfString: openai.String("What is my favorite color?"),
	},
	Conversation: responses.ResponseNewParamsConversationUnion{
		OfConversationObject: &responses.ResponseConversationParam{
			ID: conv.ID,
		},
	},
})
if err != nil {
	panic(err)
}
fmt.Println("Second response:", response.OutputText())

items, err := client.Conversations.Items.List(ctx, conv.ID, conversations.ItemListParams{})
if err != nil {
	panic(err)
}
fmt.Println("Conversation has", len(items.Data), "items")
```

</details>

<details>
<summary>Streaming responses</summary>

```go
ctx := context.Background()

stream := client.Responses.NewStreaming(ctx, responses.ResponseNewParams{
	Model: openai.ChatModelGPT6_2Sol,
	Input: responses.ResponseNewParamsInputUnion{
		OfString: openai.String("Write a haiku about programming"),
	},
})
defer func() { _ = stream.Close() }()

for stream.Next() {
	event := stream.Current()
	print(event.Delta)
}

if stream.Err() != nil {
	panic(stream.Err())
}
```

> See the [full streaming example](./examples/responses-streaming/main.go)

</details>

<details>
<summary>Tool calling</summary>

```go
ctx := context.Background()

params := responses.ResponseNewParams{
	Model: openai.ChatModelGPT6_2Sol,
	Input: responses.ResponseNewParamsInputUnion{
		OfString: openai.String("What is the weather in New York City?"),
	},
	Tools: []responses.ToolUnionParam{{
		OfFunction: &responses.FunctionToolParam{
			Name:        "get_weather",
			Description: openai.String("Get weather at the given location"),
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"location": map[string]string{
						"type": "string",
					},
				},
				"required": []string{"location"},
			},
		},
	}},
}

response, _ := client.Responses.New(ctx, params)

// Check for function calls in the response output
for _, item := range response.Output {
	if item.Type == "function_call" {
		toolCall := item.AsFunctionCall()
		if toolCall.Name == "get_weather" {
			// Extract arguments and call your function
			var args map[string]any
			json.Unmarshal([]byte(toolCall.Arguments), &args)
			location := args["location"].(string)

			// Simulate getting weather data
			weatherData := getWeather(location)
			fmt.Printf("Weather in %s: %s\n", location, weatherData)

			// Continue conversation with function result
			response, _ = client.Responses.New(ctx, responses.ResponseNewParams{
				Model:              openai.ChatModelGPT6_2Sol,
				PreviousResponseID: openai.String(response.ID),
				Input: responses.ResponseNewParamsInputUnion{
					OfInputItemList: []responses.ResponseInputItemUnionParam{{
						OfFunctionCallOutput: &responses.ResponseInputItemFunctionCallOutputParam{
							CallID: toolCall.CallID,
							Output: responses.ResponseInputItemFunctionCallOutputOutputUnionParam{
								OfString: openai.String(weatherData),
							},
						},
					}},
				},
			})
		}
	}
}
```

</details>

<details>
<summary>Structured outputs</summary>

Check completion and refusals before decoding the final answer. Commentary is not
structured output; messages with a missing or null phase remain supported. This
example expects one final JSON text part. Go's `json.Unmarshal` decodes JSON into a
struct; it does not validate JSON Schema constraints or application business rules.

```go
import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"github.com/invopop/jsonschema"
	// ...
)

// Strict mode requires every property. With omitempty, invopop/jsonschema
// keeps the property but leaves it out of the required array.
// To keep omitempty for json.Marshal, use both tags: `json:"full_name,omitempty" jsonschema:"required"`.
type HistoricalComputer struct {
	Origin       Origin   `json:"origin" jsonschema_description:"The origin of the computer"`
	Name         string   `json:"full_name" jsonschema_description:"The name of the device model"`
	Legacy       string   `json:"legacy" jsonschema:"enum=positive,enum=neutral,enum=negative" jsonschema_description:"Its influence on the field of computing"`
	NotableFacts []string `json:"notable_facts" jsonschema_description:"A few key facts about the computer"`
}

// Use an alias so the reflector keeps the description inline with the object.
type Origin = struct {
	YearBuilt    int64  `json:"year_of_construction" jsonschema_description:"The year it was made"`
	Organization string `json:"organization" jsonschema_description:"The organization that was in charge of its development"`
}

func GenerateSchema[T any]() (map[string]any, error) {
	reflector := jsonschema.Reflector{AllowAdditionalProperties: false}
	var v T
	schema := reflector.Reflect(v)

	// Expand only the root object. Recursive fields still need its definition in $defs.
	if name, ok := strings.CutPrefix(schema.Ref, "#/$defs/"); ok {
		def := schema.Definitions[name]
		if def == nil {
			return nil, fmt.Errorf("missing schema definition for %q", name)
		}
		root := *def
		root.Definitions = schema.Definitions
		root.Version, root.ID, root.Anchor = schema.Version, schema.ID, schema.Anchor
		schema = &root
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	// Preserve schema values as raw JSON so integer constraints are not rounded
	// through float64 before the SDK serializes the request.
	var rawSchema map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawSchema); err != nil {
		return nil, err
	}
	result := make(map[string]any, len(rawSchema))
	for key, value := range rawSchema {
		result[key] = value
	}
	return result, nil
}

// This example expects one JSON text part from a completed final answer.
func historicalComputerFromResponse(response *responses.Response) (*HistoricalComputer, error) {
	if response.Status != responses.ResponseStatusCompleted {
		return nil, fmt.Errorf("response did not complete: %s", response.Status)
	}
	var text *string
	for _, item := range response.Output {
		if item.Type != "message" || (item.Phase != "" && item.Phase != responses.ResponseOutputMessagePhaseFinalAnswer) {
			continue
		}
		if item.Status != "completed" {
			return nil, errors.New("final output message did not complete")
		}
		for _, part := range item.Content {
			switch part.Type {
			case "refusal":
				return nil, errors.New("model refused the request")
			case "output_text":
				if text != nil {
					return nil, errors.New("expected one final JSON text part")
				}
				text = &part.Text
			}
		}
	}
	if text == nil {
		return nil, errors.New("response has no final JSON text")
	}
	// JSON decoding is not JSON Schema or business-rule validation.
	var computer *HistoricalComputer
	if err := json.Unmarshal([]byte(*text), &computer); err != nil {
		return nil, fmt.Errorf("decode historical computer: %w", err)
	}
	if computer == nil {
		return nil, errors.New("expected a JSON object, received null")
	}
	return computer, nil
}

func main() {
	client := openai.NewClient()
	ctx := context.Background()
	schema, err := GenerateSchema[HistoricalComputer]()
	if err != nil {
		panic(err)
	}

	response, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String("What computer ran the first neural network?"),
		},
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigUnionParam{
				OfJSONSchema: &responses.ResponseFormatTextJSONSchemaConfigParam{
					Name:        "historical_computer",
					Description: openai.String("Notable information about a computer"),
					Schema:      schema,
					Strict:      openai.Bool(true),
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}

	// Select the final answer before decoding its JSON into a Go struct.
	historicalComputer, err := historicalComputerFromResponse(response)
	if err != nil {
		panic(err)
	}

	historicalComputer.Name
	historicalComputer.Origin.YearBuilt
	historicalComputer.Origin.Organization
	for i, fact := range historicalComputer.NotableFacts {
		// ...
	}
}
```

> See the [full structured outputs example](./examples/structured-outputs/main.go)

</details>

### Responses WebSockets

Use `client.Responses.Connect(ctx, responses.ResponseConnectionOptions{}, opts...)`
to open a reusable Responses connection. Client and per-connection request options,
including `option.WithHeader`, apply to the opening handshake. See the
[WebSocket example](examples/responses-websocket/main.go).
`option.WithResponseInto` exposes the opening HTTP response. A rejected workload-identity
handshake can refresh its token within the configured retry budget; application
messages are never replayed. These connections require native HTTP transport
support and are unavailable in `js/wasm`; other SDK APIs remain usable there.

The default options do not cap message size or the receive buffer. Set
`MaxMessageBytes`, `MaxBufferedBytes` or `MaxBufferedEvents` to a positive value
to opt into a receive limit. Connections default to 16 pending sends and 64
distinct lane IDs over the connection's lifetime, including closed lanes.
Reuse an open lane for sequential responses. Exceeding an explicit receive bound
fails the connection without silently dropping events. Consume incoming events promptly or configure a buffer
limit appropriate for the application.
`CloseTimeout` defaults to five seconds and tears down an unresponsive connection
after that interval. Always call `Close` or `Abort` when finished.

#### Turns, lanes, and recovery

Responses WebSockets use `response.create` and the normal Responses events, not
Realtime sessions. Leave `stream` and `background` unset. Use `Create` followed by
`FinalResponse` for a complete terminal snapshot, including tool calls; failed and
incomplete responses retain their status. `Recv` exposes individual typed events
and their `RawJSON`. A terminal response ends a turn, not the socket.

For opt-in incremental text and tool-input snapshots, feed the events you read
to a `responses.ResponseAccumulator`. It consumes no events itself:

```go
var acc responses.ResponseAccumulator
for {
    event, err := connection.Recv(ctx) // Or lane.Recv(ctx) for a named lane.
    if err != nil { return err }
    // The original typed event and event.RawJSON() remain available here.
    if err := acc.AddEvent(event); err != nil { return err }
    if event.Type == "response.completed" || event.Type == "response.failed" || event.Type == "response.incomplete" {
        snapshot := acc.Snapshot()
        // Inspect TerminalEvent: completed, failed and incomplete all end a turn.
        // Function arguments and custom-tool input in snapshot.Output are data;
        // the application decides whether and when to act on them.
        fmt.Println(snapshot.OutputText())
        break
    }
}
acc.Reset() // Ready for another turn; does not close the connection.
```

Use a separate accumulator for each lane. Snapshots remain unchanged as more
events arrive or after `Reset`. Text is grouped by output and content index;
function arguments and custom input retain their item and call IDs. Finalized
fields replace earlier deltas. `OutputText()` is the entire current projection,
not a delta: read a snapshot at a terminal or on explicit demand. Use the original
typed events for a live UI; later done events can shorten or correct earlier text.
A supplied final output, even an empty array,
overrides prior items; if final output is absent or null, the opt-in projection
retains collected fields. An item with a different nonempty ID starts fresh
at its output index; it cannot inherit text or tool inputs from an earlier item.
This projection is not a server `Response`. A missing or invalid terminal
response, an API error, or EOF never becomes a completed result.
`FinalResponse` keeps its original behavior and returns the server snapshot.

Use `acc.DetailedSnapshot()` for a mutable copy of all observed response metadata,
item, part and annotation fields, beyond the fields selected by `Snapshot()`.
`Response` is the last observed lifecycle response metadata, without `output`
(nil until one arrives). Output entries are sorted by `OutputIndex`;
`Content` and `Annotations` use sparse int64 content and annotation indices.
Fields are `json.RawMessage`: they preserve exact numbers, omitted versus null,
and fields from unknown variants, rather than manufacturing a typed complete
`Response`. Message content and list-valued annotations are extracted to those
indexed maps; null annotations remain null in the part fields. Unknown item
fields, including non-message content, remain in `Item`.

```go
details := acc.DetailedSnapshot() // At a terminal, or when explicitly requested.
for _, item := range details.Output {
    for contentIndex, part := range item.Content {
        text := part["text"]                   // nil if never received
        logprobs := part["logprobs"]           // provisional streamed form
        annotations := item.Annotations[contentIndex]
        _, _, _ = text, logprobs, annotations // Use in application-owned UI/state.
    }
}
```

Streamed logprobs accumulate with deltas. Supplied text-done logprobs replace them
(including empty or null); whole part/item replacements discard prior fields
and citations at those positions. Annotations and non-text parts enrich a
matching known item; an annotation-only event never binds a lane, starts a
turn or replaces an unrelated item. Standalone unsupported events and parts
without a known item remain available on the original received event. Tools and
unknown/partial data are never executed or promoted into final validated models.
Every returned map and raw JSON byte slice is a separate caller-owned copy.
Reading either snapshot joins/copies full accumulated output; reading one
after every delta would repeatedly rebuild growing prefixes.

Continue with `PreviousResponseID: openai.String(previous.ID)` and **only new input**.
For example, return a function result using its original call ID, then add a new
user message. The application executes tools and retains their results:

```go
output := responses.ResponseInputItemParamOfFunctionCallOutput("tool result")
output.OfFunctionCallOutput.CallID = openai.String(callID)
input := responses.ResponseInputParam{
    output,
    responses.ResponseInputItemParamOfMessage("Explain the result.", responses.EasyInputMessageRoleUser),
}
err := connection.Create(ctx, responses.ResponsesClientEventResponseCreateParam{
    Model: openai.ChatModelGPT6_2Sol,
    PreviousResponseID: openai.String(previous.ID),
    Input: responses.ResponsesClientEventResponseCreateInputUnionParam{OfResponse: &input},
})
```

For an optional warmup, add `generate: false` to a create request using
`request.SetExtraFields(map[string]any{"generate": false})`. Receive its terminal
response and use its ID as the next `PreviousResponseID`; warmup produces no model
output. Clear that extra field with `request.SetExtraFields(nil)` if reusing the
request for a generated response. The
[runnable example](examples/responses-websocket/main.go) shows a normal two-turn
exchange on one connection.

`StreamID` controls routing and server FIFO execution; `PreviousResponseID`
controls lineage. Reusing a lane without a parent ID starts a new chain. Register
`connection.Lane("fork")` before sending its create; Go lanes receive events, so
set `StreamID` on commands sent through the connection. One physical reader routes
interleaved events to their lanes. Sequential creates on one lane execute FIFO at
the service; different lanes may run concurrently. Keep consuming the connection's
unclaimed/default stream for connection-scoped errors too.

To fork a `store=false`/ZDR response, use its parent ID on a different lane and wait
for that lane's `response.in_progress` **before advancing the source lane**:

```go
fork, err := connection.Lane("fork")
if err != nil { return err }
defer fork.Close()
if err := connection.Create(ctx, responses.ResponsesClientEventResponseCreateParam{
    Model: openai.ChatModelGPT6_2Sol, Store: openai.Bool(false),
    StreamID: openai.String("fork"), PreviousResponseID: openai.String(previous.ID),
    Input: responses.ResponsesClientEventResponseCreateInputUnionParam{OfString: openai.String("Explore another approach.")},
}); err != nil { return err }
for {
    event, err := fork.Recv(ctx)
    if err != nil { return err }
    if event.Type == "error" { return &responses.ResponseProtocolError{Event: event} }
    if event.Type == "response.in_progress" { break }
    if event.Type == "response.completed" || event.Type == "response.failed" || event.Type == "response.incomplete" {
        return fmt.Errorf("fork ended before becoming ready")
    }
}
// The source lane may now advance; continue draining both lanes.
```

The service keeps recent parents in a connection-local cache. With `store=true`,
older IDs may be hydrated from persisted state; with `store=false` or ZDR an
uncached ID fails with `previous_response_not_found`. A same-lane continuation
returning 4xx/5xx evicts its referenced parent; a failed cross-lane fork preserves
the shared parent for the source lane. The SDK does not maintain this server cache.

#### Compaction and service limits

Server compaction uses `ContextManagement` entries with `Type: "compaction"` and
`CompactThreshold: openai.Int(20000)`. Continue normally with the latest response
ID and new input. Standalone `client.Responses.Compact` instead returns a compacted
input window. Preserve **all** its output items, including unknown fields, and
start a new chain with `PreviousResponseID` omitted or null. Its compaction resource
ID is not a continuation response ID. Using `encoding/json` and `packages/param`:

```go
var input responses.ResponseInputParam
for _, item := range compacted.Output {
    input = append(input, param.Override[responses.ResponseInputItemUnionParam](json.RawMessage(item.RawJSON())))
}
err := connection.Create(ctx, responses.ResponsesClientEventResponseCreateParam{
    Model: openai.ChatModelGPT6_2Sol,
    Input: responses.ResponsesClientEventResponseCreateInputUnionParam{OfResponse: &input},
})
```

The [WebSocket mode guide](https://developers.openai.com/api/docs/guides/websocket-mode)
defines service limits separately from SDK buffering: up to 16 active responses
(additional creates queue), 32 distinct named streams per connection (the default
lane does not count), and a 60-minute connection lifetime. Stream IDs contain
1–256 letters, digits, underscores, hyphens or periods. Omit the ID for the default
lane; an empty string is invalid. Closing a local lane does not free a distinct
stream ID at the service. SDK `MaxLanes` bounds distinct lane IDs over the
connection lifetime, including closed lanes; `MaxPendingSends` bounds local
writes, not active server responses.

`Recv` returns protocol errors as events; `FinalResponse` returns a
`*responses.ResponseProtocolError` retaining the event. Inspect the nested code:
`previous_response_not_found` requires a usable persisted parent or a fresh chain
with saved full context; `invalid_stream_id` requires correcting the ID;
`websocket_stream_limit_reached` requires reusing an existing stream or explicitly
opening a new connection; `websocket_connection_limit_reached` requires a new
connection. Named request errors route to their lane; no-ID errors route to the
connection. Errors do not by themselves imply a successful turn.

`Reconnect`/`Recover` are explicit and never replay old commands or ambiguous
writes. Every lane's server cache is lost, even if the old ID was recently used.
On the replacement, register needed lanes again and resume from a persisted ID
when available, or send saved full context as a new chain without a parent ID.
Retain tool results so recovery does not execute tools twice. A `Restore` callback
may run for each explicitly configured recovery attempt; it owns any commands it
sends and their replay/idempotency decisions. Do not automatically retry a
`websocket.DeliveryError` whose `MayHaveBeenSent` is true.

### Realtime WebSockets

Use `client.Realtime.Connect` to open a Realtime session. The `realtime` package
provides the connection options and typed events.

```go
conn, err := client.Realtime.Connect(
	ctx, realtime.RealtimeConnectionOptions{},
	option.WithQuery("model", "gpt-realtime-2.1"),
)
if err != nil {
	return err
}
defer conn.Abort()
```

Use `Send` and `Recv` for typed commands and events, or `SendResponseCreate` to
combine ordinary input items with references to existing session items. See the
[Realtime and Translation guide](realtime/README.md) for event handling,
connection ownership, and finishing a Translation session.

### Live WebSockets

Use `client.Live.Connect` to open a Live connection. The `live` package provides
the connection options and typed events.

```go
conn, err := client.Live.Connect(ctx, live.LiveConnectionOptions{})
if err != nil {
	return err
}
defer conn.Abort()
```

Opening the connection does not start the session. Send `session.start` and wait
for `session.started` before sending application commands. See the
[Live guide](live/README.md) for a complete start-and-finish example, sideband
connections, and stored-session forks.

### Request fields

The openai library uses the [`omitzero`](https://tip.golang.org/doc/go1.24#encodingjsonpkgencodingjson)
semantics from the Go 1.24+ `encoding/json` release for request fields.

Required primitive fields (`int64`, `string`, etc.) feature the tag `` `api:"required"` ``. These
fields are always serialized, even their zero values.

Optional primitive types are wrapped in a `param.Opt[T]`. These fields can be set with the provided constructors, `openai.String(string)`, `openai.Int(int64)`, etc.

Any `param.Opt[T]`, map, slice, struct or string enum uses the
tag `` `json:"...,omitzero"` ``. Its zero value is considered omitted.

The `param.IsOmitted(any)` function can confirm the presence of any `omitzero` field.

```go
p := openai.ExampleParams{
	ID:   "id_xxx",             // required property
	Name: openai.String("..."), // optional property

	Point: openai.Point{
		X: 0,             // required field will serialize as 0
		Y: openai.Int(1), // optional field will serialize as 1
		// ... omitted non-required fields will not be serialized
	},

	Origin: openai.Origin{}, // the zero value of [Origin] is considered omitted
}
```

To send `null` instead of a `param.Opt[T]`, use `param.Null[T]()`.
To send `null` instead of a struct `T`, use `param.NullStruct[T]()`.

```go
p.Name = param.Null[string]()       // 'null' instead of string
p.Point = param.NullStruct[Point]() // 'null' instead of struct

param.IsNull(p.Name)  // true
param.IsNull(p.Point) // true
```

Request structs contain a `.SetExtraFields(map[string]any)` method which can send non-conforming
fields in the request body. Extra fields overwrite any struct fields with a matching
key. For security reasons, only use `SetExtraFields` with trusted data.

To send a custom value instead of a struct, use `param.Override[T](value)`.

```go
// In cases where the API specifies a given type,
// but you want to send something else, use [SetExtraFields]:
p.SetExtraFields(map[string]any{
	"x": 0.01, // send "x" as a float instead of int
})

// Send a number instead of an object
custom := param.Override[openai.FooParams](12)
```

### Request unions

Unions are represented as a struct with fields prefixed by "Of" for each of its variants,
only one field can be non-zero. The non-zero field will be serialized.

Sub-properties of the union can be accessed via methods on the union struct.
These methods return a mutable pointer to the underlying data, if present.

```go
// Only one field can be non-zero, use param.IsOmitted() to check if a field is set
type AnimalUnionParam struct {
	OfCat *Cat `json:",omitzero,inline"`
	OfDog *Dog `json:",omitzero,inline"`
}

animal := AnimalUnionParam{
	OfCat: &Cat{
		Name: "Whiskers",
		Owner: PersonParam{
			Address: AddressParam{Street: "3333 Coyote Hill Rd", Zip: 0},
		},
	},
}

// Mutating a field
if address := animal.GetOwner().GetAddress(); address != nil {
	address.ZipCode = 94304
}
```

### Response objects

SDK response types store decoded values in ordinary Go fields. For example,
`model.Created` is zero both when the API returns `0` and when it omits `created`.

Check the field's metadata in `model.JSON`. `Valid()` returns true when the
SDK decodes a non-null value, including zero. If it returns false, use
`Raw()` to distinguish a missing field (`respjson.Omitted`) from JSON
`null` (`respjson.Null`) or a value the SDK couldn't decode.

Here, `shutdown_date` is null, so no shutdown date has been announced. If the
field is missing, check the [deprecation schedule](https://developers.openai.com/api/docs/deprecations#best-practices).
The SDK stores the unrecognized property `custom_flag` in `JSON.ExtraFields`.

```go
package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/packages/respjson"
)

func main() {
	data := []byte(`{
		"id": "example", "object": "model", "created": 0, "owned_by": "example",
		"shutdown_date": null, "custom_flag": true
	}`)
	var model openai.Model
	if err := json.Unmarshal(data, &model); err != nil {
		panic(err)
	}

	fmt.Println(model.Created, model.JSON.Created.Valid()) // 0 true

	field := model.JSON.ShutdownDate
	switch {
	case field.Valid():
		fmt.Println(model.ShutdownDate.Format(time.DateOnly))
	case field.Raw() == respjson.Null:
		fmt.Println("No shutdown date announced")
	case field.Raw() == respjson.Omitted:
		fmt.Println("Check the deprecation schedule")
	default:
		fmt.Println("Invalid shutdown date")
	}

	fmt.Println(model.JSON.ExtraFields["custom_flag"].Raw()) // true
}
```

### Response Unions

In responses, unions are represented by a flattened struct containing all possible fields from each of the
object variants.
To convert it to a variant use the `.AsFooVariant()` method or the `.AsAny()` method if present.

If a response value union contains primitive values, primitive fields will be alongside
the properties but prefixed with `Of` and feature the tag `json:"...,inline"`.

```go
type AnimalUnion struct {
	// From variants [Dog], [Cat]
	Owner Person `json:"owner"`
	// From variant [Dog]
	DogBreed string `json:"dog_breed"`
	// From variant [Cat]
	CatBreed string `json:"cat_breed"`
	// ...

	JSON struct {
		Owner respjson.Field
		// ...
	} `json:"-"`
}

// If animal variant
if animal.Owner.Address.ZipCode == "" {
	panic("missing zip code")
}

// Switch on the variant
switch variant := animal.AsAny().(type) {
case Dog:
case Cat:
default:
	panic("unexpected type")
}
```

### RequestOptions

This library uses the functional options pattern. Functions defined in the
`option` package return a `RequestOption`, which is a closure that mutates a
`RequestConfig`. These options can be supplied to the client or at individual
requests. For example:

```go
client := openai.NewClient(
	// Adds a header to every request made by the client
	option.WithHeader("X-Some-Header", "custom_header_info"),
)

client.Responses.New(context.TODO(), responses.ResponseNewParams{...},
	// Override the header
	option.WithHeader("X-Some-Header", "some_other_custom_header_info"),
	// Add an undocumented field to the request body, using sjson syntax
	option.WithJSONSet("some.json.path", map[string]string{"my": "object"}),
)
```

The request option `option.WithDebugLog(nil)` may be helpful while debugging.

See the [full list of request options](https://pkg.go.dev/github.com/openai/openai-go/option).

### Pagination

Use `.ListAutoPaging()` to iterate over all files in your project. The SDK
fetches more pages as needed. `Limit` sets the page size. Both examples
assume the enclosing function returns an error.

```go
iter := client.Files.ListAutoPaging(context.TODO(), openai.FileListParams{
	Limit: openai.Int(20),
})
for iter.Next() {
	fmt.Println(iter.Current().ID)
}
if err := iter.Err(); err != nil {
	return err
}
```

To fetch one page at a time, call `.List()` and then `.GetNextPage()`.
After the last page, `.GetNextPage()` returns `nil, nil`.

```go
page, err := client.Files.List(context.TODO(), openai.FileListParams{
	Limit: openai.Int(20),
})
if err != nil {
	return err
}
for page != nil {
	for _, file := range page.Data {
		fmt.Println(file.ID)
	}
	page, err = page.GetNextPage()
	if err != nil {
		return err
	}
}
```

### Errors

When the API returns a non-success status code, we return an error with type
`*openai.Error`. This contains the `StatusCode`, `*http.Request`, and
`*http.Response` values of the request, as well as the JSON of the error body
(much like other response objects in the SDK).

When the API returns an `error` string, `Error.Message` contains the decoded
string and `Error.RawJSON()` retains the original quoted JSON. For an error
object, `Error.Message` comes from its `message` field. If the SDK cannot decode
the error details, the HTTP status and response remain available.

`Error.Error()` returns only the HTTP status code and its standard description.
Routine formatting, wrapping, and logging of `*openai.Error` omit request URLs
and provider response data. Use `StatusCode` and `errors.As` for programmatic
handling instead of parsing the error string. Other error types, such as network
errors, may still contain sensitive details.

Use valid format directives. Go bypasses custom formatting for some invalid
directives, including `%w` outside `fmt.Errorf` and `%p` on a copied `openai.Error`
value, and its resulting diagnostics can expose raw fields. Explicit JSON
serialization and reflection also retain raw diagnostic data.

To handle errors, we recommend that you use the `errors.As` pattern:

> [!WARNING]
> `Error.RawJSON`, `Error.DumpRequest`, `Error.DumpResponse`, and the error
> fields expose raw diagnostics that may include authorization headers,
> credentials in URLs, and sensitive request or response bodies. The dump `body` option does not redact
> headers. Sanitize this output before logging, sharing, or storing it.

```go
// Use an invalid token limit to trigger a 400 response.
_, err := client.Responses.New(context.TODO(), responses.ResponseNewParams{
	Model:           openai.ChatModelGPT6_2Sol,
	Input:           responses.ResponseNewParamsInputUnion{OfString: openai.String("Hello")},
	MaxOutputTokens: openai.Int(-1),
})
if err != nil {
	var apierr *openai.Error
	if errors.As(err, &apierr) {
		fmt.Printf("OpenAI API error (status: %d)\n", apierr.StatusCode)
	}
	panic("OpenAI request failed")
}
```

When other errors occur, they are returned unwrapped; for example,
if HTTP transport fails, you might receive `*url.Error` wrapping `*net.OpError`.

### Timeouts

Requests do not time out by default; use context to configure a timeout for a request lifecycle.

Note that if a request is [retried](#retries), the context timeout does not start over.
To set a per-retry timeout, use `option.WithRequestTimeout()`.

```go
// This sets the timeout for the request, including all the retries.
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()
client.Responses.New(
	ctx,
	responses.ResponseNewParams{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String("How can I list all files in a directory using Python?"),
		},
	},
	// This sets the per-retry timeout
	option.WithRequestTimeout(20*time.Second),
)
```

### File uploads

Request parameters that correspond to file uploads in multipart requests are typed as
`io.Reader`. The contents of the `io.Reader` will by default be sent as a multipart form
part with the file name of "anonymous_file" and content-type of "application/octet-stream".

The file name and content-type can be customized by implementing `Name() string` or `ContentType()
string` on the run-time type of `io.Reader`. Note that `os.File` implements `Name() string`, so a
file returned by `os.Open` will be sent with the file name on disk.

We also provide a helper `openai.File(reader io.Reader, filename string, contentType string)`
which can be used to wrap any `io.Reader` with the appropriate file name and content type.

```go
// A file from the file system
file, err := os.Open("input.jsonl")
openai.FileNewParams{
	File:    file,
	Purpose: openai.FilePurposeFineTune,
}

// A file from a string
openai.FileNewParams{
	File:    strings.NewReader("my file contents"),
	Purpose: openai.FilePurposeFineTune,
}

// With a custom filename and contentType
openai.FileNewParams{
	File:    openai.File(strings.NewReader(`{"hello": "foo"}`), "file.go", "application/json"),
	Purpose: openai.FilePurposeFineTune,
}
```

## Webhook Verification

In v4, `VerifySignature` and `Unwrap` require at least 24 bytes for legacy raw
signing keys. For OpenAI webhooks, use the OpenAI-issued `whsec_` secret.
If your sender uses a shorter raw key, generate a new random key of at least
24 bytes. Configure the new key at both the sender and receiver before upgrading
the receiver to v4. Replace short keys in test fixtures and re-sign the payloads
with the replacement test key.

Signature verification authenticates the delivery and checks timestamp freshness.
It does not provide exactly-once processing: the same signed request can pass
verification more than once within the accepted timestamp window. The handlers
below show verification only; applications must deduplicate before side effects.

After successful verification, use the authenticated `webhook-id` header as a
deduplication key, scoped to your application or endpoint. Store it durably with
a unique constraint shared by all workers. For database effects, claim the ID
and apply the effect in the same transaction. For example, this PostgreSQL
pseudocode assumes `processed_webhooks` has a unique `(endpoint, delivery_id)` key:

```sql
BEGIN;
INSERT INTO processed_webhooks (endpoint, delivery_id)
VALUES (:endpoint, :verified_webhook_id)
ON CONFLICT (endpoint, delivery_id) DO NOTHING
RETURNING delivery_id;
-- If no row was returned, acknowledge the duplicate without applying effects.
-- Otherwise, apply the application's database changes in this transaction.
COMMIT;
```

Roll back the claim when processing fails so a retry can succeed. For external
effects, write a transactional outbox entry and have its worker use a stable
idempotency key with the destination. A separate "seen" check followed by an
insert races between workers; an in-memory set does not survive restarts or
coordinate replicas. Retain deduplication records for the application's retry
and replay policy, not merely the SDK's default five-minute timestamp tolerance.
Return a successful acknowledgement for an already completed delivery.

Verifying webhook signatures is _optional but encouraged_.

For more information about webhooks, see [the API docs](https://platform.openai.com/docs/guides/webhooks).

### Parsing webhook payloads

For most use cases, you will likely want to verify the webhook and parse the payload at the same time. To achieve this, we provide the method `client.Webhooks.Unwrap()`, which parses a webhook request and verifies that it was sent by OpenAI. This method will return an error if the signature is invalid.

Note that the `body` parameter should be the raw JSON bytes sent from the server (do not parse it first). The `Unwrap()` method will parse this JSON for you into an event object after verifying the webhook was sent from OpenAI.

Webhook payloads are unauthenticated until signature verification succeeds. The
example below limits each request to 1 MiB before buffering it and configures
server read timeouts. Enforce the same or a smaller limit at your reverse proxy
as defense in depth.

```go
package main

import (
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/webhooks"
)

const maxWebhookBodySize = 1 << 20 // 1 MiB

func main() {
	client := openai.NewClient(
		option.WithWebhookSecret(os.Getenv("OPENAI_WEBHOOK_SECRET")), // env var used by default; explicit here.
	)

	r := gin.Default()

	r.POST("/webhook", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBodySize)
		defer func() { _ = c.Request.Body.Close() }()

		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			var maxBytesError *http.MaxBytesError
			if errors.As(err, &maxBytesError) {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "error reading request body"})
			return
		}

		webhookEvent, err := client.Webhooks.Unwrap(body, c.Request.Header)
		if err != nil {
			log.Printf("Invalid webhook signature: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid signature"})
			return
		}

		switch event := webhookEvent.AsAny().(type) {
		case webhooks.ResponseCompletedWebhookEvent:
			log.Printf("Response completed: %+v", event.Data)
		case webhooks.ResponseFailedWebhookEvent:
			log.Printf("Response failed: %+v", event.Data)
		default:
			log.Printf("Unhandled event type: %T", event)
		}

		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	server := &http.Server{
		Addr:              ":8000",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
```

### Verifying webhook payloads directly

In some cases, you may want to verify the webhook separately from parsing the payload. If you prefer to handle these steps separately, we provide the method `client.Webhooks.VerifySignature()` to _only verify_ the signature of a webhook request. Like `Unwrap()`, this method will return an error if the signature is invalid.

Note that the `body` parameter should be the raw JSON bytes sent from the server (do not parse it first). You will then need to parse the body after verifying the signature.

As above, bound the unauthenticated request body before reading it and configure
server read timeouts. This example also uses a 1 MiB maximum.

```go
package main

import (
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

const maxWebhookBodySize = 1 << 20 // 1 MiB

func main() {
	client := openai.NewClient(
		option.WithWebhookSecret(os.Getenv("OPENAI_WEBHOOK_SECRET")), // env var used by default; explicit here.
	)

	r := gin.Default()

	r.POST("/webhook", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBodySize)
		defer func() { _ = c.Request.Body.Close() }()

		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			var maxBytesError *http.MaxBytesError
			if errors.As(err, &maxBytesError) {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "error reading request body"})
			return
		}

		err = client.Webhooks.VerifySignature(body, c.Request.Header)
		if err != nil {
			log.Printf("Invalid webhook signature: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid signature"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	server := &http.Server{
		Addr:              ":8000",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
```

### Retries

Certain errors will be automatically retried 2 times by default, with a short exponential backoff.
We retry by default all connection errors, 408 Request Timeout, 409 Conflict, 429 Rate Limit,
and >=500 Internal errors.

On a 429 response, `x-should-retry: false` stops retries even if the server
also specifies a delay. Otherwise, the SDK checks `retry-after-ms` first,
then `Retry-After` in seconds or as an HTTP date. Without a valid delay,
it uses exponential backoff with jitter.

If the delay or backoff would reach or pass your context deadline, the SDK
returns the original `*openai.Error` without waiting. A 90-second wait
with 10 seconds left, for example, stops with `retry_delay_exceeded` and
no retry notification. Use `context.WithTimeout` to limit the whole call.
`option.WithRequestTimeout` limits each attempt. By default the SDK also
returns the error if the server asks it to wait more than two minutes.
Use `option.WithMaxRetryDelay` to allow longer waits when your deadline permits.

If an X.509 token issuer returns a 429 before the first API send, the SDK
also checks the wait against your context deadline. If the wait cannot fit
and no cached token is usable, the SDK returns a token exchange error
without an API request ID.

Before a retry, the SDK may close the 429 response to free a connection.
If the retry then misses its deadline, the error still has the original
status and request ID. The body and code may be unavailable if the response
was slow or the optional copy exceeded its allowance.

The default allowance is 4 MiB. Pass `option.WithMaxSavedErrorBytes(16 << 20)`
to a request to allow 16 MiB, or use `option.WithMaxSavedErrorBytes(0)` to
skip this read. A larger allowance doesn't extend the time for the read.
Ordinary error responses keep their full bodies regardless of this setting.
A custom HTTP client must return the cancellable request with the response
and honor its context for the SDK to save the error safely. Otherwise the SDK
may close the body unread before invoking a retry callback.

By default, the SDK does not retry requests to create an organization webhook, send a test
event, or rotate a signing secret. If you lose the response, the operation may have already
succeeded.

Use `option.WithMaxRetries` to set the retry limit on the client or on an individual request.

```go
// Configure the default for all requests:
client := openai.NewClient(
	option.WithMaxRetries(0), // default is 2
)

// Override per-request:
client.Responses.New(
	context.TODO(),
	responses.ResponseNewParams{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String("How can I get the name of the current day in JavaScript?"),
		},
	},
	option.WithMaxRetries(5),
)
```

#### Observing retries

Register `option.WithOnRetry` to observe each retry before the SDK waits.
Use `option.WithOnCallFinished` for one summary per HTTP call. You can set
either callback on a client, a service, or an individual request. Both receive
the caller's context so a shared client can log against the current trace.
The context may already be cancelled when the call finishes.

```go
client := openai.NewClient(
	option.WithOnRetry(func(ctx context.Context, e option.RetryEvent) {
		slog.InfoContext(ctx, "OpenAI retry scheduled", "call", e.CallID,
			"status", e.StatusCode, "next", e.NextAttempt, "wait", e.PlannedDelay)
	}),
	option.WithOnCallFinished(func(ctx context.Context, e option.CallFinishedEvent) {
		slog.InfoContext(ctx, "OpenAI call finished", "call", e.CallID,
			"outcome", e.Outcome, "retries", e.RetriesSent, "waited", e.TotalWait)
	}),
)
```

The SDK generates a local `CallID` and never sends it to the API. `RequestID`
comes from the current response's `x-request-id` header when available.
For metrics, copy only the fields you need. Omit both IDs. A server can
include private data in `RequestID`.

The SDK passes events by value. Copies of a retry event share its
`ServerDelay` pointer. To keep the hint, check for `nil` and copy the
value of `*e.ServerDelay`. All delays use `time.Duration`. To report
seconds, use `e.PlannedDelay.Seconds()` in the retry callback and
`e.TotalWait.Seconds()` in the completion callback.

`ServerDelay` is nil for local backoff. An explicit zero delay still produces a
notification. A server delay above the configured limit stops retries with
`retry_delay_exceeded` and produces no wait notification.

Cancellation during backoff can prevent the next send. `TotalWait` measures
time actually spent waiting, including interrupted waits. `AttemptsSent` counts
each SDK attempt once when it reaches the HTTP client. Middleware retries,
transport retries, redirects, and provider-internal token exchanges do not
consume this counter. For individual HTTP writes, use Go's `net/http/httptrace`.
A failed token exchange can trigger an authentication retry before the first
API send (`Attempt == 0`).

Each page and each new SDK call has its own summary and `CallID`. If your
application already retries calls, use `option.WithMaxRetries(0)` to disable
SDK retries. JSON calls finish after decoding.
Raw responses and streams finish at handoff, before the caller reads the body.

Callbacks run inline. Keep them fast and safe for concurrent calls. The SDK
recovers callback panics. Per-request options replace the corresponding callback
independently, so `option.WithOnRetry(nil)` leaves the completion callback active.

Try the [local retry example](examples/retries/README.md) without an API key.

### Accessing raw response data (e.g. response headers)

You can access the raw HTTP response data by using the `option.WithResponseInto()` request option. This is useful when
you need to examine response headers, status codes, or other details.

```go
// Create a variable to store the HTTP response
var httpResp *http.Response
response, err := client.Responses.New(
	context.TODO(),
	responses.ResponseNewParams{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String("Say this is a test"),
		},
	},
	option.WithResponseInto(&httpResp),
)
if err != nil {
	// handle error
}
fmt.Printf("%+v\n", response)

fmt.Printf("Status Code: %d\n", httpResp.StatusCode)
fmt.Printf("Headers: %+#v\n", httpResp.Header)
```

### Making custom/undocumented requests

This library is typed for convenient access to the documented API. If you need to access undocumented
endpoints, params, or response properties, the library can still be used.

#### Undocumented endpoints

To make requests to undocumented endpoints, you can use `client.Get`, `client.Post`, and other HTTP verbs.
`RequestOptions` on the client, such as retries, will be respected when making these requests.

```go
var (
    // params can be an io.Reader, a []byte, an encoding/json serializable object,
    // or a "…Params" struct defined in this library.
    params map[string]any

    // result can be an []byte, *http.Response, a encoding/json deserializable object,
    // or a model defined in this library.
    result *http.Response
)
err := client.Post(context.Background(), "/unspecified", params, &result)
if err != nil {
    …
}
```

#### Undocumented request params

To make requests using undocumented parameters, you may use either the `option.WithQuerySet()`
or the `option.WithJSONSet()` methods.

```go
params := FooNewParams{
    ID:   "id_xxxx",
    Data: FooNewParamsData{
        FirstName: openai.String("John"),
    },
}
client.Foo.New(context.Background(), params, option.WithJSONSet("data.last_name", "Doe"))
```

#### Undocumented response properties

Use `model.RawJSON()` to read the original JSON for a model. For properties
that the SDK doesn't define, look up the field in `model.JSON.ExtraFields`
and call `Raw()` on it. See [Response objects](#response-objects).

### Middleware

We provide `option.WithMiddleware` which applies the given
middleware to requests.

```go
func Logger(req *http.Request, next option.MiddlewareNext) (res *http.Response, err error) {
	// Before the request
	start := time.Now()
	LogReq(req)

	// Forward the request to the next handler
	res, err = next(req)

	// Handle stuff after the request
	LogRes(res, err, time.Since(start))

    return res, err
}

client := openai.NewClient(
	option.WithMiddleware(Logger),
)
```

When multiple middlewares are provided as variadic arguments, the middlewares
are applied left to right. If `option.WithMiddleware` is given
multiple times, for example first in the client then the method, the
middleware in the client will run first and the middleware given in the method
will run next.

You may also replace the default `http.Client` with
`option.WithHTTPClient(client)`. Only one http client is
accepted (this overwrites any previous client) and receives requests after any
middleware has been applied.

When `client` is a native `*http.Client`, the SDK keeps its credential-origin
checks in the redirect path, including when the client uses a custom
`http.RoundTripper`. A bespoke implementation of `option.HTTPClient` owns any
redirects it performs inside `Do` and must keep credentialed requests on the
configured origin. Prefer a native `*http.Client` with a custom transport when
possible.

### Local HTTP development

Authenticated requests sent by the SDK client require HTTPS, including endpoints selected by
`OPENAI_BASE_URL` or `option.WithBaseURL`. A remote HTTP endpoint returns an error
before the SDK attaches an API or admin key or obtains a workload token. Use
HTTPS for remote servers. To make an unauthenticated request with a client that
has a static key, pass `option.WithHeaderDel("Authorization")` on that request.

For local development, explicitly allow plaintext connections to `localhost` or
a literal loopback IP address:

```go
client := openai.NewClient(
    option.WithBaseURL("http://127.0.0.1:8080/v1"),
    option.WithUnsafeAllowHTTP(),
    option.WithAPIKey("local-test-key"),
)
```

The exception never permits remote HTTP. These local requests use a dedicated
direct transport, bypassing proxies, custom transports, dialers, and HTTP doers.
A request that starts on the direct transport keeps it for same-origin redirects,
even if a redirect drops the credential.
Use HTTPS when a test needs a custom transport. HTTPS requests and workload token
exchanges retain their configured HTTP clients. Azure and Bedrock credentials
follow their provider-specific transport policies. A Bedrock client using
`SkipAuth` with `option.WithWorkloadIdentity` acquires an OpenAI token and
follows the OpenAI HTTPS and direct-loopback rules.

Use `option.WithWorkloadIdentity` to have the SDK check the destination before
acquiring a token. If you call `auth.WorkloadIdentityMiddleware` directly, your
`next` callback receives an authenticated request and controls its destination,
proxy and transport. Pass the SDK's `next` to use the SDK's dispatch checks.
The helper acquires the token before calling `next`. Reusing a
request context does not enable local HTTP on another SDK request.

### Mutual TLS with a custom HTTP client

For API-key authenticated HTTP requests that require mutual TLS, configure a
native Go `*http.Client` and pass it through `option.WithHTTPClient`. The
certificate file must contain the client leaf followed by every required
intermediate. Presenting intermediates requires certificate-chain support to be
enabled for your organization; otherwise, the client certificate must be
signed directly by an active uploaded certificate. See the
[OpenAI mTLS setup requirements](https://help.openai.com/en/articles/10876024):

```go
certificate, err := tls.LoadX509KeyPair(
	"/secrets/openai/client-chain.pem",
	"/secrets/openai/client.key",
)
if err != nil {
	return err
}

defaultTransport, ok := http.DefaultTransport.(*http.Transport)
if !ok {
	return errors.New("http.DefaultTransport is not an *http.Transport")
}
transport := defaultTransport.Clone()
transport.Proxy = nil
transport.DialTLS = nil
transport.DialTLSContext = nil
transport.ResponseHeaderTimeout = 10 * time.Minute
transport.TLSClientConfig = &tls.Config{
	Certificates: []tls.Certificate{certificate},
	GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
		return &certificate, nil
	},
}

httpClient := &http.Client{
	Transport: transport,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

client := openai.NewClient(
	option.WithBaseURL("https://mtls.api.openai.com/v1"),
	option.WithHTTPClient(httpClient),
)

if _, err := client.Models.List(context.Background()); err != nil {
	return err
}
```

The SDK does not select an mTLS endpoint automatically when a custom HTTP
client is used. The explicit `option.WithBaseURL` above overrides
`OPENAI_BASE_URL`; replace it with `https://mtls-eu.api.openai.com/v1` for the
EU endpoint, or remove it to use `OPENAI_BASE_URL`. Keep server trust separate
by configuring `RootCAs` on the fresh `tls.Config` when custom roots are
required.

`tls.LoadX509KeyPair` fails for unreadable files and for malformed or mismatched
leaf/key material. It loads later `CERTIFICATE` blocks into the presented chain
without validating those intermediates. Certificate validity, intermediate
parsing, chain trust, and OpenAI product policy remain TLS-handshake/server
checks. Rebuild the transport and OpenAI client after rotating a certificate
because existing TLS connections cannot renegotiate client authentication.
When overriding the HTTP client, the application also owns redirect, proxy, and
timeout policy. This dedicated client bypasses proxies, retains the SDK's
10-minute response-header timeout, replaces inherited client-certificate
callbacks, TLS dial hooks, and TLS session state with a fresh TLS config, and
disables redirects so the client certificate is only offered to the configured
API endpoint. Its callback always returns the configured certificate because
Go's automatic selection can otherwise suppress it when a server's
acceptable-CA hint does not match the local chain. If a proxy is required, use
a transport that keeps the proxy TLS configuration separate from the origin
client certificate.

The complete tested recipe is in
[`examples/mutual-tls`](./examples/mutual-tls/main.go).

## Workload Identity Authentication

For cloud workloads (Kubernetes, Azure, Google Cloud Platform), you can use workload identity authentication instead of API keys. This provides short-lived tokens that are automatically refreshed.

### Kubernetes

```go
import (
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/auth"
	"github.com/openai/openai-go/v4/option"
)

client := openai.NewClient(
	option.WithWorkloadIdentity(auth.WorkloadIdentity{
		IdentityProviderID: "idp-123",
		ServiceAccountID:   "sa-456",
		Provider:           auth.K8sServiceAccountTokenProvider(""),
	}),
)
```

### Azure Managed Identity

```go
client := openai.NewClient(
	option.WithWorkloadIdentity(auth.WorkloadIdentity{
		IdentityProviderID: "idp-123",
		ServiceAccountID:   "sa-456",
		Provider:           auth.AzureManagedIdentityTokenProvider(nil),
	}),
)
```

### Google Cloud Compute Engine

```go
client := openai.NewClient(
	option.WithWorkloadIdentity(auth.WorkloadIdentity{
		IdentityProviderID: "idp-123",
		ServiceAccountID:   "sa-456",
		Provider:           auth.GCPIDTokenProvider(nil),
	}),
)
```

The built-in Azure and GCP providers use their documented link-local IPv4 metadata
endpoints with dedicated standard-library HTTP clients. They bypass API-client
proxies, custom HTTP transports, and DNS resolution, and reject redirects.
Metadata retrieval has a five-second total timeout, including reading the response,
and honors earlier context deadlines. `option.WithHTTPClient` still controls token
exchange and API requests. Tests or applications requiring a different metadata
route can implement a custom subject token provider; they own that route's security.

### Custom Subject Token Provider

You can implement your own subject token provider:

```go
import (
	"context"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/auth"
	"github.com/openai/openai-go/v4/option"
)

type customTokenProvider struct{}

func (p *customTokenProvider) TokenType() auth.SubjectTokenType {
	return auth.SubjectTokenTypeJWT
}

func (p *customTokenProvider) GetToken(ctx context.Context, httpClient auth.HTTPDoer) (string, error) {
	return "your-token", nil
}

client := openai.NewClient(
	option.WithWorkloadIdentity(auth.WorkloadIdentity{
		IdentityProviderID: "idp-123",
		ServiceAccountID:   "sa-456",
		Provider:           &customTokenProvider{},
	}),
)
```

### Customizing Refresh Buffer

By default, tokens are refreshed 20 minutes (1200 seconds) before expiry. You can customize this:

```go
client := openai.NewClient(
	option.WithWorkloadIdentity(auth.WorkloadIdentity{
		IdentityProviderID:   "idp-123",
		ServiceAccountID:     "sa-456",
		Provider:             auth.K8sServiceAccountTokenProvider(""),
		RefreshBufferSeconds: 600,
	}),
)
```

### X.509 Workload Identity

An enrolled workload certificate can also be exchanged directly for a
short-lived OpenAI bearer token. Load and own the certificate and private key in
your application, configure one static certificate on a native transport, and
attest that transport before creating the client:

```go
import (
	"context"
	"crypto/tls"
	"net/http"
	"time"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/auth"
	"github.com/openai/openai-go/v4/option"
)

certificate, err := tls.LoadX509KeyPair("workload.crt", "workload.key")
if err != nil {
	return err
}

transport, err := auth.NewX509Transport(&http.Transport{
	TLSClientConfig: &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{certificate},
	},
})
if err != nil {
	return err
}
defer transport.Close()

client := openai.NewClient(option.WithX509WorkloadIdentity(auth.X509WorkloadIdentity{
	IdentityProviderID: "idp-123",
	ServiceAccountID:   "sa-456",
	RefreshBuffer:      5 * time.Minute, // Optional; five minutes is the default.
	Transport:          transport,
}))

requestContext, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
defer cancel()

if _, err := client.Models.List(requestContext); err != nil {
	return err
}
```

The application retains ownership of its certificate, private key, trust roots,
and original transport. The attested capability creates its own isolated
connection pool, so call `Close` when it is no longer needed. `Close` rejects
new calls but does not cancel or wait for requests already in progress; an
in-progress request may finish after `Close` returns. Rotating the certificate
requires a newly attested transport and client.

Transport attestation validates the native transport and TLS policy and
snapshots the certificate bytes. It is not proof that the certificate is
currently valid or enrolled, or that an arbitrary manually assembled private
key matches it; the TLS handshake and issuer enforce those properties. The
capability retains the `crypto.Signer` supplied at construction, so a
hardware-backed or custom signer must remain usable and safe for concurrent
TLS handshakes. Keep the original transport and its TLS configuration unchanged
while the capability is in use; their attested policy is revalidated before
requests.

The capability always presents its one attested certificate, including when a
server advertises unrelated acceptable certificate-authority hints. It does not
accept caller-provided certificate-selection callbacks. When the transport
template does not specify its own values, the isolated connection pool applies
a 30-second TCP dial timeout, a 10-second TLS handshake timeout, and the SDK's
10-minute response-header timeout. Each `GetToken` call without a caller
deadline, including time spent waiting for a concurrent exchange and all issuer
retries, uses a 30-second default. An explicit caller deadline is authoritative,
even when later. Use `option.WithRequestTimeout` to bound each request attempt,
including token acquisition and response handling, or a caller context deadline
to bound the entire call across retries. The default exchange timeout does not
add a deadline to API response bodies, so long-running streams remain supported.

Token exchange is pinned to `https://mtls.auth.openai.com/oauth/token`; API
requests use `https://mtls.api.openai.com/v1/`. Existing `OPENAI_BASE_URL` and
explicit endpoint settings must match that global API endpoint; an explicit
default `:443` port is equivalent. Azure, Amazon Bedrock, regional endpoints,
HTTPS proxies, dynamic certificate selection, HTTP trace hooks, arbitrary protocol
upgrades, and separate custom HTTP clients are not supported. Responses WebSocket
connections use the same attested transport and bearer-token exchange, including
custom request headers and the configured opening retry budget. Close each
WebSocket connection to release its stream; capability `Close` retains its
ordinary behavior of allowing already active requests to finish.
X.509-authenticated WebSocket connections are limited to Responses. Live,
fork, and sideband WebSocket connections do not support X.509 authentication.
A legacy `http.Transport.Dial` remains supported for compatibility when
`DialContext` is unset, but its in-progress
dial call cannot itself be interrupted by context cancellation. The capability
admits at most 32 concurrent dial calls; additional live requests wait for
admission, while canceled or completed requests release their waiters. This
prevents a non-cooperative custom dialer from growing without bound. The native
transport still applies `MaxConnsPerHost` independently to each host.
Organization and project metadata remain available on API requests but are not
sent to the token issuer.

Successful bearer tokens are cached per identity and transport generation.
Concurrent refreshes share the requesting caller's context, and the effective
refresh buffer is reduced automatically for short-lived tokens. Transient issuer
failures receive at most three bounded, cancellable attempts; permanent OAuth
failures are not retried. Issuer retries, ordinary API retries, and unauthorized
recovery share the client's single request retry budget. A rejected API token is
refreshed and replayed at most once, and only when the request body can be
recreated; body-bearing requests with caller middleware are not replayed because
that middleware may have transformed their bytes. During a temporary proactive
refresh failure, an unexpired cached token remains usable for a bounded cooldown.
Bearer generations rejected by the API remain tombstoned until their original
expiry, including late rejections that arrive after a replacement is cached.
An identity retains at most 1,024 simultaneously unexpired bearer generations
and fails closed before publishing a bearer whose expiry cannot be tracked.
The resulting access
token is an ordinary bearer token; it is not cryptographically bound to a
client certificate. Rotating or revoking a certificate does not by itself
invalidate bearer tokens already minted from that certificate; server-side
identity mapping, token revocation, and audit policy are outside the SDK. Treat
both the private key and minted bearers as credentials.

Issuer-provided OAuth error descriptions are intentionally redacted because
they may contain sensitive details. Use `OAuthError.StatusCode` and
`OAuthError.ErrorCode` for programmatic handling. `OAuthError.ErrorDescription`
is retained for compatibility but is normally empty.

## Amazon Bedrock

Use the `bedrock` package to call OpenAI models through Amazon Bedrock's
OpenAI-compatible API. The standard AWS SDK credential chain is used by
default, so existing environment credentials, `~/.aws/credentials`,
`~/.aws/config`, SSO or assume-role profiles, and workload credentials work
without custom signing code.

```go
package main

import (
	"context"
	"log"

	"github.com/openai/openai-go/v4/bedrock"
)

func main() {
	client, err := bedrock.NewClient(context.Background(), bedrock.Config{
		AWSRegion: "us-west-2",
	})
	if err != nil {
		log.Fatal(err)
	}

	_ = client
}
```

The region is resolved from `AWSRegion`, `AWS_REGION`, `AWS_DEFAULT_REGION`,
or the standard AWS config chain. The base URL is resolved from `BaseURL`,
`AWS_BEDROCK_BASE_URL`, or
`https://bedrock-mantle.{region}.api.aws/openai/v1`.
The default works for OpenAI models such as GPT-5.5. For models that use
`/v1`, such as Kimi K2.5, [override the Mantle base URL](bedrock/README.md#mantle-base-url).

To select a named profile:

```go
client, err := bedrock.NewClient(context.Background(), bedrock.Config{
	AWSProfile: "production",
})
```

You can also provide temporary static credentials or an AWS SDK v2
`aws.CredentialsProvider` through `bedrock.Config`. Prefer roles, profiles, and
other temporary credential sources over long-lived static credentials.

Bedrock bearer credentials remain supported through `APIKey`,
`BedrockTokenProvider`, or `AWS_BEARER_TOKEN_BEDROCK`:

```go
client, err := bedrock.NewClient(context.Background(), bedrock.Config{
	AWSRegion: "us-west-2",
	APIKey:    "bedrock-bearer-token",
})
```

Explicit bearer and AWS credential modes are mutually exclusive. AWS SigV4
authentication signs the fully serialized request again on every retry using
the `bedrock-mantle` service name. Request bodies must be replayable; response
streaming is supported. Authenticated Bedrock requests do not automatically
follow redirects.
Ambient `OPENAI_*` credentials, routing, and headers are not inherited by a
Bedrock client.

See [`examples/bedrock`](examples/bedrock) for a complete Responses API example.

## Azure OpenAI in Azure AI Foundry Models

To use this library with [Azure OpenAI in Azure AI Foundry Models](https://learn.microsoft.com/azure/ai-services/openai/overview),
use the option.RequestOption functions in the `azure` package.

For Microsoft Entra ID, add Azure Identity to your application's module. Use the
version your application supports. The following command keeps the previous minimum.

```sh
go get github.com/Azure/azure-sdk-for-go/sdk/azidentity@v1.15.0
```

To run the [Azure Identity example](examples/azure-identity/main.go), sign in with
an identity that can access your Azure OpenAI deployment (for example, with
`az login`). Set `AZURE_OPENAI_ENDPOINT` and `AZURE_OPENAI_DEPLOYMENT`, then run
`go run ./azure-identity` from the `examples` directory.

```go
package main

import (
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/azure"
)

func main() {
	const azureOpenAIEndpoint = "https://<azure-openai-resource>.openai.azure.com"

	// The latest API versions, including previews, can be found here:
	// https://learn.microsoft.com/en-us/azure/ai-services/openai/reference#rest-api-versioning
	const azureOpenAIAPIVersion = "2024-06-01"

	tokenCredential, err := azidentity.NewDefaultAzureCredential(nil)

	if err != nil {
		panic("could not create the Azure credential")
	}

	_ = openai.NewClient(
		azure.WithEndpoint(azureOpenAIEndpoint, azureOpenAIAPIVersion),

		// Choose between authenticating using a TokenCredential or an API Key
		azure.WithTokenCredential(tokenCredential),
		// or azure.WithAPIKey(azureOpenAIAPIKey),
	)
}
```

## Semantic versioning

This package generally follows [SemVer](https://semver.org/spec/v2.0.0.html) conventions, though certain backwards-incompatible changes may be released as minor versions:

1. Changes to library internals which are technically public but not intended or documented for external use. _(Please open a GitHub issue to let us know if you are relying on such internals.)_
2. Changes that we do not expect to impact the vast majority of users in practice.

We take backwards-compatibility seriously and work hard to ensure you can rely on a smooth upgrade experience.

We are keen for your feedback; please open an [issue](https://www.github.com/openai/openai-go/issues) with questions, bugs, or suggestions.

## Reconnecting a WebSocket session

`packages/websocket.OpenSession` can reopen a failed connection. Pass it a
function that opens a connection with a fresh authenticated request on each
attempt. Reconnecting is off by default. When enabled, keep calling `Recv` so the
SDK can detect connection failures. An event that ends a response or session does
not itself trigger a reconnect.

The SDK keeps the same session object and allows five reconnect attempts in total
by default. Retry delays grow to eight seconds by default. `Close` or `Abort`
cancels pending retries. Reopening does not restore server state. For a Realtime
model session, restore any session settings and conversation state your application needs.
Pause other application sends while restoring state; the callback does not block them.

By default, sends while reconnecting fail without writing. Set `MaxPendingBytes`
to hold unsent commands up to that size in bytes. After restoring session state,
call `FlushPending` to send them, or `TakePending` to remove them without sending.
`FlushPending` returns `ErrPendingLimit` while the connection is recovering or
another send, serialization, or flush is in progress. Retry the flush when it is ready.
A waiting `Send` still respects its context. It returns nil only after a local
write succeeds. This does not confirm that the server received the command.
The SDK does not resend commands it already tried to send.

Generated API methods must support this feature before you can enable it with
`option.WithWebSocketReconnect(true)`. For methods that support it,
`option.WithWebSocketRecovery` sets limits and an optional `OnReconnected`
callback. Other methods ignore these options. Existing `websocket.Options` fields
and defaults stay the same.

## Contributing

Please share bug reports and feature requests through [GitHub issues](https://github.com/openai/openai-go/issues).
Pull requests are limited to repository collaborators; we do not accept pull requests from non-collaborators.
See [CONTRIBUTING.md](./CONTRIBUTING.md) for the contribution policy and development guide.
For security vulnerabilities, follow [SECURITY.md](SECURITY.md).
