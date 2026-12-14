package ssestream

import (
	"io"
	"net/http"
	"sync"
	"testing"
	"time"
)

func registryDecoder(contentType string) Decoder {
	return NewDecoder(&http.Response{
		Header: http.Header{"Content-Type": {contentType}},
		Body:   http.NoBody,
	})
}

func TestDecoderRegistryConcurrentAccess(t *testing.T) {
	const bare = "application/x-registry-concurrent"
	const exact = bare + "; profile=v1"
	fallback, specific := &testDecoder{}, &testDecoder{}
	register := func() {
		RegisterDecoder(bare, func(io.ReadCloser) Decoder { return fallback })
		RegisterDecoder(exact, func(io.ReadCloser) Decoder { return specific })
	}
	register()
	defer delete(decoderTypes, bare)
	defer delete(decoderTypes, exact)

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100 {
				register()
				if registryDecoder(exact) != specific {
					t.Error("expected parameter-specific decoder")
					return
				}
				if registryDecoder(bare+"; profile=v2") != fallback {
					t.Error("expected bare media type decoder")
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestDecoderFactoryCanRegisterAndLookUpDecoder(t *testing.T) {
	const parent = "application/x-registry-parent"
	const child = "application/x-registry-child"
	want := &testDecoder{}
	RegisterDecoder(parent, func(io.ReadCloser) Decoder {
		RegisterDecoder(child, func(io.ReadCloser) Decoder { return want })
		return registryDecoder(child)
	})
	done := make(chan Decoder, 1)
	go func() { done <- registryDecoder(parent + "; charset=utf-8") }()
	select {
	case got := <-done:
		delete(decoderTypes, parent)
		delete(decoderTypes, child)
		if got != want {
			t.Fatal("expected nested decoder")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("decoder factory blocked during registration or lookup")
	}
}
