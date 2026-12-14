package pagination

import (
	"strconv"
	"strings"
	"testing"
)

func TestTokenHistoryBound(t *testing.T) {
	var history tokenHistory
	for i := 0; i < 10000; i++ {
		if !history.remember(strconv.Itoa(i)) {
			t.Fatalf("unexpected repeat at %d", i)
		}
	}
	if len(history.recent) > 128 || history.remember("9872") {
		t.Fatal("expected a bounded history detecting the oldest token in the window")
	}
}

func TestTokenHistoryLongCycle(t *testing.T) {
	var history tokenHistory
	for i := 0; i < 1024; i++ {
		if !history.remember(strconv.Itoa(i % 257)) {
			if i < 257 {
				t.Fatal("repeat detected before cycle began")
			}
			return
		}
	}
	t.Fatal("cycle longer than recent history went undetected")
}

func TestTokenHistoryLargeCursors(t *testing.T) {
	var history tokenHistory
	prefix := strings.Repeat("x", 64*1024)
	for i := 0; i < 256; i++ {
		if !history.remember(prefix + strconv.Itoa(i)) {
			t.Fatalf("unexpected repeat at %d", i)
		}
	}
	if history.remember(prefix + "128") {
		t.Fatal("expected repeat of oldest retained cursor")
	}
	if len(history.recent) != 128 || len(history.checkpoint) != 32 {
		t.Fatal("unexpected history size")
	}
	for _, digest := range history.recent {
		if len(digest) != 32 {
			t.Fatal("expected fixed-size cursor digests")
		}
	}
}
