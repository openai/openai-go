// Generate a PNG image in the current directory.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set OPENAI_API_KEY with image model access. Overwrites image.png.
//
//	go run .
//
// See README.md for setup, expected output, and live tests.
package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v4"
)

func main() {
	client := openai.NewClient()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	prompt := "A cute robot in a forest of trees."

	fmt.Print("> ")
	fmt.Println(prompt)
	fmt.Println()

	// GPT image models return base64-encoded image data.
	image, err := client.Images.Generate(ctx, openai.ImageGenerateParams{
		Prompt: prompt,
		Model:  openai.ImageModel("gpt-image-2.6-flare"),
		N:      openai.Int(1),
	})
	if err != nil {
		panic(errutil.Message(err))
	}
	if len(image.Data) != 1 || image.Data[0].B64JSON == "" {
		panic("expected one nonempty image")
	}
	fmt.Println("Image Base64 Length:")
	fmt.Println(len(image.Data[0].B64JSON))
	fmt.Println()

	imageBytes, err := base64.StdEncoding.DecodeString(image.Data[0].B64JSON)
	if err != nil {
		panic(errutil.Message(err))
	}

	dest := "./image.png"
	fmt.Println("Writing image to " + dest)
	err = os.WriteFile(dest, imageBytes, 0600)
	if err != nil {
		panic(errutil.Message(err))
	}
}
