package responses

import "strings"

func responseOutputText(r Response) string {
	var outputText strings.Builder
	for _, item := range r.Output {
		for _, content := range item.Content {
			if content.Type == "output_text" {
				outputText.WriteString(content.Text)
			}
		}
	}
	return outputText.String()
}

func (r Response) OutputText() string {
	return responseOutputText(r)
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
