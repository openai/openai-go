package apijson

import (
	"reflect"

	"github.com/openai/openai-go/v4/packages/respjson"
)

func setMetadataSubField(metadata reflect.Value, index []int, meta Field) {
	if index == nil {
		return
	}
	target := metadata.FieldByIndex(index)
	if !target.CanSet() {
		return
	}
	// Assign through the address to avoid boxing a new field value on every write.
	switch dst := target.Addr().Interface().(type) {
	case *Field:
		*dst = meta
	case *respjson.Field:
		*dst = meta.toRespField()
	}
}

func setMetadataExtraFields(target reflect.Value, metaExtras map[string]Field) {
	if target.Type() == reflect.TypeOf(metaExtras) {
		target.Set(reflect.ValueOf(metaExtras))
		return
	}

	newMap := make(map[string]respjson.Field, len(metaExtras))
	if target.Type() == reflect.TypeOf(newMap) {
		for k, v := range metaExtras {
			newMap[k] = v.toRespField()
		}
		target.Set(reflect.ValueOf(newMap))
	}
}

func (f Field) toRespField() respjson.Field {
	if f.IsMissing() {
		return respjson.Field{}
	} else if f.IsNull() {
		return respjson.NewField("null")
	} else if f.IsInvalid() {
		return respjson.NewInvalidField(f.raw)
	} else {
		return respjson.NewField(f.raw)
	}
}
