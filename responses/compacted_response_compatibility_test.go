package responses_test

import (
	"testing"

	"github.com/openai/openai-go/v4/responses"
)

// Keep the field order used by positional literals in released Go v4 callers.
func TestReleasedCompactedResponseLiteral(_ *testing.T) {
	var c responses.CompactedResponse
	_ = responses.CompactedResponse{c.ID, c.CreatedAt, c.Object, c.Output, c.Usage, c.Image, c.SafetyIdentifier, c.ServiceTier, c.JSON}
}
