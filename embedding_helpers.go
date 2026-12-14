package openai

import (
	"errors"
	"fmt"
	"math"
)

// Float32 returns a new slice containing the numeric embedding rounded to float32.
// It returns an error for missing or base64 embeddings and for non-finite values
// or values outside the float32 range. Very small values may round to zero.
func (e Embedding) Float32() ([]float32, error) {
	values := e.Embedding.OfFloatArray
	if values == nil {
		return nil, errors.New("openai: expected a numeric embedding, request encoding_format=float")
	}

	vector := make([]float32, len(values))
	for i, value := range values {
		if math.IsNaN(value) || math.Abs(value) > math.MaxFloat32 {
			return nil, fmt.Errorf("openai: embedding value at index %d is outside the finite float32 range", i)
		}
		vector[i] = float32(value)
	}
	return vector, nil
}
