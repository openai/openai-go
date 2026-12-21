package param

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	shimjson "github.com/openai/openai-go/v4/internal/encoding/json"

	"github.com/openai/openai-go/v4/internal/encoding/sjson"
	"github.com/tidwall/gjson"
)

// EncodedAsDate is not be stable and shouldn't be relied upon
type EncodedAsDate Opt[time.Time]

// If we want to set a literal key value into JSON using sjson, we need to make sure it doesn't have
// special characters that sjson interprets as a path.
var EscapeSJSONKey = strings.NewReplacer("\\", "\\\\", "|", "\\|", "#", "\\#", "@", "\\@", "*", "\\*", ".", "\\.", ":", "\\:", "?", "\\?").Replace

type forceOmit int

func (m EncodedAsDate) MarshalJSON() ([]byte, error) {
	underlying := Opt[time.Time](m)
	bytes := underlying.MarshalJSONWithTimeLayout("2006-01-02")
	if len(bytes) > 0 {
		return bytes, nil
	}
	return underlying.MarshalJSON()
}

// MarshalObject uses a shimmed 'encoding/json' from Go 1.24, to support the 'omitzero' tag
//
// Stability for the API of MarshalObject is not guaranteed.
func MarshalObject[T ParamStruct](f T, underlying any) ([]byte, error) {
	return MarshalWithExtras(f, underlying, f.extraFields())
}

// MarshalWithExtras is used to marshal a struct with additional properties.
//
// Stability for the API of MarshalWithExtras is not guaranteed.
func MarshalWithExtras[T ParamStruct, R any](f T, underlying any, extras map[string]R) ([]byte, error) {
	if f.null() {
		return []byte("null"), nil
	} else if len(extras) > 0 {
		return marshalExtraFields(underlying, extras)
	} else if ovr, ok := f.Overrides(); ok {
		return shimjson.Marshal(ovr)
	} else {
		return shimjson.Marshal(underlying, shimjson.WithSkipCompaction(true))
	}
}

// Keep the request type T out of this helper so generated request structs
// with the same extra-field value type share one compiled merge implementation.
func marshalExtraFields[R any](underlying any, extras map[string]R) ([]byte, error) {
	bytes, err := shimjson.Marshal(underlying)
	if err != nil {
		return nil, err
	}
	keys := slices.Sorted(maps.Keys(extras))
	object := gjson.ParseBytes(bytes)
	legacy := !object.IsObject()
	for _, k := range keys {
		// Omit has always accepted an unescaped SJSON path. Preserve its
		// effects on earlier extras as well as on the underlying object.
		if any(extras[k]) == Omit && (k == "" || EscapeSJSONKey(k) != k) {
			legacy = true
			break
		}
	}
	if legacy {
		for _, k := range keys {
			v := extras[k]
			if any(v) == Omit {
				// Errors when handling ForceOmitted are ignored.
				if b, e := sjson.DeleteBytes(bytes, k); e == nil {
					bytes = b
				}
				continue
			}
			bytes, err = sjson.SetBytes(bytes, EscapeSJSONKey(k), v)
			if err != nil {
				return nil, err
			}
		}
		return bytes, nil
	}

	// Encode in the established sorted order before merging, so custom
	// marshalers and errors still occur in that order. SJSON encodes []byte
	// and numbers differently from encoding/json. Encoding against a fixed
	// small object avoids copying the growing output for every extra field.
	type encodedExtra struct {
		value  []byte
		member []byte
	}
	fields := make(map[string]encodedExtra, len(keys))
	for _, k := range keys {
		v := extras[k]
		if any(v) == Omit {
			fields[k] = encodedExtra{}
			continue
		}
		encoded, err := sjson.SetBytes([]byte("{}"), "v", v)
		if err != nil {
			return nil, err
		}
		value := encoded[len(`{"v":`) : len(encoded)-1]
		member, err := sjson.SetRawBytes([]byte("{}"), EscapeSJSONKey(k), value)
		if err != nil {
			return nil, err
		}
		fields[k] = encodedExtra{value: value, member: member[1 : len(member)-1]}
	}

	merged := make([]byte, 0, len(bytes))
	merged = append(merged, '{')
	object.ForEach(func(key, value gjson.Result) bool {
		field, replaced := fields[key.Str]
		if replaced {
			delete(fields, key.Str)
			if field.value == nil { // Omit
				return true
			}
		}
		if len(merged) > 1 {
			merged = append(merged, ',')
		}
		merged = append(merged, key.Raw...)
		merged = append(merged, ':')
		if replaced {
			merged = append(merged, field.value...)
		} else {
			merged = append(merged, value.Raw...)
		}
		return true
	})
	for _, k := range keys {
		if field, remaining := fields[k]; remaining && field.value != nil {
			if len(merged) > 1 {
				merged = append(merged, ',')
			}
			merged = append(merged, field.member...)
		}
	}
	return append(merged, '}'), nil
}

// MarshalUnion uses a shimmed 'encoding/json' from Go 1.24, to support the 'omitzero' tag
//
// Stability for the API of MarshalUnion is not guaranteed.
func MarshalUnion[T ParamStruct](metadata T, variants ...any) ([]byte, error) {
	if data, err, present := marshalPresentVariant(reflect.TypeFor[T](), variants); present {
		return data, err
	}
	if metadata.null() {
		return []byte("null"), nil
	}
	if ovr, ok := metadata.Overrides(); ok {
		return shimjson.Marshal(ovr)
	}
	return []byte("null"), nil
}

// Share variant selection and encoding across union types. Keeping metadata in
// the typed caller avoids boxing the entire union on every marshal.
func marshalPresentVariant(typ reflect.Type, variants []any) ([]byte, error, bool) {
	nPresent := 0
	var presentIdx int
	for i, variant := range variants {
		if !IsOmitted(variant) {
			nPresent++
			presentIdx = i
		}
	}
	switch nPresent {
	case 0:
		return nil, nil, false
	case 1:
		data, err := shimjson.Marshal(variants[presentIdx], shimjson.WithSkipCompaction(true))
		return data, err, true
	default:
		return nil, &json.MarshalerError{
			Type: typ,
			Err:  fmt.Errorf("expected union to have only one present variant, got %d", nPresent),
		}, true
	}
}
