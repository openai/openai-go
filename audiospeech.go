// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"context"
	"net/http"
	"slices"

	"github.com/openai/openai-go/v4/internal/apijson"
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/packages/param"
)

// Turn audio into text or text into audio.
//
// AudioSpeechService contains methods and other services that help with
// interacting with the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAudioSpeechService] method instead.
type AudioSpeechService struct {
	Options []option.RequestOption
}

// NewAudioSpeechService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAudioSpeechService(opts ...option.RequestOption) (r AudioSpeechService) {
	r = AudioSpeechService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	return
}

// Generates audio from the input text.
//
// Returns the audio file content, or a stream of audio events.
//
// The `tts-1`, `tts-1-hd`, `gpt-4o-mini-tts`, `gpt-4o-mini-tts-2025-03-20`, and
// `gpt-4o-mini-tts-2025-12-15` models are deprecated and scheduled to shut down on
// January 6, 2027. These examples use the existing Speech API; for new
// integrations, migrate to `gpt-realtime-2.1-mini` through the
// [Realtime API](https://developers.openai.com/api/docs/guides/realtime). See the
// [deprecation schedule](https://developers.openai.com/api/docs/deprecations) for
// migration details.
func (r *AudioSpeechService) New(ctx context.Context, body AudioSpeechNewParams, opts ...option.RequestOption) (res *http.Response, err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithBearerAuthSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/octet-stream")}, opts...)
	path := "audio/speech"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type SpeechModel = string

const (
	// Deprecated: Announced shutdown date: 2027-01-06. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	SpeechModelTTS1 SpeechModel = "tts-1"
	// Deprecated: Announced shutdown date: 2027-01-06. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	SpeechModelTTS1HD SpeechModel = "tts-1-hd"
	// Deprecated: Announced shutdown date: 2027-01-06. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	SpeechModelGPT4oMiniTTS SpeechModel = "gpt-4o-mini-tts"
	// Deprecated: Announced shutdown date: 2027-01-06. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	SpeechModelGPT4oMiniTTS2025_12_15 SpeechModel = "gpt-4o-mini-tts-2025-12-15"
)

type AudioSpeechNewParams struct {
	// The text to generate audio for. The maximum length is 4096 characters.
	Input string `json:"input" api:"required"`
	// All Speech API models are deprecated and scheduled to shut down on January 6,
	// 2027. Use `gpt-4o-mini-tts` only for existing integrations. For new
	// integrations, use `gpt-realtime-2.1-mini` on the
	// [Realtime API](https://developers.openai.com/api/docs/guides/realtime).
	Model SpeechModel `json:"model,omitzero" api:"required"`
	// The voice to use when generating the audio. Supported built-in voices are
	// `alloy`, `ash`, `ballad`, `coral`, `echo`, `fable`, `onyx`, `nova`, `sage`,
	// `shimmer`, `verse`, `marin`, and `cedar`. You may also provide a custom voice
	// object with an `id`, for example `{ "id": "voice_1234" }`. Previews of the
	// voices are available in the
	// [Text to speech guide](https://developers.openai.com/api/docs/guides/text-to-speech#voice-options).
	// Custom voices must be created from audio samples. Voices created from text
	// prompts are supported only in Live.
	Voice AudioSpeechNewParamsVoiceUnion `json:"voice,omitzero" api:"required"`
	// Control the voice of your generated audio with additional instructions. Does not
	// work with `tts-1` or `tts-1-hd`.
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	// The speed of the generated audio. Select a value from `0.25` to `4.0`. `1.0` is
	// the default.
	Speed param.Opt[float64] `json:"speed,omitzero"`
	// The format to audio in. Supported formats are `mp3`, `opus`, `aac`, `flac`,
	// `wav`, and `pcm`.
	//
	// Any of "mp3", "opus", "aac", "flac", "wav", "pcm".
	ResponseFormat AudioSpeechNewParamsResponseFormat `json:"response_format,omitzero"`
	// The format to stream the audio in. Supported formats are `sse` and `audio`.
	// `sse` is not supported for `tts-1` or `tts-1-hd`.
	//
	// Any of "sse", "audio".
	StreamFormat AudioSpeechNewParamsStreamFormat `json:"stream_format,omitzero"`
	paramObj
}

func (r AudioSpeechNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AudioSpeechNewParams
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AudioSpeechNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudioSpeechNewParamsVoiceUnion struct {
	OfString param.Opt[string] `json:",omitzero,inline"`
	// Check if union is this variant with
	// !param.IsOmitted(union.OfAudioSpeechNewsVoiceString2)
	OfAudioSpeechNewsVoiceString2 param.Opt[string]            `json:",omitzero,inline"`
	OfAudioSpeechNewsVoiceID      *AudioSpeechNewParamsVoiceID `json:",omitzero,inline"`
	paramUnion
}

func (u AudioSpeechNewParamsVoiceUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfString, u.OfAudioSpeechNewsVoiceString2, u.OfAudioSpeechNewsVoiceID)
}
func (u *AudioSpeechNewParamsVoiceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The voice to use when generating the audio. Supported built-in voices are
// `alloy`, `ash`, `ballad`, `coral`, `echo`, `fable`, `onyx`, `nova`, `sage`,
// `shimmer`, `verse`, `marin`, and `cedar`. You may also provide a custom voice
// object with an `id`, for example `{ "id": "voice_1234" }`. Previews of the
// voices are available in the
// [Text to speech guide](https://developers.openai.com/api/docs/guides/text-to-speech#voice-options).
// Custom voices must be created from audio samples. Voices created from text
// prompts are supported only in Live.
type AudioSpeechNewParamsVoiceString2 string

const (
	AudioSpeechNewParamsVoiceString2Alloy   AudioSpeechNewParamsVoiceString2 = "alloy"
	AudioSpeechNewParamsVoiceString2Ash     AudioSpeechNewParamsVoiceString2 = "ash"
	AudioSpeechNewParamsVoiceString2Ballad  AudioSpeechNewParamsVoiceString2 = "ballad"
	AudioSpeechNewParamsVoiceString2Coral   AudioSpeechNewParamsVoiceString2 = "coral"
	AudioSpeechNewParamsVoiceString2Echo    AudioSpeechNewParamsVoiceString2 = "echo"
	AudioSpeechNewParamsVoiceString2Sage    AudioSpeechNewParamsVoiceString2 = "sage"
	AudioSpeechNewParamsVoiceString2Shimmer AudioSpeechNewParamsVoiceString2 = "shimmer"
	AudioSpeechNewParamsVoiceString2Verse   AudioSpeechNewParamsVoiceString2 = "verse"
	AudioSpeechNewParamsVoiceString2Marin   AudioSpeechNewParamsVoiceString2 = "marin"
	AudioSpeechNewParamsVoiceString2Cedar   AudioSpeechNewParamsVoiceString2 = "cedar"
	AudioSpeechNewParamsVoiceString2Fable   AudioSpeechNewParamsVoiceString2 = "fable"
	AudioSpeechNewParamsVoiceString2Onyx    AudioSpeechNewParamsVoiceString2 = "onyx"
	AudioSpeechNewParamsVoiceString2Nova    AudioSpeechNewParamsVoiceString2 = "nova"
)

// Custom voice reference.
//
// The property ID is required.
type AudioSpeechNewParamsVoiceID struct {
	// The custom voice ID, e.g. `voice_1234`.
	ID string `json:"id" api:"required"`
	paramObj
}

func (r AudioSpeechNewParamsVoiceID) MarshalJSON() (data []byte, err error) {
	type shadow AudioSpeechNewParamsVoiceID
	return param.MarshalObject(r.paramObj, (*shadow)(&r))
}
func (r *AudioSpeechNewParamsVoiceID) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The format to audio in. Supported formats are `mp3`, `opus`, `aac`, `flac`,
// `wav`, and `pcm`.
type AudioSpeechNewParamsResponseFormat string

const (
	AudioSpeechNewParamsResponseFormatMP3  AudioSpeechNewParamsResponseFormat = "mp3"
	AudioSpeechNewParamsResponseFormatOpus AudioSpeechNewParamsResponseFormat = "opus"
	AudioSpeechNewParamsResponseFormatAAC  AudioSpeechNewParamsResponseFormat = "aac"
	AudioSpeechNewParamsResponseFormatFLAC AudioSpeechNewParamsResponseFormat = "flac"
	AudioSpeechNewParamsResponseFormatWAV  AudioSpeechNewParamsResponseFormat = "wav"
	AudioSpeechNewParamsResponseFormatPCM  AudioSpeechNewParamsResponseFormat = "pcm"
)

// The format to stream the audio in. Supported formats are `sse` and `audio`.
// `sse` is not supported for `tts-1` or `tts-1-hd`.
type AudioSpeechNewParamsStreamFormat string

const (
	AudioSpeechNewParamsStreamFormatSSE   AudioSpeechNewParamsStreamFormat = "sse"
	AudioSpeechNewParamsStreamFormatAudio AudioSpeechNewParamsStreamFormat = "audio"
)
