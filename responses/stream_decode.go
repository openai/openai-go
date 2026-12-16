package responses

import "github.com/openai/openai-go/v4/internal/streamdecode"

func init() {
	// ResponseStreamEventUnion decodes into a value. Its nested slices and
	// maps own their storage independently of the destination struct.
	streamdecode.RegisterReusable[ResponseStreamEventUnion]()
}
