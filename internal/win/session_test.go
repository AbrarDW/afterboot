package win

import (
	"testing"
	"time"
)

func TestCurrentSession(t *testing.T) {
	s := CurrentSession()
	at := time.Unix(0, int64(s))
	t.Logf("signed in at %v", at)
	if s == 0 || at.After(time.Now()) || time.Since(at) > 365*24*time.Hour {
		t.Errorf("implausible sign-in time %v", at)
	}
	if CurrentSession() != s {
		t.Error("the value changed between calls")
	}
}
