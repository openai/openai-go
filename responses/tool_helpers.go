package responses

import "github.com/openai/openai-go/v4/packages/param"

// ToolParamOfFunctionWithDescription creates a function tool with an explicit
// description. Use ToolParamOfFunction to omit the description.
func ToolParamOfFunctionWithDescription(name, description string, parameters map[string]any, strict bool) ToolUnionParam {
	tool := ToolParamOfFunction(name, parameters, strict)
	tool.OfFunction.Description = param.NewOpt(description)
	return tool
}
