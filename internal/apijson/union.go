package apijson

import (
	"errors"
	"reflect"
	"slices"
	"strings"

	"github.com/openai/openai-go/v3/packages/param"

	"github.com/tidwall/gjson"

	"github.com/openai/openai-go/v4/packages/param"
)

var apiUnionType = reflect.TypeOf(param.APIUnion{})

// param.SetJSON accepts an unexported setter interface. The decoder only has a
// runtime reflect.Value, so invoke it reflectively after verifying the pointer.
var setParamJSON = reflect.ValueOf(param.SetJSON)

func preserveParamJSON(v reflect.Value, raw string) bool {
	if !v.CanAddr() || !v.Addr().Type().Implements(setParamJSON.Type().In(1)) {
		return false
	}
	setParamJSON.Call([]reflect.Value{reflect.ValueOf([]byte(raw)), v.Addr()})
	return true
}

func isStructUnion(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Type == apiUnionType && t.Field(i).Anonymous {
			return true
		}
	}
	return false
}

func RegisterDiscriminatedUnion[T any](key string, mappings map[string]reflect.Type) {
	var t T
	entry := unionEntry{
		discriminatorKey: key,
		variants:         []UnionVariant{},
	}
	for k, typ := range mappings {
		entry.variants = append(entry.variants, UnionVariant{
			DiscriminatorValue: k,
			Type:               typ,
		})
	}
	unionRegistry[reflect.TypeOf(t)] = entry
}

// Tagged lists compare item counts first. For both lists and objects that
// extend a tagged union, prefer the match that drops fewer fields.
func (s *decoderState) betterUnionMatch(best *decoderState, compositeObject bool) bool {
	if s.exactness != best.exactness {
		return s.exactness > best.exactness
	}
	if s.listScore != nil && best.listScore != nil {
		if order := slices.Compare(s.listScore[:], best.listScore[:]); order != 0 {
			return order < 0
		}
	} else if !compositeObject {
		return false
	}
	return s.unmatchedFields < best.unmatchedFields
}

func (d *decoderBuilder) newStructUnionDecoder(t reflect.Type) decoderFunc {
	type variantDecoder struct {
		decoder    decoderFunc
		field      reflect.StructField
		taggedList bool
		tag        string
		fields     []unionObjectField
	}
	registration, discriminated := unionRegistry[t]
	decoders := []variantDecoder{}
	var fallbacks []variantDecoder
	var inheritedKey string
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		if field.Anonymous && field.Type == apiUnionType {
			continue
		}

		// Generated parameter and union-list unmarshallers start a fresh
		// decoder state. Decode in this candidate's state so extra fields
		// and mismatched enums lower its score, including inside lists.
		candidate := *d
		typ := field.Type
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		taggedList := isTaggedUnionSlice(typ)
		if !discriminated && field.Type.Kind() == reflect.Pointer &&
			(field.Type.Implements(reflect.TypeFor[param.ParamStruct]()) || taggedList) {
			candidate.root = true
		}
		variant := variantDecoder{decoder: candidate.typeDecoder(field.Type), field: field, taggedList: taggedList}
		// A composite union may extend an existing tagged union. Try its
		// concrete variants first: the nested union can also accept their
		// broader shape and silently discard the extension's fields.
		if !discriminated && field.Type.Kind() == reflect.Pointer {
			if entry, nested := unionRegistry[field.Type.Elem()]; nested && isStructUnion(field.Type.Elem()) {
				inheritedKey = entry.discriminatorKey
				variant.decoder = candidate.withOptionalUnionTag(field.Type.Elem(), inheritedKey, variant.decoder)
				fallbacks = append(fallbacks, variant)
				continue
			}
		}
		decoders = append(decoders, variant)
	}
	// A declared extension of the nested discriminator takes precedence
	// over structural matches, even for input with extra fields.
	// Each inherited tag records whether one of its variants allows omission.
	var optionalByTag map[string]bool
	if len(fallbacks) == 1 && inheritedKey != "" {
		optionalByTag = make(map[string]bool)
		for _, variant := range unionRegistry[fallbacks[0].field.Type.Elem()].variants {
			if tag, ok := variant.DiscriminatorValue.(string); ok {
				_, canOmit := unionObjectFields(variant.Type, inheritedKey)
				optionalByTag[tag] = optionalByTag[tag] || canOmit
			}
		}
		for i, variant := range decoders {
			typ := variant.field.Type
			if typ.Kind() != reflect.Pointer || typ.Elem().Kind() != reflect.Struct {
				continue
			}
			if fields, canOmit := unionObjectFields(typ.Elem(), inheritedKey); canOmit {
				decoders[i].fields = fields
			}
			for field := range typ.Elem().Fields() {
				if key, value, ok := unionStringConstant(field); ok && key == inheritedKey {
					decoders[i].tag = value
					break
				}
			}
		}
		inheritedKey = EscapeSJSONKey(inheritedKey)
	} else {
		inheritedKey = ""
	}
	decoders = append(decoders, fallbacks...)

	type discriminatedDecoder struct {
		variantDecoder
		discriminator any
	}
	discriminatedDecoders := []discriminatedDecoder{}
	var nullable []reflect.Type
	for _, variant := range registration.variants {
		if nullableDiscriminators[variant.Type] {
			nullable = append(nullable, variant.Type)
		}
		// For each union variant, find a matching decoder and save it
		for _, decoder := range decoders {
			fieldType := decoder.field.Type
			if fieldType.Kind() == reflect.Ptr {
				fieldType = fieldType.Elem()
			}
			if fieldType == variant.Type {
				discriminatedDecoders = append(discriminatedDecoders, discriminatedDecoder{
					decoder,
					variant.DiscriminatorValue,
				})
				break
			}
		}
	}
	var nullableVariants []unionObjectVariant
	if len(nullable) > 0 {
		nullableVariants = d.unionObjectVariants(t, registration.discriminatorKey, nullable)
	}
	// For variants sharing a primary tag, prefer a second constant (such as
	// a message role). Otherwise look for mutually exclusive required fields.
	type secondaryDiscriminator struct {
		key      string
		variants map[string]int
	}
	secondaryDiscriminators := map[any]secondaryDiscriminator{}
	requiredFields := map[any]map[string]int{}
	overlapping := map[any][]unionObjectVariant{}
	groups := map[any][]int{}
	for i, decoder := range discriminatedDecoders {
		groups[decoder.discriminator] = append(groups[decoder.discriminator], i)
	}
	for primary, indices := range groups {
		if len(indices) < 2 {
			continue
		}
		types := make([]reflect.Type, len(indices))
		for i, index := range indices {
			types[i] = discriminatedDecoders[index].field.Type.Elem()
		}
		key, values := sharedUnionConstant(types, registration.discriminatorKey)
		fields := distinctUnionFields(types, indices)
		// A secondary discriminator can select a variant without its required
		// payload. Score distinct required fields so an enclosing union can
		// prefer a complete match. With only a secondary discriminator, keep
		// the variant's own UnmarshalJSON to preserve extension fields.
		if key == "" || fields != nil {
			for i, index := range indices {
				if types[i].Implements(reflect.TypeFor[param.ParamStruct]()) {
					candidate := *d
					candidate.root = true
					discriminatedDecoders[index].decoder = candidate.typeDecoder(discriminatedDecoders[index].field.Type)
				}
			}
		}
		if key == "" {
			requiredFields[primary] = fields
			if fields == nil {
				overlapping[primary] = d.unionObjectVariants(t, registration.discriminatorKey, types)
			}
			continue
		}
		secondary := secondaryDiscriminator{key: EscapeSJSONKey(key), variants: map[string]int{}}
		for i, value := range values {
			secondary.variants[value] = indices[i]
		}
		secondaryDiscriminators[primary] = secondary
	}

	return func(n gjson.Result, v reflect.Value, state *decoderState) error {
		if discriminated && n.Type == gjson.JSON && len(registration.discriminatorKey) != 0 {
			discriminatorNode := n.Get(EscapeSJSONKey(registration.discriminatorKey))
			if len(nullableVariants) > 0 && discriminatorNode.Type == gjson.Null && discriminatorNode.Exists() {
				sub := decoderState{exactness: exact}
				best, err := matchUnionObject(t, nullableVariants, n, &sub)
				if err != nil {
					return err
				}
				if best.IsValid() && sub.exactness == exact {
					// Preserve the explicit null on the selected object. The
					// generated optional string alone would drop the key.
					for _, variant := range nullableVariants {
						field := best.Elem().FieldByIndex(variant.index)
						if !field.IsNil() {
							if obj, ok := field.Interface().(interface{ SetExtraFields(map[string]any) }); ok {
								obj.SetExtraFields(map[string]any{registration.discriminatorKey: nil})
							}
						}
					}
					v.Set(best.Elem())
					return nil
				}
			}
			discriminator := discriminatorNode.Value()
			preferred := -1
			if discriminatorNode.Type != gjson.JSON {
				if variants := overlapping[discriminator]; len(variants) > 1 {
					best, err := matchUnionObject(t, variants, n, state)
					if err != nil {
						return err
					}
					if best.IsValid() {
						v.Set(best.Elem())
						return nil
					}
				}
				if secondary, ok := secondaryDiscriminators[discriminator]; ok {
					value := n.Get(secondary.key)
					if index, ok := secondary.variants[value.Str]; ok && value.Type == gjson.String {
						preferred = index
					}
				} else {
					fields := requiredFields[discriminator]
					matched := false
					for key, index := range fields {
						if !n.Get(key).Exists() {
							continue
						}
						if matched {
							// Ambiguous input retains the original first-match behavior.
							preferred = -1
							break
						}
						matched = true
						preferred = index
					}
					if len(fields) != 0 && !matched {
						// No variant has its required key. Keep the first-match fallback,
						// but let an enclosing union prefer a complete stored item.
						state.exactness = loose
					}
				}
			}
			compatibleDiscriminatorType := false
			for i, decoder := range discriminatedDecoders {
				if reflect.TypeOf(discriminator) == reflect.TypeOf(decoder.discriminator) {
					compatibleDiscriminatorType = true
				}
				if discriminator == decoder.discriminator && (preferred < 0 || preferred == i) {
					inner := v.FieldByIndex(decoder.field.Index)
					// Preservation only applies to the union that is itself an array
					// element. Nested arrays will opt their own elements in.
					preserveUnknown := state.preserveUnknownDiscriminatedUnion
					state.preserveUnknownDiscriminatedUnion = false
					err := decoder.decoder(n, inner, state)
					state.preserveUnknownDiscriminatedUnion = preserveUnknown
					if err == nil {
						for _, other := range decoders {
							if other.field.Name != decoder.field.Name {
								v.FieldByIndex(other.field.Index).SetZero()
							}
						}
					}
					return err
				}
			}
			if state.preserveUnknownDiscriminatedUnion && discriminatorNode.Exists() && compatibleDiscriminatorType && preserveParamJSON(v, n.Raw) {
				state.opaqueUnionItem = true
				return nil
			}
			return errors.New("apijson: was not able to find discriminated union variant")
		}

		// Start below the loosest successful match.
		best := decoderState{exactness: loose - 1}
		bestVariant := -1
		var tagNode gjson.Result
		compositeObject := inheritedKey != "" && n.IsObject()
		if compositeObject {
			tagNode = n.Get(inheritedKey)
		}
		tag := tagNode.Str
		optional, known := optionalByTag[tag]
		tagged := tag != "" && slices.ContainsFunc(decoders, func(candidate variantDecoder) bool { return candidate.tag == tag })
		// A future tag belongs to neither the nested union nor its extensions.
		// Preserve it before an optional-tag variant can accept it structurally.
		if state.preserveUnknownDiscriminatedUnion && tagNode.Type == gjson.String && !tagged &&
			len(optionalByTag) != 0 && !known && preserveParamJSON(v, n.Raw) {
			state.opaqueUnionItem = true
			return nil
		}
		for i, decoder := range decoders {
			if (decoder.tag != "" && decoder.tag != tag) || (tagged && decoder.tag == "") {
				continue
			}
			// A loose object decoder can succeed on an empty object. Only try
			// an optional-tag extension for its own shape and a compatible tag.
			if len(decoder.fields) != 0 && ((tagNode.Exists() && !optional) ||
				!hasUnionObjectFields(n, decoder.fields)) {
				continue
			}
			// Pointers are used to discern JSON object variants from value variants
			if n.Type != gjson.JSON && decoder.field.Type.Kind() == reflect.Pointer {
				continue
			}

			sub := decoderState{strict: state.strict, exactness: exact, checkRequiredFields: state.checkRequiredFields || len(decoder.fields) != 0}
			sub.scoreOpaqueItems = state.scoreOpaqueItems || decoder.taggedList
			if decoder.taggedList {
				sub.listScore = &unionListScore{}
			}
			inner := v.FieldByIndex(decoder.field.Index)
			err := decoder.decoder(n, inner, &sub)
			if err != nil {
				continue
			}
			if sub.betterUnionMatch(&best, compositeObject) {
				best = sub
				bestVariant = i
				if best.exactness == exact {
					break
				}
			}
		}

		if best.exactness < loose {
			return errors.New("apijson: was not able to coerce type as union")
		}

		if state.strict && best.exactness != exact {
			return errors.New("apijson: was not able to coerce type as union strictly")
		}
		state.exactness = min(state.exactness, best.exactness)
		state.unmatchedFields += best.unmatchedFields

		for i := 0; i < len(decoders); i++ {
			if i == bestVariant {
				continue
			}
			v.FieldByIndex(decoders[i].field.Index).SetZero()
		}

		return nil
	}
}

type unionObjectVariant struct {
	index  []int
	fields []unionObjectField
	decode decoderFunc
}

type unionObjectField struct {
	key      string
	required bool
	constant *string
}

func unionObjectFields(typ reflect.Type, key string) ([]unionObjectField, bool) {
	if typ.Kind() != reflect.Struct {
		return nil, false
	}
	var fields []unionObjectField
	hasRequired := false
	optional := false
	for field := range typ.Fields() {
		tag, ok := parseJSONStructTag(field)
		if !ok {
			continue
		}
		if tag.name == key {
			optional = !tag.required && tag.defaultValue == nil && strings.Contains(field.Tag.Get("json"), ",omitzero")
			continue
		}
		var expected *string
		if tag.defaultValue != nil {
			if _, value, ok := unionStringConstant(field); ok {
				expected = &value
			}
		}
		if tag.required || expected != nil {
			fields = append(fields, unionObjectField{EscapeSJSONKey(tag.name), tag.required, expected})
			hasRequired = hasRequired || tag.required
		}
	}

	return fields, optional && hasRequired
}

// With a tag, consider only its registered variants. Without one, only a
// nested union can accept variants that explicitly allow the tag to be omitted.
func (d *decoderBuilder) unionObjectVariants(t reflect.Type, key string, tagged []reflect.Type) []unionObjectVariant {
	var variants []unionObjectVariant
	hasOptionalTag := false
	for member := range t.Fields() {
		if member.Type.Kind() != reflect.Pointer || member.Type.Elem().Kind() != reflect.Struct {
			continue
		}
		if tagged != nil && !slices.Contains(tagged, member.Type.Elem()) {
			continue
		}
		fields, canOmit := unionObjectFields(member.Type.Elem(), key)
		if tagged == nil && !canOmit {
			continue
		}
		hasOptionalTag = hasOptionalTag || canOmit
		candidate := *d
		candidate.root = true
		variants = append(variants, unionObjectVariant{member.Index, fields, candidate.typeDecoder(member.Type)})
	}
	if !hasOptionalTag {
		return nil
	}
	return variants
}

// A missing key and an explicit null both have type Null. Neither supplies
// a value the struct decoder can use to infer an optional-tag variant.
func hasUnionObjectFields(n gjson.Result, fields []unionObjectField) bool {
	for _, field := range fields {
		value := n.Get(field.key)
		if field.required && value.Type == gjson.Null {
			return false
		}
		// A default can supply a missing constant, never override a conflict.
		if field.constant != nil && value.Exists() && (value.Type != gjson.String || value.Str != *field.constant) {
			return false
		}
	}
	return true
}

// Overlapping variants may accept the same required fields but retain
// different optional fields. Break exactness ties by unmatched field count.
func matchUnionObject(t reflect.Type, variants []unionObjectVariant, n gjson.Result, state *decoderState) (reflect.Value, error) {
	var best reflect.Value
	bestExactness := loose - 1
	var bestUnmatched int
	var firstErr error
	for _, variant := range variants {
		if !hasUnionObjectFields(n, variant.fields) {
			continue
		}
		sub := *state
		sub.exactness = exact
		sub.unmatchedFields = 0
		sub.checkRequiredFields = true
		sub.preserveUnknownDiscriminatedUnion = false
		inner := reflect.New(t)
		if err := variant.decode(n, inner.Elem().FieldByIndex(variant.index), &sub); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if sub.exactness > bestExactness ||
			(sub.exactness == bestExactness && sub.unmatchedFields < bestUnmatched) {
			best, bestExactness = inner, sub.exactness
			bestUnmatched = sub.unmatchedFields
			if bestExactness == exact {
				break
			}
		}
	}

	if !best.IsValid() {
		return best, firstErr
	}
	state.exactness = min(state.exactness, bestExactness)
	state.unmatchedFields += bestUnmatched
	return best, nil
}

func (d *decoderBuilder) withOptionalUnionTag(t reflect.Type, key string, tagged decoderFunc) decoderFunc {
	variants := d.unionObjectVariants(t, key, nil)
	if len(variants) == 0 {
		return tagged
	}
	escapedKey := EscapeSJSONKey(key)
	return func(n gjson.Result, v reflect.Value, state *decoderState) error {
		if n.Get(escapedKey).Exists() {
			return tagged(n, v, state)
		}
		best, err := matchUnionObject(t, variants, n, state)
		if err != nil {
			return err
		}
		if !best.IsValid() {
			return tagged(n, v, state)
		}
		v.Set(best)
		return nil
	}
}

// distinctUnionFields finds one required JSON key per variant that no other
// variant declares, even as optional. For example, input_audio uses either
// audio_url or file_id. Compute the keys once when building the decoder.
func distinctUnionFields(types []reflect.Type, indices []int) map[string]int {
	counts := make(map[string]int)
	for _, typ := range types {
		for field := range typ.Fields() {
			if tag, ok := parseJSONStructTag(field); ok {
				counts[tag.name]++
			}
		}
	}
	fields := make(map[string]int, len(types))
	for i, typ := range types {
		for field := range typ.Fields() {
			tag, ok := parseJSONStructTag(field)
			if ok && tag.required && tag.name != "" && tag.name != "-" && counts[tag.name] == 1 {
				fields[EscapeSJSONKey(tag.name)] = indices[i]
				break
			}
		}
	}
	if len(fields) != len(types) {
		return nil
	}
	return fields
}

// sharedUnionConstant finds a constant field with a distinct value in every
// candidate. Ordinary string defaults are not discriminator evidence.
func sharedUnionConstant(types []reflect.Type, primary string) (string, []string) {
	for i := 0; i < types[0].NumField(); i++ {
		field := types[0].Field(i)
		name, _, ok := unionStringConstant(field)
		if !ok || name == primary {
			continue
		}
		values := make([]string, 0, len(types))
		seen := map[string]bool{}
		for _, typ := range types {
			candidate, found := typ.FieldByName(field.Name)
			if !found {
				break
			}
			key, value, ok := unionStringConstant(candidate)
			if !ok || key != name || seen[value] {
				break
			}
			seen[value] = true
			values = append(values, value)
		}
		if len(values) == len(types) {
			return name, values
		}
	}
	return "", nil
}

func unionStringConstant(field reflect.StructField) (string, string, bool) {
	tag, ok := parseJSONStructTag(field)
	value, hasDefault := tag.defaultValue.(string)
	method, hasMethod := field.Type.MethodByName("Default")
	if !ok || !hasDefault || tag.name == "" || tag.name == "-" || !hasMethod ||
		method.Type.NumIn() != 1 || method.Type.NumOut() != 1 || method.Type.Out(0) != field.Type {
		return "", "", false
	}
	return tag.name, value, true
}

// Select an inline response variant by a shared required string enum or
// a pair of constants. Leave unknown and ambiguous tags to loose decoding.
func inlineUnionSelector(t reflect.Type, fields []decoderField) func(gjson.Result) int {
	type constant struct{ key, value string }
	type selector struct {
		primary   constant
		secondary string
		variants  map[string]int
	}
	groups := map[constant][]int{}
	enumCounts := map[string]int{}
	enums := map[string]map[string]int{}
	for i, field := range fields {
		typ := t.FieldByIndex(field.idx).Type
		if typ.Kind() != reflect.Struct {
			continue
		}
		// A generated parameter used as a response variant may accept
		// several values for its tag. Its UnmarshalJSON is intentionally loose.
		for _, entry := range validationRegistry[typ] {
			tag, ok := parseJSONStructTag(entry.field)
			if !ok || !tag.required || len(entry.legalValues.strings) == 0 {
				continue
			}
			enumCounts[tag.name]++
			if enums[tag.name] == nil {
				enums[tag.name] = map[string]int{}
			}
			for _, value := range entry.legalValues.strings {
				if _, exists := enums[tag.name][value]; exists {
					enums[tag.name][value] = -1
				} else {
					enums[tag.name][value] = i
				}
			}
		}
		for j := 0; j < typ.NumField(); j++ {
			if key, value, ok := unionStringConstant(typ.Field(j)); ok {
				c := constant{key, value}
				groups[c] = append(groups[c], i)
			}
		}
	}
	var selectors []selector
	for key, variants := range enums {
		if len(fields) > 1 && enumCounts[key] == len(fields) {
			selectors = append(selectors, selector{secondary: EscapeSJSONKey(key), variants: variants})
		}
	}
	for primary, indices := range groups {
		if len(indices) < 2 {
			continue
		}
		types := make([]reflect.Type, len(indices))
		for i, index := range indices {
			types[i] = t.FieldByIndex(fields[index].idx).Type
		}
		key, values := sharedUnionConstant(types, primary.key)
		if key == "" {
			continue
		}
		s := selector{constant{EscapeSJSONKey(primary.key), primary.value}, EscapeSJSONKey(key), map[string]int{}}
		for i, value := range values {
			s.variants[value] = indices[i]
		}
		selectors = append(selectors, s)
	}
	return func(node gjson.Result) int {
		selected := -1
		for _, s := range selectors {
			if s.primary.key != "" {
				primary := node.Get(s.primary.key)
				if primary.Type != gjson.String || primary.Str != s.primary.value {
					continue
				}
			}
			secondary := node.Get(s.secondary)
			if index, ok := s.variants[secondary.Str]; ok && index >= 0 && secondary.Type == gjson.String {
				if selected >= 0 && selected != index {
					return -1
				}
				selected = index
			}
		}
		return selected
	}
}

// newUnionDecoder returns a decoderFunc that deserializes into a union using an
// algorithm roughly similar to Pydantic's [smart algorithm].
//
// Conceptually this is equivalent to choosing the best schema based on how 'exact'
// the deserialization is for each of the schemas.
//
// If there is a tie in the level of exactness, then the tie is broken
// left-to-right.
//
// [smart algorithm]: https://docs.pydantic.dev/latest/concepts/unions/#smart-mode
func (d *decoderBuilder) newUnionDecoder(t reflect.Type) decoderFunc {
	unionEntry, ok := unionRegistry[t]
	if !ok {
		panic("apijson: couldn't find union of type " + t.String() + " in union registry")
	}
	decoders := []decoderFunc{}
	for _, variant := range unionEntry.variants {
		decoder := d.typeDecoder(variant.Type)
		decoders = append(decoders, decoder)
	}
	return func(n gjson.Result, v reflect.Value, state *decoderState) error {
		// If there is a discriminator match, circumvent the exactness logic entirely
		for idx, variant := range unionEntry.variants {
			decoder := decoders[idx]
			if variant.TypeFilter != n.Type {
				continue
			}

			if len(unionEntry.discriminatorKey) != 0 {
				discriminatorValue := n.Get(EscapeSJSONKey(unionEntry.discriminatorKey)).Value()
				if discriminatorValue == variant.DiscriminatorValue {
					inner := reflect.New(variant.Type).Elem()
					err := decoder(n, inner, state)
					v.Set(inner)
					return err
				}
			}
		}

		// Set bestExactness to worse than loose
		bestExactness := loose - 1
		for idx, variant := range unionEntry.variants {
			decoder := decoders[idx]
			if variant.TypeFilter != n.Type {
				continue
			}
			sub := decoderState{strict: state.strict, exactness: exact}
			inner := reflect.New(variant.Type).Elem()
			err := decoder(n, inner, &sub)
			if err != nil {
				continue
			}
			if sub.exactness == exact {
				v.Set(inner)
				return nil
			}
			if sub.exactness > bestExactness {
				v.Set(inner)
				bestExactness = sub.exactness
			}
		}

		if bestExactness < loose {
			return errors.New("apijson: was not able to coerce type as union")
		}

		if guardStrict(state, bestExactness != exact) {
			return errors.New("apijson: was not able to coerce type as union strictly")
		}

		return nil
	}
}
