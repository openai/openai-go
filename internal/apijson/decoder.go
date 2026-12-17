// The deserialization algorithm from apijson may be subject to improvements
// between minor versions, particularly with respect to calling [json.Unmarshal]
// into param unions.

package apijson

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/tidwall/gjson"

	"github.com/openai/openai-go/v4/internal/encoding/json/sentinel"
	"github.com/openai/openai-go/v4/packages/param"
)

// decoders is a synchronized map with roughly the following type:
// map[reflect.Type]decoderFunc
var decoders sync.Map

// Unmarshal is similar to [encoding/json.Unmarshal] and parses the JSON-encoded
// data and stores it in the given pointer.
func Unmarshal(raw []byte, to any) error {
	d := &decoderBuilder{dateFormat: time.RFC3339}
	return d.unmarshal(raw, to)
}

// UnmarshalRoot is like Unmarshal, but doesn't try to call MarshalJSON on the
// root element. Useful if a struct's UnmarshalJSON is overrode to use the
// behavior of this encoder versus the standard library.
func UnmarshalRoot(raw []byte, to any) error {
	d := &decoderBuilder{dateFormat: time.RFC3339, root: true}
	return d.unmarshal(raw, to)
}

// UnmarshalWrappedObject decodes an object into body while preserving the
// wrapper's root decoding behavior for null and non-object values.
func UnmarshalWrappedObject(raw []byte, wrapper, body any) error {
	result := gjson.ParseBytes(raw)
	target := wrapper
	d := &decoderBuilder{dateFormat: time.RFC3339, root: true}
	if result.IsObject() {
		target = body
		d.preserveWrappedParamNulls = true
	}
	return d.unmarshalResult(result, target)
}

// decoderBuilder contains the 'compile-time' state of the decoder.
type decoderBuilder struct {
	// Whether or not this is the first element and called by [UnmarshalRoot], see
	// the documentation there to see why this is necessary.
	root bool
	// The dateFormat (a format string for [time.Format]) which is chosen by the
	// last struct tag that was seen.
	dateFormat                string
	preserveWrappedParamNulls bool
}

// decoderState contains the 'run-time' state of the decoder.
type decoderState struct {
	strict                            bool
	exactness                         exactness
	listScore                         *unionListScore
	unmatchedFields                   int
	validator                         *validationEntry
	preserveUnknownDiscriminatedUnion bool
	opaqueUnionItem                   bool
	scoreOpaqueItems                  bool
	checkRequiredFields               bool
}

// Exactness refers to how close to the type the result was if deserialization
// was successful. This is useful in deserializing unions, where you want to try
// each entry, first with strict, then with looser validation, without actually
// having to do a lot of redundant work by marshalling twice (or maybe even more
// times).
type exactness int8

const (
	// Some values had to fudged a bit, for example by converting a string to an
	// int, or an enum with extra values.
	loose exactness = iota
	// There are some extra arguments, but other wise it matches the union.
	extras
	// Exactly right.
	exact
)

// Count non-exact items from worst to best. Among lists with the same
// minimum exactness, prefer fewer loose items, then fewer with extra fields.
// If both counts tie, compare the total number of unmatched fields.
type unionListScore [exact]int

type decoderFunc func(node gjson.Result, value reflect.Value, state *decoderState) error

type decoderField struct {
	tag     parsedStructTag
	fn      decoderFunc
	idx     []int
	metaIdx []int
}

type decoderEntry struct {
	typ     reflect.Type
	builder decoderBuilder
}

func (d *decoderBuilder) unmarshal(raw []byte, to any) error {
	return d.unmarshalResult(gjson.ParseBytes(raw), to)
}

func (d *decoderBuilder) unmarshalResult(result gjson.Result, to any) error {
	value := reflect.ValueOf(to).Elem()
	if !value.IsValid() {
		return fmt.Errorf("apijson: cannot marshal into invalid value")
	}
	return d.typeDecoder(value.Type())(result, value, &decoderState{exactness: exact})
}

// unmarshalWithExactness is used for internal testing purposes.
func (d *decoderBuilder) unmarshalWithExactness(raw []byte, to any) (exactness, error) {
	value := reflect.ValueOf(to).Elem()
	result := gjson.ParseBytes(raw)
	if !value.IsValid() {
		return 0, fmt.Errorf("apijson: cannot marshal into invalid value")
	}
	state := decoderState{strict: false, exactness: exact}
	err := d.typeDecoder(value.Type())(result, value, &state)
	return state.exactness, err
}

func (d *decoderBuilder) typeDecoder(t reflect.Type) decoderFunc {
	entry := decoderEntry{typ: t, builder: *d}

	if fi, ok := decoders.Load(entry); ok {
		return fi.(decoderFunc)
	}

	// To deal with recursive types, populate the map with an
	// indirect func before we build it. This type waits on the
	// real func (f) to be ready and then calls it. This indirect
	// func is only used for recursive types.
	var (
		wg sync.WaitGroup
		f  decoderFunc
	)
	wg.Add(1)
	fi, loaded := decoders.LoadOrStore(entry, decoderFunc(func(node gjson.Result, v reflect.Value, state *decoderState) error {
		wg.Wait()
		return f(node, v, state)
	}))
	if loaded {
		return fi.(decoderFunc)
	}

	// Compute the real decoder and replace the indirect func with it.
	f = d.newTypeDecoder(t)
	wg.Done()
	decoders.Store(entry, f)
	return f
}

// validatedTypeDecoder wraps the type decoder with a validator. This is helpful
// for ensuring that enum fields are correct.
func (d *decoderBuilder) validatedTypeDecoder(t reflect.Type, entry *validationEntry) decoderFunc {
	dec := d.typeDecoder(t)
	if entry == nil {
		return dec
	}

	// Thread the current validation entry through the decoder,
	// but clean up in time for the next field.
	return func(node gjson.Result, v reflect.Value, state *decoderState) error {
		state.validator = entry
		err := dec(node, v, state)
		state.validator = nil
		return err
	}
}

func indirectUnmarshalerDecoder(n gjson.Result, v reflect.Value, state *decoderState) error {
	return v.Addr().Interface().(json.Unmarshaler).UnmarshalJSON([]byte(n.Raw))
}

func unmarshalerDecoder(n gjson.Result, v reflect.Value, state *decoderState) error {
	if v.Kind() == reflect.Pointer && v.CanSet() {
		v.Set(reflect.New(v.Type().Elem()))
	}
	return v.Interface().(json.Unmarshaler).UnmarshalJSON([]byte(n.Raw))
}

// Generated parameter unmarshallers delegate to UnmarshalRoot. Reuse its root
// decoder with this builder's settings so nested fields retain wrapped nulls.
func (d *decoderBuilder) preserveWrappedParamDecoder(t reflect.Type, fallback decoderFunc) decoderFunc {
	if !t.Implements(reflect.TypeFor[param.ParamStruct]()) || (!d.preserveWrappedParamNulls && !isStructUnion(t)) {
		return fallback
	}
	nested := *d
	nested.root = true
	nested.dateFormat = time.RFC3339
	decode := nested.typeDecoder(t)
	if d.preserveWrappedParamNulls {
		return decode
	}
	// A nested union such as an audio format must contribute to the outer
	// candidate's score. Its generated UnmarshalJSON resets the score.
	return func(node gjson.Result, value reflect.Value, state *decoderState) error {
		if state.checkRequiredFields {
			return decode(node, value, state)
		}
		return fallback(node, value, state)
	}
}

// A list can contain a tagged union directly or a composite that adds
// variants to one. Both must score their elements in the caller's state.
func isTaggedUnionSlice(t reflect.Type) bool {
	if t.Kind() != reflect.Slice || !isStructUnion(t.Elem()) {
		return false
	}
	if _, registered := unionRegistry[t.Elem()]; registered {
		return true
	}
	for field := range t.Elem().Fields() {
		if field.Type.Kind() == reflect.Pointer && unionRegistry[field.Type.Elem()].discriminatorKey != "" && isStructUnion(field.Type.Elem()) {
			return true
		}
	}
	return false
}

func (d *decoderBuilder) newTypeDecoder(t reflect.Type) decoderFunc {
	isRoot := d.root

	if t.ConvertibleTo(reflect.TypeOf(time.Time{})) {
		return d.newTimeTypeDecoder(t)
	}

	if t.Implements(reflect.TypeOf((*param.Optional)(nil)).Elem()) {
		return d.newOptTypeDecoder(t)
	}

	// Named union-list roots need UnmarshalJSON for encoding/json, but nested
	// apijson decodes must retain the parent state for exactness selection.
	if isTaggedUnionSlice(t) {
		d.root = false
		return d.newArrayTypeDecoder(t)
	}

	// A union such as string | []ContentPart can wrap the tagged list.
	// Its generated UnmarshalJSON would reset the parent match score.
	if !d.root && isStructUnion(t) {
		for field := range t.Fields() {
			if isTaggedUnionSlice(field.Type) {
				return d.newStructUnionDecoder(t)
			}
		}
	}

	if !d.root && t.Implements(reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()) {
		return d.preserveWrappedParamDecoder(t, unmarshalerDecoder)
	}
	if !d.root && reflect.PointerTo(t).Implements(reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()) {
		if _, ok := unionVariants[t]; !ok {
			return d.preserveWrappedParamDecoder(t, indirectUnmarshalerDecoder)
		}
	}
	d.root = false

	if _, ok := unionRegistry[t]; ok {
		if isStructUnion(t) {
			return d.newStructUnionDecoder(t)
		}
		return d.newUnionDecoder(t)
	}

	switch t.Kind() {
	case reflect.Pointer:
		inner := t.Elem()
		innerBuilder := *d
		innerBuilder.root = isRoot
		innerDecoder := innerBuilder.typeDecoder(inner)

		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			if !v.IsValid() {
				return fmt.Errorf("apijson: unexpected invalid reflection value %+#v", v)
			}

			newValue := reflect.New(inner).Elem()
			err := innerDecoder(n, newValue, state)
			if err != nil {
				return err
			}

			v.Set(newValue.Addr())
			return nil
		}
	case reflect.Struct:
		if isStructUnion(t) {
			return d.newStructUnionDecoder(t)
		}
		return d.newStructTypeDecoder(t, isRoot)
	case reflect.Array:
		fallthrough
	case reflect.Slice:
		return d.newArrayTypeDecoder(t)
	case reflect.Map:
		return d.newMapDecoder(t)
	case reflect.Interface:
		return func(node gjson.Result, value reflect.Value, state *decoderState) error {
			if !value.IsValid() {
				return fmt.Errorf("apijson: unexpected invalid value %+#v", value)
			}
			if node.Value() != nil && value.CanSet() {
				value.Set(reflect.ValueOf(node.Value()))
			}
			return nil
		}
	default:
		return d.newPrimitiveTypeDecoder(t)
	}
}

func (d *decoderBuilder) newMapDecoder(t reflect.Type) decoderFunc {
	keyType := t.Key()
	itemType := t.Elem()
	itemDecoder := d.typeDecoder(itemType)

	return func(node gjson.Result, value reflect.Value, state *decoderState) (err error) {
		if !node.IsObject() && node.Type != gjson.Null {
			return fmt.Errorf("apijson: could not deserialize to an object")
		}

		// Counting with node.Map would materialize a second map before ForEach.
		mapValue := reflect.MakeMap(t)

		node.ForEach(func(key, value gjson.Result) bool {
			// It's fine for us to just use `ValueOf` here because the key types will
			// always be primitive types so we don't need to decode it using the standard pattern
			keyValue := reflect.ValueOf(key.Value())
			if !keyValue.IsValid() {
				if err == nil {
					err = fmt.Errorf("apijson: received invalid key type %v", keyValue.String())
				}
				return false
			}
			if keyValue.Type() != keyType {
				if err == nil {
					err = fmt.Errorf("apijson: expected key type %v but got %v", keyType, keyValue.Type())
				}
				return false
			}

			itemValue := reflect.New(itemType).Elem()
			itemerr := itemDecoder(value, itemValue, state)
			if itemerr != nil {
				if err == nil {
					err = itemerr
				}
				return false
			}

			mapValue.SetMapIndex(keyValue, itemValue)
			return true
		})

		if err != nil {
			return err
		}
		value.Set(mapValue)
		return nil
	}
}

// decodeFloatArray skips the intermediate []gjson.Result for numeric vectors.
// Mixed arrays still need the normal per-element coercion and union scoring.
func decodeFloatArray(node gjson.Result) ([]float64, bool) {
	raw := node.Raw
	// Exclude nested containers and strings before counting delimiters. Direct
	// UnmarshalJSON calls may supply invalid input, so validate before sizing.
	if len(raw) <= 2 || strings.ContainsAny(raw[1:], "\"[{") || !gjson.Valid(raw) {
		return nil, false
	}
	count := strings.Count(raw, ",") + 1
	values := make([]float64, 0, count)
	node.ForEach(func(_, item gjson.Result) bool {
		if item.Type != gjson.Number {
			return false
		}
		values = append(values, item.Num)
		return true
	})
	return values, len(values) == count
}

func (d *decoderBuilder) newArrayTypeDecoder(t reflect.Type) decoderFunc {
	preserveUnknownUnion := isTaggedUnionSlice(t)
	itemBuilder := *d
	if preserveUnknownUnion {
		itemBuilder.root = true
	}
	itemDecoder := itemBuilder.typeDecoder(t.Elem())
	plainFloats := t == reflect.TypeFor[[]float64]()

	return func(node gjson.Result, value reflect.Value, state *decoderState) (err error) {
		if !node.IsArray() {
			return fmt.Errorf("apijson: could not deserialize to an array")
		}

		if plainFloats && state.listScore == nil && state.validator == nil {
			if floats, ok := decodeFloatArray(node); ok {
				value.Set(reflect.ValueOf(floats))
				return nil
			}
		}
		arrayNode := node.Array()

		arrayValue := reflect.MakeSlice(reflect.SliceOf(t.Elem()), len(arrayNode), len(arrayNode))
		for i, itemNode := range arrayNode {
			itemState := state
			if preserveUnknownUnion {
				copy := *state
				// Score each item independently. Nested lists contribute to the
				// item's match without inflating the outer list's item counts.
				copy.exactness = exact
				copy.unmatchedFields = 0
				copy.listScore = nil
				copy.opaqueUnionItem = false
				copy.preserveUnknownDiscriminatedUnion = true
				itemState = &copy
			}
			err = itemDecoder(itemNode, arrayValue.Index(i), itemState)
			if err != nil {
				return err
			}
			if preserveUnknownUnion {
				state.unmatchedFields += itemState.unmatchedFields
				// Nested opaque parts lower the enclosing item's match quality
				// even though only the outer list counts that item.
				if state.scoreOpaqueItems && itemState.opaqueUnionItem {
					itemState.exactness = loose
				}
			}
			if state.listScore != nil && itemState.exactness < exact {
				state.listScore[itemState.exactness]++
			}
			if itemState.exactness < state.exactness {
				state.exactness = itemState.exactness
			}
		}

		value.Set(arrayValue)
		return nil
	}
}

// paramNullValue returns an explicit null assignable to t, if the field can
// represent one.
func paramNullValue(t reflect.Type) reflect.Value {
	switch t.Kind() {
	case reflect.Struct:
		value := reflect.New(t).Elem()
		if preserveParamJSON(value, "null") {
			return value
		}
	case reflect.Map, reflect.Slice:
		return sentinel.NullValue(t)
	case reflect.Interface:
		if t.NumMethod() == 0 {
			return reflect.ValueOf(param.Null[any]())
		}
	}
	return reflect.Value{}
}

func (d *decoderBuilder) newStructTypeDecoder(t reflect.Type, isRoot bool) decoderFunc {
	// map of json field name to struct field decoders
	decoderFields := map[string]decoderField{}
	anonymousDecoders := []decoderField{}
	extraDecoder := (*decoderField)(nil)
	var inlineDecoders []decoderField

	// Resolve metadata paths once per decoder. Keep the indices relative to
	// JSON so decoding never caches a reflect.Value from a caller's object.
	jsonField, hasJSON := t.FieldByName("JSON")
	metaIndex := func(name string) []int {
		if !hasJSON || jsonField.Type.Kind() != reflect.Struct {
			return nil
		}
		sub, _ := jsonField.Type.FieldByName(name)
		return sub.Index
	}
	rawIdx, extraIdx := metaIndex("raw"), metaIndex("ExtraFields")

	validationEntries := validationRegistry[t]
	paramRoot := isRoot && t.Implements(reflect.TypeFor[param.ParamStruct]())

	for i := 0; i < t.NumField(); i++ {
		idx := []int{i}
		field := t.FieldByIndex(idx)
		if !field.IsExported() {
			continue
		}

		var validator *validationEntry
		for _, entry := range validationEntries {
			if entry.field.Offset == field.Offset {
				validator = &entry
				break
			}
		}

		// If this is an embedded struct, traverse one level deeper to extract
		// the fields and get their encoders as well.
		if field.Anonymous {
			anonymousDecoders = append(anonymousDecoders, decoderField{
				fn:  d.typeDecoder(field.Type),
				idx: idx[:],
			})
			continue
		}
		// If json tag is not present, then we skip, which is intentionally
		// different behavior from the stdlib.
		ptag, ok := parseJSONStructTag(field)
		if !ok {
			continue
		}
		// We only want to support unexported fields if they're tagged with
		// `extras` because that field shouldn't be part of the public API.
		if ptag.extras {
			extraDecoder = &decoderField{ptag, d.typeDecoder(field.Type.Elem()), idx, nil}
			continue
		}
		if ptag.inline {
			df := decoderField{ptag, d.typeDecoder(field.Type), idx, metaIndex(field.Name)}
			inlineDecoders = append(inlineDecoders, df)
			continue
		}
		if ptag.metadata {
			continue
		}

		oldFormat := d.dateFormat
		dateFormat, ok := parseFormatStructTag(field)
		if ok {
			switch dateFormat {
			case "date-time":
				d.dateFormat = time.RFC3339
			case "date":
				d.dateFormat = "2006-01-02"
			}
		}

		decoderFields[ptag.name] = decoderField{
			ptag,
			d.validatedTypeDecoder(field.Type, validator),
			idx, metaIndex(field.Name),
		}

		d.dateFormat = oldFormat
	}

	selectInline := inlineUnionSelector(t, inlineDecoders)
	preserveWrappedParamNulls := d.preserveWrappedParamNulls
	return func(node gjson.Result, value reflect.Value, state *decoderState) (err error) {
		// Plain structs represent JSON objects. Inline structs represent
		// unions and may legitimately decode from scalar or array values.
		if isRoot && len(inlineDecoders) == 0 && !node.IsObject() && node.Type != gjson.Null {
			var object struct{}
			if decodeErr := json.Unmarshal([]byte(node.Raw), &object); decodeErr != nil {
				var typeErr *json.UnmarshalTypeError
				if errors.As(decodeErr, &typeErr) {
					typeErr.Type = t
					return typeErr
				}
			}
		}

		var metadata reflect.Value
		if hasJSON {
			metadata = value.FieldByIndex(jsonField.Index)
			if rawIdx != nil {
				setUnexportedField(metadata.FieldByIndex(rawIdx), node.Raw)
			}
		}

		for _, decoder := range anonymousDecoders {
			// ignore errors
			_ = decoder.fn(node, value.FieldByIndex(decoder.idx), state)
		}

		selectedInline := selectInline(node)
		for i, inlineDecoder := range inlineDecoders {
			var meta Field
			dest := value.FieldByIndex(inlineDecoder.idx)
			if selectedInline >= 0 && selectedInline != i {
				dest.SetZero()
				setMetadataSubField(metadata, inlineDecoder.metaIdx, Field{})
				continue
			}
			isValid := false
			if dest.IsValid() && node.Type != gjson.Null {
				inlineState := decoderState{exactness: state.exactness, strict: true}
				err = inlineDecoder.fn(node, dest, &inlineState)
				if err == nil {
					isValid = true
				}
			}

			if node.Type == gjson.Null {
				meta = Field{
					raw:    node.Raw,
					status: null,
				}
			} else if !isValid {
				// If an inline decoder fails, unset the field and move on.
				if dest.IsValid() {
					dest.SetZero()
				}
				continue
			} else if isValid {
				meta = Field{
					raw:    node.Raw,
					status: valid,
				}
			}
			setMetadataSubField(metadata, inlineDecoder.metaIdx, meta)
		}

		typedExtraType := reflect.Type(nil)
		typedExtraFields := reflect.Value{}
		if extraDecoder != nil {
			typedExtraType = value.FieldByIndex(extraDecoder.idx).Type()
			typedExtraFields = reflect.MakeMap(typedExtraType)
		}
		var untypedExtraFields map[string]Field

		fields := node.Map()
		if paramRoot && state.checkRequiredFields {
			for name, field := range decoderFields {
				if field.tag.required && !fields[name].Exists() {
					// A stored variant may represent the omission without adding
					// a zero value when the request is serialized again.
					state.exactness = min(state.exactness, extras)
					state.unmatchedFields++
				}
			}
		}
		for fieldName, itemNode := range fields {
			df, explicit := decoderFields[fieldName]
			preserveParamNull := preserveWrappedParamNulls && explicit
			var (
				dest reflect.Value
				fn   decoderFunc
				meta Field
			)
			if explicit {
				fn = df.fn
				dest = value.FieldByIndex(df.idx)
			}
			if !explicit && extraDecoder != nil {
				dest = reflect.New(typedExtraType.Elem()).Elem()
				fn = extraDecoder.fn
			}

			isValid := false
			if dest.IsValid() && itemNode.Type != gjson.Null {
				if preserveParamNull {
					// A new value replaces a previously decoded explicit null.
					if p, ok := dest.Interface().(param.ParamStruct); ok && param.IsNull(p) {
						dest.SetZero()
					}
				}
				err = fn(itemNode, dest, state)
				if err == nil {
					isValid = true
				} else if explicit && paramRoot {
					if state.checkRequiredFields && df.tag.required {
						// Inferring a variant from a field that did not decode
						// would silently drop the field on the next marshal.
						return err
					}
					// An invalid field is tolerated for loose decoding but cannot
					// make a partially decoded union candidate an exact match.
					state.exactness = loose
				}
			}

			// Handle null [param.Opt]
			if itemNode.Type == gjson.Null && dest.IsValid() && dest.Type().Implements(reflect.TypeOf((*param.Optional)(nil)).Elem()) {
				_ = dest.Addr().Interface().(json.Unmarshaler).UnmarshalJSON([]byte(itemNode.Raw))
				continue
			}

			if itemNode.Type == gjson.Null {
				// A nil optional any parameter is omitted on marshal. Retain explicit null separately.
				optionalAny := paramRoot && explicit && !df.tag.required && dest.Type() == reflect.TypeFor[any]()
				if preserveParamNull || optionalAny {
					if nullValue := paramNullValue(dest.Type()); nullValue.IsValid() {
						dest.Set(nullValue)
						continue
					}
				}
				meta = Field{
					raw:    itemNode.Raw,
					status: null,
				}
			} else if !isValid {
				meta = Field{
					raw:    itemNode.Raw,
					status: invalid,
				}
			} else if isValid {
				meta = Field{
					raw:    itemNode.Raw,
					status: valid,
				}
			}

			if explicit {
				setMetadataSubField(metadata, df.metaIdx, meta)
			}
			if !explicit {
				if untypedExtraFields == nil {
					untypedExtraFields = make(map[string]Field)
				}
				untypedExtraFields[fieldName] = meta
			}
			if !explicit && extraDecoder != nil {
				typedExtraFields.SetMapIndex(reflect.ValueOf(fieldName), dest)
			}
		}

		if extraDecoder != nil && typedExtraFields.Len() > 0 {
			value.FieldByIndex(extraDecoder.idx).Set(typedExtraFields)
		}

		// Set exactness to 'extras' if there are untyped, extra fields.
		if len(untypedExtraFields) > 0 {
			state.exactness = min(state.exactness, extras)
			state.unmatchedFields += len(untypedExtraFields)
			if extraIdx != nil {
				setMetadataExtraFields(metadata.FieldByIndex(extraIdx), untypedExtraFields)
			}
		}
		return nil
	}
}

func (d *decoderBuilder) newPrimitiveTypeDecoder(t reflect.Type) decoderFunc {
	// A primitive with no exported methods cannot implement either enum
	// interface. Check once here to avoid boxing every decoded value.
	checkMethods := t.NumMethod() != 0
	switch t.Kind() {
	case reflect.String:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetString(n.String())
			if guardStrict(state, n.Type != gjson.String) {
				return fmt.Errorf("apijson: failed to parse string strictly")
			}
			// Everything that is not an object can be loosely stringified.
			if n.Type == gjson.JSON {
				return fmt.Errorf("apijson: failed to parse string")
			}

			state.validateString(v)

			if checkMethods && guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed string enum validation")
			}
			return nil
		}
	case reflect.Bool:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetBool(n.Bool())
			if guardStrict(state, n.Type != gjson.True && n.Type != gjson.False) {
				return fmt.Errorf("apijson: failed to parse bool strictly")
			}
			// Numbers and strings that are either 'true' or 'false' can be loosely
			// deserialized as bool.
			if n.Type == gjson.String && (n.Raw != "true" && n.Raw != "false") || n.Type == gjson.JSON {
				return fmt.Errorf("apijson: failed to parse bool")
			}

			state.validateBool(v)

			if checkMethods && guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed bool enum validation")
			}
			return nil
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetInt(n.Int())
			if guardStrict(state, n.Type != gjson.Number || n.Num != float64(int(n.Num))) {
				return fmt.Errorf("apijson: failed to parse int strictly")
			}
			// Numbers, booleans, and strings that maybe look like numbers can be
			// loosely deserialized as numbers.
			if n.Type == gjson.JSON || (n.Type == gjson.String && !canParseAsNumber(n.Str)) {
				return fmt.Errorf("apijson: failed to parse int")
			}

			state.validateInt(v)

			if checkMethods && guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed int enum validation")
			}
			return nil
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetUint(n.Uint())
			if guardStrict(state, n.Type != gjson.Number || n.Num != float64(int(n.Num)) || n.Num < 0) {
				return fmt.Errorf("apijson: failed to parse uint strictly")
			}
			// Numbers, booleans, and strings that maybe look like numbers can be
			// loosely deserialized as uint.
			if n.Type == gjson.JSON || (n.Type == gjson.String && !canParseAsNumber(n.Str)) {
				return fmt.Errorf("apijson: failed to parse uint")
			}
			if checkMethods && guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed uint enum validation")
			}
			return nil
		}
	case reflect.Float32, reflect.Float64:
		return func(n gjson.Result, v reflect.Value, state *decoderState) error {
			v.SetFloat(n.Float())
			if guardStrict(state, n.Type != gjson.Number) {
				return fmt.Errorf("apijson: failed to parse float strictly")
			}
			// Numbers, booleans, and strings that maybe look like numbers can be
			// loosely deserialized as floats.
			if n.Type == gjson.JSON || (n.Type == gjson.String && !canParseAsNumber(n.Str)) {
				return fmt.Errorf("apijson: failed to parse float")
			}
			if checkMethods && guardUnknown(state, v) {
				return fmt.Errorf("apijson: failed float enum validation")
			}
			return nil
		}
	default:
		return func(node gjson.Result, v reflect.Value, state *decoderState) error {
			return fmt.Errorf("unknown type received at primitive decoder: %s", t.String())
		}
	}
}

func (d *decoderBuilder) newOptTypeDecoder(t reflect.Type) decoderFunc {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	valueField, _ := t.FieldByName("Value")
	return func(n gjson.Result, v reflect.Value, state *decoderState) error {
		state.validateOptKind(n, valueField.Type)
		return v.Addr().Interface().(json.Unmarshaler).UnmarshalJSON([]byte(n.Raw))
	}
}

func (d *decoderBuilder) newTimeTypeDecoder(t reflect.Type) decoderFunc {
	format := d.dateFormat
	return func(n gjson.Result, v reflect.Value, state *decoderState) error {
		parsed, err := time.Parse(format, n.Str)
		if err == nil {
			v.Set(reflect.ValueOf(parsed).Convert(t))
			return nil
		}

		if guardStrict(state, true) {
			return err
		}

		layouts := []string{
			"2006-01-02",
			"2006-01-02T15:04:05Z07:00",
			"2006-01-02T15:04:05Z0700",
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05Z07:00",
			"2006-01-02 15:04:05Z0700",
			"2006-01-02 15:04:05",
		}

		for _, layout := range layouts {
			parsed, err := time.Parse(layout, n.Str)
			if err == nil {
				v.Set(reflect.ValueOf(parsed).Convert(t))
				return nil
			}
		}

		return fmt.Errorf("unable to leniently parse date-time string: %s", n.Str)
	}
}

func setUnexportedField(field reflect.Value, value any) {
	reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Set(reflect.ValueOf(value))
}

func guardStrict(state *decoderState, cond bool) bool {
	if !cond {
		return false
	}

	if state.strict {
		return true
	}

	state.exactness = loose
	return false
}

func canParseAsNumber(str string) bool {
	_, err := strconv.ParseFloat(str, 64)
	return err == nil
}

var stringType = reflect.TypeOf(string(""))

func guardUnknown(state *decoderState, v reflect.Value) bool {
	if have, ok := v.Interface().(interface{ IsKnown() bool }); guardStrict(state, ok && !have.IsKnown()) {
		return true
	}

	constantString, ok := v.Interface().(interface{ Default() string })
	named := v.Type() != stringType
	return guardStrict(state, ok && named && v.Equal(reflect.ValueOf(constantString.Default())))
}
