package openai_test

import (
	"io"
	"net/http"
	"slices"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/packages/param"
	"github.com/openai/openai-go/v4/packages/respjson"
)

func expectAgentJSON(t *testing.T, wantBody string) func(*http.Request) {
	t.Helper()
	return func(r *http.Request) {
		t.Helper()
		body, readErr := io.ReadAll(r.Body)
		if err := r.Body.Close(); err != nil {
			t.Error(err)
		}
		if readErr != nil {
			t.Fatal(readErr)
		}
		requireJSONEqual(t, body, []byte(wantBody))
	}
}

func retrievedAgentJSON(reasoning, environment string) string {
	return `{
		"id":"agent_fixture", "object":"agent", "created_at":10, "updated_at":20,
		"model":"gpt-5", "name":null, "instructions":null, "tools":[], "metadata":{},
		"reasoning":` + reasoning + `, "text":{"format":{"type":"text"},"verbosity":"medium"},
		"service_tier":"auto", "default_environment":` + environment + `,
		"multi_agent":{"enabled":false,"max_concurrent_subagents":null}
	}`
}

func TestBetaAgentDefaultEnvironmentUpdate(t *testing.T) {
	const hosted = `{
		"type":"openai_hosted", "container_size":"large",
		"packages":{"python":[], "system":[], "npm":[]},
		"network":null, "desktop":null, "setup_commands":null
	}`
	const future = `{"type":"future","zone":"region-fixture"}`
	for _, tc := range []struct {
		name, wantBody, wantField, wantType string
		update                              openai.BetaAgentUpdateParams
	}{
		{
			name: "omit the default", wantBody: `{}`,
			wantField: hosted, wantType: "openai_hosted",
		},
		{
			name: "clear",
			update: openai.BetaAgentUpdateParams{
				DefaultEnvironment: param.NullStruct[openai.BetaAgentUpdateParamsDefaultEnvironmentUnion](),
			},
			wantBody:  `{"default_environment":null}`,
			wantField: "null",
		},
		{name: "older response", wantBody: `{}`},
		{
			name: "future environment", wantBody: `{}`,
			wantField: future, wantType: "future",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply := `{}`
			if tc.wantField != "" {
				reply = `{"default_environment":` + tc.wantField + `}`
			}
			client := imageErrorClient(t, "POST", "/v1/agents/agent_fixture", reply, expectAgentJSON(t, tc.wantBody))
			agent, err := client.Beta.Agents.Update(t.Context(), "agent_fixture", tc.update)
			if err != nil {
				t.Fatal(err)
			}
			if raw := agent.JSON.ExtraFields["default_environment"].Raw(); raw != tc.wantField {
				t.Errorf("default_environment = %q, want %q", raw, tc.wantField)
			}
			environment, err := agent.DefaultEnvironment()
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantType == "" {
				if environment != nil {
					t.Errorf("environment type = %q, want no environment", environment.Type)
				}
				return
			}
			if environment == nil {
				t.Fatalf("missing %q environment", tc.wantType)
			}
			if environment.Type != tc.wantType {
				t.Errorf("environment type = %q, want %q", environment.Type, tc.wantType)
			}
			if tc.wantType == "openai_hosted" && environment.AsOpenAIHosted().ContainerSize != "large" {
				t.Error("hosted container size was lost")
			}
			requireJSONEqual(t, []byte(environment.RawJSON()), []byte(tc.wantField))
		})
	}
}

func TestAgentDefaultEnvironmentInvalidJSON(t *testing.T) {
	var agent openai.Agent
	agent.JSON.ExtraFields = map[string]respjson.Field{"default_environment": respjson.NewField("{")}
	if _, err := agent.DefaultEnvironment(); err == nil {
		t.Error("expected a decode error for a malformed environment")
	}
}

func TestBetaAgentHostedDefaultEnvironment(t *testing.T) {
	read := func(t *testing.T, settings string) openai.AgentDefaultEnvironmentOpenAIHosted {
		t.Helper()
		saved := `{"type":"openai_hosted","packages":{"python":[],"system":[],"npm":[]},` + settings + `}`
		reply := retrievedAgentJSON(`{"effort":"medium","summary":"auto"}`, saved)
		client := imageErrorClient(t, "GET", "/v1/agents/agent_fixture", reply, nil)
		agent, err := client.Beta.Agents.Get(t.Context(), "agent_fixture")
		if err != nil {
			t.Fatal(err)
		}
		env, err := agent.DefaultEnvironment()
		if err != nil {
			t.Fatal(err)
		}
		if env == nil || env.Type != "openai_hosted" {
			t.Fatalf("expected a hosted environment, got %v", env)
		}
		return env.AsOpenAIHosted()
	}
	checkNull := func(t *testing.T, name string, field respjson.Field) {
		t.Helper()
		if field.Valid() || field.Raw() != "null" {
			t.Errorf("%s = %q, want null", name, field.Raw())
		}
	}

	t.Run("configured", func(t *testing.T) {
		env := read(t, `
			"container_size":"large", "desktop":{"enabled":true},
			"network":{"access":"restricted","allowed_domains":["files.example.invalid"]},
			"skills":[
				{"type":"skill_reference","skill_id":"search","version":"revision-7"},
				{"type":"skill_reference","skill_id":"review","version":null}
			],
			"setup_commands":[{"command":"pwd","cwd":"/workspace/tests"},{"command":"ls","cwd":null}]`)
		if env.ContainerSize != "large" || !env.Desktop.Enabled {
			t.Errorf("expected a large container with desktop enabled, got %s", env.RawJSON())
		}
		if env.Network.Access != "restricted" || !slices.Equal(env.Network.AllowedDomains, []string{"files.example.invalid"}) {
			t.Errorf("unexpected network policy %s", env.Network.RawJSON())
		}
		if len(env.Skills) != 2 || env.Skills[0].Version != "revision-7" {
			t.Fatalf("expected two skills with the first pinned to revision-7, got %s", env.JSON.Skills.Raw())
		}
		if len(env.SetupCommands) != 2 || env.SetupCommands[0].Cwd != "/workspace/tests" {
			t.Fatalf("expected two commands with the first in /workspace/tests, got %s", env.JSON.SetupCommands.Raw())
		}
		checkNull(t, "skills[1].version", env.Skills[1].JSON.Version)
		checkNull(t, "setup_commands[1].cwd", env.SetupCommands[1].JSON.Cwd)
	})
	const unset = `"container_size":null,"network":null,"desktop":null,"setup_commands":null`
	t.Run("null settings", func(t *testing.T) {
		env := read(t, unset+`,"skills":null`)
		checkNull(t, "container_size", env.JSON.ContainerSize)
		checkNull(t, "desktop", env.JSON.Desktop)
		checkNull(t, "network", env.JSON.Network)
		checkNull(t, "skills", env.JSON.Skills)
		checkNull(t, "setup_commands", env.JSON.SetupCommands)
	})
	t.Run("omitted skills", func(t *testing.T) {
		env := read(t, unset)
		if env.Skills != nil || env.JSON.Skills.Raw() != "" {
			t.Errorf("skills = %q, want omission", env.JSON.Skills.Raw())
		}
	})
}
