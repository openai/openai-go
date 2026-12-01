// Transcribe a recording with the Audio API.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set OPENAI_API_KEY.
//
//	go run . /absolute/path/to/speech.wav
//
// See README.md for setup, expected output, and live tests.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v3"
)

func main() {
	client := openai.NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if len(os.Args) != 2 {
		panic("usage: go run . <audio-file>")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		panic(errutil.Message(err))
	}

	defer func() { _ = file.Close() }()

	transcription, err := client.Audio.Transcriptions.New(ctx, openai.AudioTranscriptionNewParams{
		Model: openai.AudioModelGPTTranscribe,
		File:  file,
	})
	if err != nil {
		panic(errutil.Message(err))
	}

	fmt.Println(transcription.Text)
}
