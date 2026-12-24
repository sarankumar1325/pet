package sync

import (
	"testing"

	"github.com/knqyf263/pet/config"
)

func TestAutoSyncEnabled(t *testing.T) {
	previous := config.Conf
	defer func() { config.Conf = previous }()

	gist := config.Config{Gist: config.GistConfig{AutoSync: true}}
	ghe := config.Config{GHEGist: config.GHEGistConfig{AutoSync: true}}
	gitlab := config.Config{GitLab: config.GitLabConfig{AutoSync: true}}

	tests := []struct {
		name    string
		conf    config.Config
		backend string
		want    bool
	}{
		{"nothing set", config.Config{}, "gist", false},
		{"gist", gist, "gist", true},
		{"gist is the default backend", gist, "", true},
		{"ghe", ghe, "ghe", true},
		{"gitlab", gitlab, "gitlab", true},
		{"gist setting applies to ghe", gist, "ghe", true},
		{"gist setting applies to gitlab", gist, "gitlab", true},
		{"ghe setting is ignored for gist", ghe, "gist", false},
		{"gitlab setting is ignored for gist", gitlab, "gist", false},
		{"gitlab setting is ignored for ghe", gitlab, "ghe", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config.Conf = tt.conf
			config.Conf.General.Backend = tt.backend
			if got := AutoSyncEnabled(); got != tt.want {
				t.Errorf("AutoSyncEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}
