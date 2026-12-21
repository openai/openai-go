package openai

import (
	"encoding/json"
	"fmt"
)

// DefaultEnvironment returns the agent's saved environment. It returns nil
// when the API omits the field or sends null. To distinguish these cases,
// inspect JSON.ExtraFields["default_environment"].Raw(). If the field contains
// malformed JSON, DefaultEnvironment returns an error.
//
// For an unknown environment type, use Type and RawJSON to read the response.
func (r Agent) DefaultEnvironment() (*AgentDefaultEnvironmentUnion, error) {
	raw := r.JSON.ExtraFields["default_environment"].Raw()
	if raw == "" {
		return nil, nil
	}
	var environment *AgentDefaultEnvironmentUnion
	if err := json.Unmarshal([]byte(raw), &environment); err != nil {
		return nil, fmt.Errorf("decode agent default_environment: %w", err)
	}
	return environment, nil
}
