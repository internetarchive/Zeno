package config

import (
	"strings"
	"testing"
)

func TestDefaultUserAgent(t *testing.T) {
	ua := DefaultUserAgent()

	if !strings.HasPrefix(ua, "Mozilla/5.0 (compatible; archive.org_bot +http://archive.org/details/archive.org_bot) Zeno/") {
		t.Fatalf("unexpected User-Agent prefix: %q", ua)
	}
	if !strings.Contains(ua, " warc/") {
		t.Fatalf("User-Agent is missing the warc version: %q", ua)
	}
}
