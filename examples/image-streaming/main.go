// Stream partial and completed PNG images to the current directory.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set OPENAI_API_KEY with image model access. Overwrites final_image.png and partial_*.png.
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
	"path/filepath"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v4"
)

func main() {
	client := openai.NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	fmt.Println("Starting image streaming example...")

	stream := client.Images.GenerateStreaming(ctx, openai.ImageGenerateParams{
		Model:         openai.ImageModel("gpt-image-2.6-flare"),
		Prompt:        "A cute baby sea otter",
		N:             openai.Int(1),
		Size:          openai.ImageGenerateParamsSize1024x1024,
		PartialImages: openai.Int(3),
	})
	defer func() { _ = stream.Close() }()

	for stream.Next() {
		event := stream.Current()

		switch variant := event.AsAny().(type) {
		case openai.ImageGenPartialImageEvent:
			fmt.Printf("  Partial image %d/3 received\n", variant.PartialImageIndex+1)
			fmt.Printf("   Size: %d characters (base64)\n", len(variant.B64JSON))

			// Save partial image to file
			filename := fmt.Sprintf("partial_%d.png", variant.PartialImageIndex+1)
			if err := saveBase64Image(variant.B64JSON, filename); err != nil {
				panic(errutil.Message(err))
			}
			absPath, _ := filepath.Abs(filename)
			fmt.Printf("   💾 Saved to: %s\n", absPath)
		case openai.ImageGenCompletedEvent:
			fmt.Printf("\n✅ Final image completed!\n")
			fmt.Printf("   Size: %d characters (base64)\n", len(variant.B64JSON))

			// Save final image to file
			filename := "final_image.png"
			if err := saveBase64Image(variant.B64JSON, filename); err != nil {
				panic(errutil.Message(err))
			}
			absPath, _ := filepath.Abs(filename)
			fmt.Printf("   💾 Saved to: %s\n", absPath)

		default:
			fmt.Println("Received unknown event type")
		}
	}

	if err := stream.Err(); err != nil {
		panic(errutil.Message(err))
	}
}

func saveBase64Image(b64Data, filename string) error {
	imageData, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return fmt.Errorf("failed to decode base64: %w", err)
	}

	if err := os.WriteFile(filename, imageData, 0600); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
