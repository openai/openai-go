// File generated from our OpenAPI spec by Castiron. See CONTRIBUTING.md for details.

package openai

import (
	"github.com/openai/openai-go/v4/internal/requestconfig"
	"github.com/openai/openai-go/v4/option"
)

// AudioService contains methods and other services that help with interacting with
// the openai API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAudioService] method instead.
type AudioService struct {
	Options []option.RequestOption
	// Turn audio into text or text into audio.
	Transcriptions AudioTranscriptionService
	// Turn audio into text or text into audio.
	Translations AudioTranslationService
	// Turn audio into text or text into audio.
	Speech AudioSpeechService
	// Turn audio into text or text into audio.
	Voices AudioVoiceService
	// Turn audio into text or text into audio.
	VoiceConsents AudioVoiceConsentService
}

// NewAudioService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAudioService(opts ...option.RequestOption) (r AudioService) {
	r = AudioService{}
	r.Options = requestconfig.InheritedOptions(opts...)
	r.Transcriptions = NewAudioTranscriptionService(opts...)
	r.Translations = NewAudioTranslationService(opts...)
	r.Speech = NewAudioSpeechService(opts...)
	r.Voices = NewAudioVoiceService(opts...)
	r.VoiceConsents = NewAudioVoiceConsentService(opts...)
	return
}

type AudioModel = string

const (
	// Deprecated: Announced shutdown date: 2027-02-26. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	AudioModelWhisper1      AudioModel = "whisper-1"
	AudioModelGPTTranscribe AudioModel = "gpt-transcribe"
	// Deprecated: Announced shutdown date: 2027-02-26. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	AudioModelGPT4oTranscribe AudioModel = "gpt-4o-transcribe"
	// Deprecated: Announced shutdown date: 2027-02-26. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	AudioModelGPT4oMiniTranscribe AudioModel = "gpt-4o-mini-transcribe"
	// Deprecated: Announced shutdown date: 2027-02-26. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	AudioModelGPT4oMiniTranscribe2025_12_15 AudioModel = "gpt-4o-mini-transcribe-2025-12-15"
	// Deprecated: Announced shutdown date: 2027-02-26. See
	// https://developers.openai.com/api/docs/deprecations for details and recommended
	// replacements.
	AudioModelGPT4oTranscribeDiarize AudioModel = "gpt-4o-transcribe-diarize"
)

// Use `json` with `gpt-transcribe`. This model does not support `verbose_json` or
// `diarized_json`. Legacy `whisper-1` also supports `text`, `srt`, `verbose_json`
// and `vtt`. The legacy `gpt-4o-transcribe` and `gpt-4o-mini-transcribe` models
// support `json`. For `gpt-4o-transcribe-diarize`, use `json`, `text`, or
// `diarized_json`. Only `diarized_json` returns speaker annotations.
type AudioResponseFormat string

const (
	AudioResponseFormatJSON         AudioResponseFormat = "json"
	AudioResponseFormatText         AudioResponseFormat = "text"
	AudioResponseFormatSRT          AudioResponseFormat = "srt"
	AudioResponseFormatVerboseJSON  AudioResponseFormat = "verbose_json"
	AudioResponseFormatVTT          AudioResponseFormat = "vtt"
	AudioResponseFormatDiarizedJSON AudioResponseFormat = "diarized_json"
)
