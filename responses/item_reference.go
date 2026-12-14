package responses

import "github.com/openai/openai-go/v4/internal/apijson"

func init() {
	apijson.RegisterNullableDiscriminator[ResponseInputItemItemReferenceParam]()
}
