package anthropic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/togo-framework/ai"
)

func TestDefaults(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "k")
	t.Setenv("ANTHROPIC_BASE_URL", "")
	t.Setenv("ANTHROPIC_MODEL", "")
	p, err := fromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if p.endpoint != "https://api.anthropic.com/v1/messages" || p.model != "claude-3-5-sonnet-latest" {
		t.Errorf("defaults changed: %s %s", p.endpoint, p.model)
	}
}

func TestKeyIsRequired(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	if _, err := fromEnv(); err == nil {
		t.Fatal("no key must be an error")
	}
}

func TestBaseURLRules(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "k")
	for base, ok := range map[string]bool{
		"https://gateway.example.com":  true,
		"https://gateway.example.com/": true,
		"http://127.0.0.1:9999":        true,
		"http://localhost:8080":        true,
		"http://[::1]:8080":            true,
		"http://gateway.example.com":   false, // the key would travel in clear text
		"ftp://gateway.example.com":    false,
		"gateway.example.com":          false,
		"https://":                     false,
	} {
		t.Setenv("ANTHROPIC_BASE_URL", base)
		_, err := fromEnv()
		if (err == nil) != ok {
			t.Errorf("%q: err=%v want ok=%v", base, err, ok)
		}
	}
}

func TestChatUsesBaseURLAndModelFromEnv(t *testing.T) {
	var path, key, ver string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, key, ver = r.URL.Path, r.Header.Get("x-api-key"), r.Header.Get("anthropic-version")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"hi"}],"model":"m1","usage":{"input_tokens":3,"output_tokens":2}}`))
	}))
	defer srv.Close()
	t.Setenv("ANTHROPIC_API_KEY", "the-key")
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL+"/")
	t.Setenv("ANTHROPIC_MODEL", "my-model")
	p, err := fromEnv()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.Chat(context.Background(), ai.ChatRequest{Messages: []ai.Message{{Role: ai.RoleSystem, Content: "sys"}, {Role: ai.RoleUser, Content: "q"}}})
	if err != nil {
		t.Fatal(err)
	}
	if path != "/v1/messages" || key != "the-key" || ver != apiVersion || body["model"] != "my-model" || body["system"] != "sys" {
		t.Errorf("path=%s key=%s ver=%s body=%v", path, key, ver, body)
	}
	if resp.Content != "hi" || resp.Usage.TotalTokens != 5 {
		t.Errorf("resp = %+v", resp)
	}
	// a request's own model still wins over the environment
	_, _ = p.Chat(context.Background(), ai.ChatRequest{Model: "per-request", Messages: []ai.Message{{Role: ai.RoleUser, Content: "q"}}})
	if body["model"] != "per-request" {
		t.Errorf("model = %v", body["model"])
	}
}

func TestErrorDoesNotCarryTheResponseBody(t *testing.T) {
	secret := "SECRET-PROMPT-TEXT-ECHOED-BY-THE-SERVER"
	for name, tc := range map[string]struct {
		code int
		body string
		want string
	}{
		"anthropic error json": {429, `{"type":"error","error":{"type":"rate_limit_error","message":"` + secret + `"}}`, "429 Too Many Requests (rate_limit_error)"},
		"plain text":           {500, secret, "500 Internal Server Error"},
		"odd type is dropped":  {400, `{"error":{"type":"` + secret + `","message":"x"}}`, "400 Bad Request"},
		"empty":                {502, ``, "502 Bad Gateway"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.code); _, _ = w.Write([]byte(tc.body)) }))
		t.Setenv("ANTHROPIC_API_KEY", "k")
		t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
		p, _ := fromEnv()
		_, err := p.Chat(context.Background(), ai.ChatRequest{Messages: []ai.Message{{Role: ai.RoleUser, Content: "q"}}})
		srv.Close()
		if err == nil || strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want it to contain %q and not the body", name, err, tc.want)
		}
	}
}
