package win

import "testing"

func TestTitleID(t *testing.T) {
	// The first 8 bytes of SHA-256("abc"), from the published test vectors.
	if got := titleID("abc"); got != "ba7816bf8f01cfea" {
		t.Errorf("got %q", got)
	}
	if titleID("") == titleID("abc") {
		t.Error("different titles share a fingerprint")
	}
}
