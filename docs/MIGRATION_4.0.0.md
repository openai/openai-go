# Go SDK v4 migration guide

## Upgrade from v3

Use Go 1.26 or later. Install v4:

```sh
go get github.com/openai/openai-go/v4@v4.0.0
```

Change imports for the root SDK and its packages:

```diff
- "github.com/openai/openai-go/v3"
- "github.com/openai/openai-go/v3/responses"
+ "github.com/openai/openai-go/v4"
+ "github.com/openai/openai-go/v4/responses"
```

Then update dependencies and run your tests:

```sh
go mod tidy
go test ./...
```

**Vertex:** The separately versioned `github.com/openai/openai-go/v3/vertex`
module still returns a v3 client. Keep its request types and options on `/v3`
too. An application using both Vertex and v4 may need both SDK modules. See the
[Vertex example](../v3/vertex/README.md).

## Authenticated HTTP

Authenticated OpenAI requests now require HTTPS. Replace remote `http://` base
URLs with `https://`; remote plaintext requests fail before credentials are
attached. This includes URLs configured through `OPENAI_BASE_URL`.

For local development or tests using direct loopback HTTP, opt in explicitly:

```go
client := openai.NewClient(
    option.WithBaseURL("http://127.0.0.1:8080/v1"),
    option.WithUnsafeAllowHTTP(),
    option.WithAPIKey("local-test-key"),
)
```

This option permits only `localhost` or a literal loopback IP. It bypasses
proxies, custom transports, dialers, and HTTP doers. Use HTTPS for tests that
need a custom transport. See [local HTTP development](../README.md#local-http-development).

## Webhook signing keys

`VerifySignature` and `Unwrap` reject legacy raw signing keys shorter than 24
bytes. For OpenAI webhooks, keep using the OpenAI-issued `whsec_` secret.
If you control a sender using a short raw key, generate a random key of at least
24 bytes and configure it at both the sender and receiver before upgrading.
Update short test keys and re-sign their fixtures. See
[webhook verification](../README.md#webhook-verification).

## Request serialization

Some requests compile unchanged but send different JSON:

- Optional booleans distinguish omission from `false`. In v3, setting
  `MaxConcurrentSubagents` without `Enabled` also sent `"enabled": false`. V4
  omits `Enabled` when unset. Set `Enabled: openai.Bool(false)` to preserve
  the old request.
- Required objects are serialized even when their Go value is empty. For
  example, `openai.BetaChatKitSessionNewParams{User: "test"}` sends
  `"workflow": {"id": ""}`. Set
  `Workflow: openai.ChatSessionWorkflowParam{ID: workflowID}` before sending.
- Optional objects remain omitted when unset. Use `param.NullStruct[T]()` when
  a nullable object must be sent as JSON `null`.

## Embeddings

`Embedding.Embedding` holds a vector or the encoded string returned by the API.
Select the variant that matches the requested encoding.

```go
vector := result.Data[0].Embedding.OfFloatArray
encoded := result.Data[0].Embedding.OfString
```

Request `encoding_format: "float"` to receive a vector. When requesting base64,
decode the string in your application if you need float values.

## Named graders

`MultiGraderParam.Graders` and `MultiGrader.Graders` are maps keyed by grader
name. Use those names in `CalculateOutput` and when reading results.

**Before**

```go
params.Graders = openai.MultiGraderGradersUnionParam{OfStringCheckGrader: &exact}
check := result.Graders.AsStringCheckGrader()
```

**After**

```go
params.Graders = map[string]openai.MultiGraderGraderUnionParam{
    "exact": {OfStringCheckGrader: &exact},
}
params.CalculateOutput = "exact"
check := result.Graders["exact"].AsStringCheck()
```

## Azure Identity

The SDK no longer requires `azidentity`. Applications using Microsoft Entra ID
must declare the version they need. The last v3 release required `v1.15.0`;
to keep that minimum (retain a newer version if already selected):

```sh
go get github.com/Azure/azure-sdk-for-go/sdk/azidentity@v1.15.0
go mod tidy
```

Continue passing credentials to `azure.WithTokenCredential(cred)`. For custom
scopes, pass `azure.WithTokenCredentialScopes(scopes)` into that option:

```go
azure.WithTokenCredential(cred, azure.WithTokenCredentialScopes(scopes))
```

Azure API-key users do not need Azure Identity.

## Typed headers and per-call options

Go v4 applies service defaults first, typed header parameters second, and per-call options last. A call that supplies a typed `IdempotencyKey` of `"from-params"` and `option.WithHeader("Idempotency-Key", "from-option")` sends `"from-option"`. In v3 it sends `"from-params"`.

Choose one source for each idempotency key. To keep the typed key, remove the conflicting per-call option. Reuse the same key for retries of one operation and use a distinct key for each new operation.

Check shared options for `WithHeaderDel` and `WithHeaderAdd` as well. Deleting a typed header removes it from the request. Adding values to a repeated header such as `OpenAI-Beta` places them after the typed values, in the order you supplied them.

## Workload identity token reuse

Clients with different HTTP identities no longer share one workload token
cache, even if they reuse `option.WithWorkloadIdentity`. A request-level
`option.WithHTTPClient` override selects that client's cache. A rejected token
invalidates only its own cache.

Reuse a stable HTTP client and transport to reuse tokens. Non-comparable custom
HTTP doers acquire a token for each logical request, while retries of that
request retain authentication state. Cache eviction can also cause additional
exchanges. To rotate credentials or certificates, create a new authenticator,
HTTP doer, or transport instead of mutating one in use.

## Compaction output

GA and beta compaction results can contain retained input messages. If you
declare the type of the output slice, change the GA type from
`[]responses.ResponseOutputItemUnion` to `[]responses.ResponseItemUnion`
and the beta type from `[]openai.BetaResponseOutputItemUnion` to
`[]openai.BetaResponseItemUnion`.

For a message, `AsAny()` selects the input-message type for the `user`,
`system`, and `developer` roles and the output-message type for
`assistant`. For GA, handle both variants when iterating over the output.

```go
for _, item := range compacted.Output {
    switch msg := item.AsAny().(type) {
    case responses.ResponseInputMessageItem:
        fmt.Println(msg.Role, msg.Content)
    case responses.ResponseOutputMessage:
        fmt.Println(msg.Role, msg.Content)
    }
}
```

## Live Responses delegation tool choices

Live Responses delegation function and MCP tool choices have shorter Go names. The
request and response variants now have separate types. All names below are in the
`live` package.

| Previous type | Request type | Response type |
| --- | --- | --- |
| `ResponsesDelegationConfigToolChoiceLiveFunctionToolChoiceParam` | `ResponsesDelegationConfigToolChoiceFunctionParam` | `ResponsesDelegationConfigToolChoiceFunction` |
| `ResponsesDelegationConfigToolChoiceLiveMcpToolChoiceParam` | `ResponsesDelegationConfigToolChoiceMcpParam` | `ResponsesDelegationConfigToolChoiceMcp` |
| `ResponsesDelegationUpdateConfigToolChoiceLiveFunctionToolChoiceParam` | `ResponsesDelegationUpdateConfigToolChoiceFunctionParam` | — |
| `ResponsesDelegationUpdateConfigToolChoiceLiveMcpToolChoiceParam` | `ResponsesDelegationUpdateConfigToolChoiceMcpParam` | — |

The create/response rows below apply to `ResponsesDelegationConfigToolChoiceUnionParam`
and `ResponsesDelegationConfigToolChoiceUnion`, including the response union's `JSON`
metadata. The update rows apply to `ResponsesDelegationUpdateConfigToolChoiceUnionParam`.

| Union | Previous field | New field |
| --- | --- | --- |
| Create/response | `OfResponsesDelegationConfigToolChoiceLiveFunctionToolChoiceParam` | `OfResponsesDelegationConfigToolChoiceFunction` |
| Create/response | `OfResponsesDelegationConfigToolChoiceLiveMcpToolChoiceParam` | `OfResponsesDelegationConfigToolChoiceMcp` |
| Update | `OfResponsesDelegationUpdateConfigToolChoiceLiveFunctionToolChoiceParam` | `OfResponsesDelegationUpdateConfigToolChoiceFunction` |
| Update | `OfResponsesDelegationUpdateConfigToolChoiceLiveMcpToolChoiceParam` | `OfResponsesDelegationUpdateConfigToolChoiceMcp` |

On `ResponsesDelegationConfigToolChoiceUnion`, replace
`AsResponsesDelegationConfigToolChoiceLiveFunctionToolChoiceParam()` with
`AsResponsesDelegationConfigToolChoiceFunction()` and
`AsResponsesDelegationConfigToolChoiceLiveMcpToolChoiceParam()` with
`AsResponsesDelegationConfigToolChoiceMcp()`. These accessors return the response
types in the first table.

MCP tool-choice `Name` request fields now use `param.Opt[string]`. This applies to
the two MCP request types above and to
`ResponsesDelegationConfigToolChoiceLiveAllowedToolsChoiceParamToolMcpParam` and
`ResponsesDelegationUpdateConfigToolChoiceLiveAllowedToolsChoiceParamToolMcpParam`.
Use `openai.String("lookup")` for a string, `param.Null[string]()` for JSON `null`, or
leave `Name` unset to omit it. `ServerLabel` remains required. A request union's
`GetName()` returns `nil` for both an omitted and a null name.

**Before**

```go
choice := live.ResponsesDelegationConfigToolChoiceUnionParam{
	OfResponsesDelegationConfigToolChoiceLiveMcpToolChoiceParam: &live.ResponsesDelegationConfigToolChoiceLiveMcpToolChoiceParam{
		ServerLabel: "docs",
		Name:        "lookup",
	},
}
```

**After**

```go
choice := live.ResponsesDelegationConfigToolChoiceUnionParam{
	OfResponsesDelegationConfigToolChoiceMcp: &live.ResponsesDelegationConfigToolChoiceMcpParam{
		ServerLabel: "docs",
		Name:        openai.String("lookup"),
	},
}
```

Both requests select the `lookup` tool on the `docs` MCP server.

For responses, `Name` is a string. Check `JSON.Name.Valid()` for a value and
`JSON.Name.Raw()` against `respjson.Omitted` or `respjson.Null` to distinguish an
omitted field from JSON `null`. Use `RawJSON()` to retain the original wire form.

## Live Decisions items and questions

Replace `live.DecisionItemCreateEventItemParam` with
`live.DecisionItemCreateEventItemUnionParam`.
Set one item variant for each `decision.item.create` event. Message variants
select the role. Function calls, custom-tool calls and their outputs have their
own variants. Use `OfString` or `OfParts` for question instructions.

```go
event := live.DecisionItemCreateEventParam{
    Item: live.DecisionItemCreateEventItemUnionParam{
        OfUserMessage: &live.DecisionUserMessageParam{
            Content: live.DecisionUserMessageContentUnionParam{
                OfString: openai.String("Check the order status"),
            },
        },
    },
}
```

Reuse `live.DecisionQuestionInstructionsUnionParam` for Choice, Predicate, and
Score. For returned instructions, call `AsString()` or `AsParts()` on the shared
`live.DecisionQuestionInstructionsUnion`. Use
`live.DecisionQuestionInstructionPartInputJSON` for a JSON part that previously
used `shared.DecisionInputJSON`. Its `Data` union distinguishes JSON objects
from arrays of objects, including `{}` and `[]`. Check
`Data.JSON.OfLiveDecisionJSONObject.Valid()` or
`Data.JSON.OfArrayOfDecisionJSONObject.Valid()` before selecting the variant.
Use a fresh `live.DecisionQuestionInstructionPartInputJSON` for each payload
when decoding JSON manually.

Numbers decoded from Live JSON request data use `json.Number` so forwarding a
decoded item preserves their precision.

For a manually authored item type without a typed variant, use
`param.Override[live.DecisionItemCreateEventItemUnionParam](raw)` with the full
JSON payload, including any role the API expects. Decoding an unknown item
automatically keeps its raw JSON for forwarding.

## Assistants and Threads

The Assistants API shut down on August 26, 2026. Go v4 removes
`client.Beta.Assistants`, `client.Beta.Threads`, Messages, Runs, Run Steps,
and their dedicated types and helpers. Code that references them no longer
compiles. ChatKit threads, Files, and Vector Stores remain available.

**Before** — start a thread and a run with a saved assistant in v3.

```go
run, err := client.Beta.Threads.NewAndRun(ctx, openai.BetaThreadNewAndRunParams{
    AssistantID: assistantID,
    Thread: openai.BetaThreadNewAndRunParamsThread{
        Messages: []openai.BetaThreadNewAndRunParamsThreadMessage{{
            Role: "user",
            Content: openai.BetaThreadNewAndRunParamsThreadMessageContentUnion{
                OfString: openai.String("Summarize my notes."),
            },
        }},
    },
})
```

**After** — create a conversation and send the first turn with Responses.

```go
conversation, err := client.Conversations.New(ctx, conversations.ConversationNewParams{})
if err != nil {
    return err
}
response, err := client.Responses.New(ctx, responses.ResponseNewParams{
    Model:        model,
    Instructions: openai.String(instructions),
    Conversation: responses.ResponseNewParamsConversationUnion{
        OfString: openai.String(conversation.ID),
    },
    Input: responses.ResponseNewParamsInputUnion{
        OfString: openai.String("Summarize my notes."),
    },
})
```

Import the SDK's `conversations` and `responses` packages. Supply the model,
instructions, and any tools you previously configured on the assistant.
Reuse `conversation.ID` for later turns. After checking `err`, read
`response.OutputText()` for text or inspect `response.Output` for tool calls.
For streaming, use `client.Responses.NewStreaming`. See the
[Assistants migration guide](https://developers.openai.com/api/docs/assistants/migration)
for tool handling and conversation history.

## Videos

The Sora API shut down on September 24, 2026. Remove the video-generation feature
from your application or choose another service. There is no direct replacement
in the OpenAI API. Installing an older SDK cannot restore access.

Remove calls to `client.Videos`, including `NewAndPoll`, `PollStatus` and
`ListAutoPaging`. Remove references to `openai.NewVideoService`, the video
request and response types, `openai.ImageInputReferenceParam`, and Sora model
constants. Remove batch submissions that use `openai.BatchNewParamsEndpointV1Videos`.

## Retired Chat Completions models

Go v4 removes three constants from `shared` and their aliases in `openai`,
`conversations`, `live`, `realtime`, `responses`, and `webhooks`.

| Removed constant | Replacement to evaluate |
| --- | --- |
| `ChatModelGPT4VisionPreview` | `openai.ChatModelGPT6Luna` for requests with image input |
| `ChatModelGPT3_5Turbo0613` | `openai.ChatModelGPT5_6Terra` |
| `ChatModelGPT3_5Turbo16k0613` | `openai.ChatModelGPT5_6Terra` |

The original retirement notices recommended GPT-4o and GPT-3.5 Turbo.
Subsequent notices list the replacements above. Test your application's
messages with the model you select. You can also set
`ChatCompletionNewParams.Model` from a string variable.
[API model deprecations](https://developers.openai.com/api/docs/deprecations)
