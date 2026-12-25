package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibraryRoundTrip(t *testing.T) {
	l, err := openLibrary(filepath.Join(t.TempDir(), "prompts.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.db.Close()
	body := "Write a Go program.\nPreserve whitespace.\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "Bearer test" {
			t.Error("unexpected request")
		}
		var request struct{ Messages []struct{ Content string } }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		answer := `{"title":"Go program","category":"Coding","tags":["go"]}`
		if len(request.Messages) > 1 && strings.Contains(request.Messages[0].Content, "IDs of saved prompts") {
			answer = `{"ids":[1,1,999]}`
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
	}))
	defer server.Close()
	a := Agent{server.URL, "test", "test"}
	p, err := a.classify(body, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = l.save(p); err != nil {
		t.Fatal(err)
	}
	all, err := l.all()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].Body != body || all[0].Category != "Coding" {
		t.Fatalf("unexpected saved prompts: %#v", all)
	}
	found, err := a.search("Go", all)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].Body != body {
		t.Fatalf("unexpected results: %#v", found)
	}
}

func TestLoadAgentReadsOwnConfig(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, ".config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", config)
	for _, name := range []string{"LAZYPROMPTDB_ENV", "OPENAI_API_KEY", "OPENAI_MODEL", "OPENAI_BASE_URL"} {
		t.Setenv(name, "")
	}
	if a := loadAgent(); a.key != "" {
		t.Fatal("found a key without a config file")
	}
	path := envPath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("OPENAI_API_KEY=own-key\nOPENAI_MODEL=\"own-model\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if a := loadAgent(); a.key != "own-key" || a.model != "own-model" {
		t.Fatalf("unexpected agent: model %q", a.model)
	}
}
