package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/internetarchive/Zeno/v2/internal/pkg/config"
)

func TestReadRemoteURLListUsesDefaultUserAgent(t *testing.T) {
	config.Set(&config.Config{})

	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		fmt.Fprintln(w, "https://example.com/")
		fmt.Fprintln(w, "")
		fmt.Fprintln(w, "# comment")
	}))
	defer srv.Close()

	urls, err := readRemoteURLList(srv.URL)
	if err != nil {
		t.Fatalf("readRemoteURLList: %v", err)
	}
	if len(urls) != 1 || urls[0] != "https://example.com/" {
		t.Fatalf("unexpected URLs: %v", urls)
	}
	if want := config.DefaultUserAgent(); gotUA != want {
		t.Fatalf("User-Agent = %q, want %q", gotUA, want)
	}
}

func TestReadRemoteURLListUsesConfiguredUserAgent(t *testing.T) {
	config.Set(&config.Config{UserAgent: "custom-agent/1.0"})

	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		fmt.Fprintln(w, "https://example.com/")
	}))
	defer srv.Close()

	if _, err := readRemoteURLList(srv.URL); err != nil {
		t.Fatalf("readRemoteURLList: %v", err)
	}
	if gotUA != "custom-agent/1.0" {
		t.Fatalf("User-Agent = %q, want the configured value", gotUA)
	}
}
