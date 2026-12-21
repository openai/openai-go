package openai_test

import (
	"encoding/json"
	"fmt"

	"github.com/openai/openai-go/v4"
)

// Set Mode to "explicit" and leave Ttl unset to inherit the request's cache
// lifetime. An empty PromptCacheBreakpoint struct omits the breakpoint entirely.
func ExampleBetaResponseToolAudioParam_promptCacheBreakpoint() {
	audio := openai.BetaResponseToolAudioParam{
		FileID:                openai.String("file-audio"),
		PromptCacheBreakpoint: openai.BetaResponseToolAudioPromptCacheBreakpointParam{Mode: "explicit"},
	}
	body, err := json.Marshal(audio)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body))
	// Output: {"file_id":"file-audio","prompt_cache_breakpoint":{"mode":"explicit"},"type":"input_audio"}
}
