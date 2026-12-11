package openai_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/openai/openai-go/v4"
)

// Start with a non-nil slice when collecting a project override. An empty slice
// disables watermarking; nil means the field is omitted, as needed for inheritance.
func ExampleAdminOrganizationProjectTextWatermarkingUpdateParams() {
	selected := []string{}
	params := openai.AdminOrganizationProjectTextWatermarkingUpdateParams{
		Source:          openai.AdminOrganizationProjectTextWatermarkingUpdateParamsSourceProjectOverride,
		EnabledModelIDs: selected,
	}
	body, err := json.Marshal(params)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(body))
	// Output: {"enabled_model_ids":[],"source":"project_override"}
}

func TestTextWatermarkingModelListPresence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params openai.AdminOrganizationProjectTextWatermarkingUpdateParams
		want   string
	}{
		{"inherit", openai.AdminOrganizationProjectTextWatermarkingUpdateParams{Source: openai.AdminOrganizationProjectTextWatermarkingUpdateParamsSourceOrganizationDefault}, `{"source":"organization_default"}`},
		{"empty override", openai.AdminOrganizationProjectTextWatermarkingUpdateParams{EnabledModelIDs: []string{}, Source: openai.AdminOrganizationProjectTextWatermarkingUpdateParamsSourceProjectOverride}, `{"enabled_model_ids":[],"source":"project_override"}`},
		{"list only", openai.AdminOrganizationProjectTextWatermarkingUpdateParams{EnabledModelIDs: []string{}}, `{"enabled_model_ids":[]}`},
		{"omitted", openai.AdminOrganizationProjectTextWatermarkingUpdateParams{}, `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.params)
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != tc.want {
				t.Fatalf("got %s, want %s", body, tc.want)
			}
		})
	}
}
