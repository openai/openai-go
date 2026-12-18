package live

import (
	"encoding/json"
	"fmt"

	"github.com/tidwall/gjson"
)

// SpeechEagerness returns the speech eagerness resolved at startup. Older
// snapshots may omit this field. An omitted or null value returns nil.
// Use RawJSON to save the original snapshot with this setting.
func (s SessionResource) SpeechEagerness() (*SpeechEagerness, error) {
	return snapshotField[SpeechEagerness](s.RawJSON(), "speech_eagerness")
}

// IncludeInputAudio reports whether delegated requests include audio from the
// latest user turn. An omitted or null value returns nil. RawJSON and ToParam
// preserve the original setting.
func (r ResponsesDelegationConfig) IncludeInputAudio() (*bool, error) {
	return snapshotField[bool](r.RawJSON(), "include_input_audio")
}

func snapshotField[T any](snapshot, name string) (*T, error) {
	// ExtraFields may retain an earlier value if the caller reuses the response.
	raw := gjson.Get(snapshot, name).Raw
	if raw == "" {
		return nil, nil
	}
	var value *T
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil, fmt.Errorf("decode Live %s: %w", name, err)
	}
	return value, nil
}
