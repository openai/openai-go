package responses

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func (r Response) OutputText() string {
	// Keep the common single-part result independent of the response's raw JSON.
	if len(r.Output) == 1 && len(r.Output[0].Content) == 1 {
		part := &r.Output[0].Content[0]
		if part.Type == "output_text" {
			return strings.Clone(part.Text)
		}
		return ""
	}

	// Index the large union values in place and allocate the result only once.
	var size int
	for i := range r.Output {
		parts := r.Output[i].Content
		for j := range parts {
			if parts[j].Type == "output_text" {
				size += len(parts[j].Text)
			}
		}
	}
	var outputText strings.Builder
	outputText.Grow(size)
	for i := range r.Output {
		parts := r.Output[i].Content
		for j := range parts {
			if parts[j].Type == "output_text" {
				outputText.WriteString(parts[j].Text)
			}
		}
	}
	return outputText.String()
}

// OutputTextParts returns output_text parts in response order, including parts
// without annotations. Annotation indexes refer to each part's Text, not the
// combined string from OutputText. Nested slices are shared with the response.
func (r Response) OutputTextParts() []ResponseOutputMessageContentUnion {
	var parts []ResponseOutputMessageContentUnion
	for _, item := range r.Output {
		for _, content := range item.Content {
			if content.Type == "output_text" {
				parts = append(parts, content)
			}
		}
	}
	return parts
}

// DecodeStructuredOutput reports selection failures with these errors.
var (
	ErrIncompleteOutput = errors.New("incomplete structured output")
	ErrOutputRefused    = errors.New("model refused the request")
	ErrMissingOutput    = errors.New("response has no final JSON text")
	ErrAmbiguousOutput  = errors.New("expected one final JSON text part")
)

// DecodeStructuredOutput decodes exactly one final output_text part into dst.
// The response and its final messages must be completed. Messages with an
// omitted or null phase count as final answers. Other phases are ignored.
//
// Use errors.Is to check for ErrIncompleteOutput (including a nil response),
// ErrOutputRefused, ErrMissingOutput or ErrAmbiguousOutput. Decoding errors
// are wrapped and can be inspected with errors.As. As with json.Unmarshal,
// dst must be a non-nil pointer and JSON null is allowed. Callers are
// responsible for schema and domain validation.
func (r *Response) DecodeStructuredOutput(dst any) error {
	if r == nil {
		return ErrIncompleteOutput
	}
	if r.Status != ResponseStatusCompleted {
		return fmt.Errorf("%w: response did not complete: %s", ErrIncompleteOutput, r.Status)
	}
	var text string
	var count int
	for _, item := range r.Output {
		if item.Type != "message" {
			continue
		}
		phase := item.JSON.Phase.Raw()
		legacy := item.Phase == "" && (phase == "" || phase == "null")
		if item.Phase != ResponseOutputMessagePhaseFinalAnswer && !legacy {
			continue
		}
		if item.Status != "completed" {
			return fmt.Errorf("%w: final output message did not complete", ErrIncompleteOutput)
		}
		for _, part := range item.Content {
			switch part.Type {
			case "refusal":
				return ErrOutputRefused
			case "output_text":
				text = part.Text
				count++
			}
		}
	}
	if count == 0 {
		return ErrMissingOutput
	}
	if count > 1 {
		return ErrAmbiguousOutput
	}
	if err := json.Unmarshal([]byte(text), dst); err != nil {
		return fmt.Errorf("decode structured output: %w", err)
	}
	return nil
}
