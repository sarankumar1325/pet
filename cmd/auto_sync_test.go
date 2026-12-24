package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knqyf263/pet/config"
)

func TestNew_AutoSyncToGitLab(t *testing.T) {
	uploaded := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/snippets/1"):
			fmt.Fprint(w, `{"id": 1, "file_name": "pet-snippet.toml", "updated_at": "2020-01-01T00:00:00Z"}`)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/snippets/1/raw"):
			fmt.Fprint(w, "old content")
		case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/snippets/1"):
			var body struct {
				Content string `json:"content"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("Failed to decode the uploaded snippet: %v", err)
			}
			uploaded <- body.Content
			fmt.Fprint(w, `{"id": 1}`)
		default:
			fmt.Fprint(w, `{}`)
		}
	}))
	defer server.Close()

	snippetFile := filepath.Join(t.TempDir(), "snippet.toml")
	if err := os.WriteFile(snippetFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	previous := config.Conf
	defer func() { config.Conf = previous }()
	config.Conf = config.Config{
		General: config.GeneralConfig{SnippetFile: snippetFile, Backend: "gitlab"},
		GitLab: config.GitLabConfig{
			FileName:    "pet-snippet.toml",
			AccessToken: "token",
			Url:         server.URL,
			ID:          "1",
			AutoSync:    true,
		},
	}

	var out bytes.Buffer
	in := &MockReadCloser{strings.NewReader("a description\n")}
	if err := _new(in, &out, []string{"echo synced"}); err != nil {
		t.Fatalf("Failed to create new snippet: %v", err)
	}

	select {
	case content := <-uploaded:
		if !strings.Contains(content, "echo synced") {
			t.Errorf("Uploaded snippets do not contain the new command: %q", content)
		}
	default:
		t.Error("New snippet was not uploaded to GitLab")
	}
}
