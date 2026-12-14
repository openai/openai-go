// Upload and index files, then delete the example store and uploads.
//
// Usage (from this directory; requires Go 1.26 or later):
// Set OPENAI_API_KEY; use non-sensitive input documents.
//
//	go run . -- /absolute/path/to/catalog.txt
//
// See README.md for setup, expected output, and live tests.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/openai/openai-go/examples/internal/errutil"
	"github.com/openai/openai-go/v4"
)

var errUsage = errors.New("no input files")

func main() {
	if err := run(); err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprintln(os.Stderr, "usage: go run . -- <file1> [file2 ...]")
			os.Exit(2)
		}
		panic(errutil.Message(err))
	}
}

func run() (err error) {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return errUsage
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	client := openai.NewClient()
	var fileIDs []string
	var storeID string
	// Own each upload explicitly so even a partial failure can be cleaned up.
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), time.Minute)
		defer cleanupCancel()
		if storeID != "" {
			_, cleanupErr := client.VectorStores.Delete(cleanupCtx, storeID)
			err = errors.Join(err, cleanupErr)
		}
		for _, id := range fileIDs {
			_, cleanupErr := client.Files.Delete(cleanupCtx, id)
			err = errors.Join(err, cleanupErr)
		}
		if err == nil {
			fmt.Println("Deleted vector store and uploaded files")
		}
	}()
	for _, path := range args {
		file, openErr := os.Open(path)
		if openErr != nil {
			return openErr
		}
		uploaded, uploadErr := client.Files.New(ctx, openai.FileNewParams{File: file, Purpose: openai.FilePurposeAssistants})
		closeErr := file.Close()
		if uploadErr != nil {
			return uploadErr
		}
		fileIDs = append(fileIDs, uploaded.ID)
		if closeErr != nil {
			return closeErr
		}
	}
	store, err := client.VectorStores.New(ctx, openai.VectorStoreNewParams{
		Name: openai.String("Go SDK example"), ExpiresAfter: openai.VectorStoreNewParamsExpiresAfter{Days: 1},
	})
	if err != nil {
		return err
	}
	storeID = store.ID
	batch, err := client.VectorStores.FileBatches.NewAndPoll(ctx, storeID, openai.VectorStoreFileBatchNewParams{FileIDs: fileIDs}, 0)
	if err != nil {
		return err
	}
	if batch.Status != "completed" || batch.FileCounts.Failed != 0 || batch.FileCounts.Completed != int64(len(fileIDs)) {
		return errors.New("file batch did not successfully index every file")
	}
	fmt.Printf("Indexed %d files\n", batch.FileCounts.Completed)
	cursor := client.VectorStores.FileBatches.ListFilesAutoPaging(ctx, storeID, batch.ID, openai.VectorStoreFileBatchListFilesParams{})
	count := 0
	for cursor.Next() {
		if cursor.Current().Status != "completed" {
			return errors.New("file is not indexed")
		}
		count++
	}
	if err := cursor.Err(); err != nil {
		return err
	}
	if count != len(fileIDs) {
		return errors.New("indexed file listing is incomplete")
	}
	fmt.Printf("Listed %d indexed files\n", count)
	return nil
}
