package openai_test

import (
	"encoding/json"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/packages/param"
)

func TestBetaAgentSessionOverrideEnvironment(t *testing.T) {
	for _, tc := range []struct {
		name        string
		environment openai.EnvironmentParamUnion
		want        string
	}{
		{
			name: "omit environment",
			want: `{"agent_id":"agent_fixture","input":"Hello","agent":{"multi_agent":{"enabled":false}}}`,
		},
		{
			name:        "explicit none",
			environment: openai.EnvironmentParamUnion{OfParamNone: &openai.EnvironmentParamNone{}},
			want:        `{"agent_id":"agent_fixture","input":"Hello","agent":{"multi_agent":{"enabled":false}},"environment":{"type":"none"}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := imageErrorClient(t, "POST", "/v1/agents/sessions", `{}`, expectAgentJSON(t, tc.want))
			_, err := client.Beta.Agents.Sessions.New(t.Context(), openai.BetaAgentSessionNewParams{
				AgentID:     openai.String("agent_fixture"),
				Environment: tc.environment,
				Input:       openai.BetaAgentSessionNewParamsInputUnion{OfString: openai.String("Hello")},
				Agent: openai.BetaAgentSessionNewParamsAgent{
					MultiAgent: openai.MultiAgentConfigParam{Enabled: openai.Bool(false)},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBetaAgentSessionReplayRetrievedAgent(t *testing.T) {
	retrieved := retrievedAgentJSON(`{"effort":null,"summary":null}`, `{"type":"none"}`)
	client := imageErrorClient(t, "GET", "/v1/agents/agent_fixture", retrieved, nil)
	agent, err := client.Beta.Agents.Get(t.Context(), "agent_fixture")
	if err != nil {
		t.Fatal(err)
	}
	environment, err := agent.DefaultEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	if environment == nil || environment.Type != "none" {
		t.Fatal("an explicit none must be distinct from no saved environment")
	}

	send := func(t *testing.T, req openai.BetaAgentSessionNewParams, want string) {
		t.Helper()
		req.Input = openai.BetaAgentSessionNewParamsInputUnion{OfString: openai.String("Hello")}
		post := imageErrorClient(t, "POST", "/v1/agents/sessions", `{}`, expectAgentJSON(t, want))
		if _, err := post.Beta.Agents.Sessions.New(t.Context(), req); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("override by ID", func(t *testing.T) {
		req := openai.BetaAgentSessionNewParams{
			AgentID:     openai.String(agent.ID),
			Environment: openai.EnvironmentParamUnion{OfParamNone: &openai.EnvironmentParamNone{}},
		}
		if err := json.Unmarshal([]byte(agent.RawJSON()), &req.Agent); err != nil {
			t.Fatal(err)
		}
		var saved openai.MultiAgentConfigParam = req.Agent.MultiAgent
		if saved.Enabled != openai.Bool(false) || !param.IsNull(saved.MaxConcurrentSubagents) {
			t.Fatal("retrieved agent lost the disabled flag or explicit null limit")
		}
		req.Agent.MultiAgent = openai.MultiAgentConfigParam{
			Enabled:                openai.Bool(true),
			MaxConcurrentSubagents: openai.Int(2),
		}
		send(t, req, `{
            "agent_id":"agent_fixture", "environment":{"type":"none"}, "input":"Hello",
            "agent":{
                "model":"gpt-5", "instructions":null, "tools":[], "service_tier":"auto",
                "text":{"format":{"type":"text"},"verbosity":"medium"},
                "multi_agent":{"enabled":true,"max_concurrent_subagents":2}
            }
        }`)
	})

	t.Run("replay snapshot", func(t *testing.T) {
		var req openai.BetaAgentSessionNewParams
		param.SetJSON([]byte(agent.RawJSON()), &req.Agent)
		send(t, req, `{"input":"Hello","agent":`+retrieved+`}`)
	})
}
