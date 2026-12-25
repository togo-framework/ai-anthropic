// Package anthropic is an Anthropic (Claude) driver for togo ai using the Messages API.
// Blank-import it and set AI_DRIVER=anthropic + ANTHROPIC_API_KEY.
package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/togo-framework/ai"
	"github.com/togo-framework/togo"
)

const (
	defaultBaseURL = "https://api.anthropic.com"
	messagesPath   = "/v1/messages"
	apiVersion     = "2023-06-01"
	defaultModel   = "claude-3-5-sonnet-latest"
)

func init() {
	ai.RegisterDriver("anthropic", func(k *togo.Kernel) (ai.Provider, error) { return fromEnv() })
}

// fromEnv builds the provider from the environment:
//
//	ANTHROPIC_API_KEY   required
//	ANTHROPIC_BASE_URL  optional, default https://api.anthropic.com (a proxy, a gateway, or a local fake server in tests).
//	                    The API key is sent to this address, so it must be https; plain http is accepted only for a loopback host.
//	ANTHROPIC_MODEL     optional, default claude-3-5-sonnet-latest; a request's own Model still wins.
func fromEnv() (*provider, error) {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		return nil, errors.New("ai-anthropic: ANTHROPIC_API_KEY not set")
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("ANTHROPIC_BASE_URL")), "/")
	if base == "" {
		base = defaultBaseURL
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return nil, errors.New("ai-anthropic: ANTHROPIC_BASE_URL is not a valid URL")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isLoopback(u.Hostname())) {
		return nil, errors.New("ai-anthropic: ANTHROPIC_BASE_URL must be https (http only for localhost)")
	}
	model := strings.TrimSpace(os.Getenv("ANTHROPIC_MODEL"))
	if model == "" {
		model = defaultModel
	}
	return &provider{key: key, model: model, endpoint: base + messagesPath, client: &http.Client{Timeout: 120 * time.Second}}, nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type provider struct {
	key, model, endpoint string
	client               *http.Client
}

func (p *provider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	model := req.Model
	if model == "" {
		model = p.model
	}
	maxTok := req.MaxTokens
	if maxTok == 0 {
		maxTok = 1024
	}
	var system string
	var msgs []map[string]string
	for _, m := range req.Messages {
		if m.Role == ai.RoleSystem || m.Role == "system" {
			system += m.Content + "\n"
			continue
		}
		msgs = append(msgs, map[string]string{"role": m.Role, "content": m.Content})
	}
	body := map[string]any{"model": model, "max_tokens": maxTok, "messages": msgs}
	if strings.TrimSpace(system) != "" {
		body["system"] = strings.TrimSpace(system)
	}
	if req.Temperature != 0 {
		body["temperature"] = req.Temperature
	}
	buf, _ := json.Marshal(body)
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(buf))
	if err != nil {
		return ai.ChatResponse{}, err
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("x-api-key", p.key)
	r.Header.Set("anthropic-version", apiVersion)
	resp, err := p.client.Do(r)
	if err != nil {
		return ai.ChatResponse{}, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return ai.ChatResponse{}, statusError(resp.Status, data)
	}
	var out struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Model string `json:"model"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return ai.ChatResponse{}, err
	}
	var sb strings.Builder
	for _, c := range out.Content {
		if c.Type == "text" {
			sb.WriteString(c.Text)
		}
	}
	return ai.ChatResponse{
		Content: sb.String(),
		Model:   out.Model,
		Usage:   ai.Usage{PromptTokens: out.Usage.InputTokens, CompletionTokens: out.Usage.OutputTokens, TotalTokens: out.Usage.InputTokens + out.Usage.OutputTokens},
	}, nil
}

// statusError reports the HTTP status and, when the body is Anthropic's error JSON, its short error type
// (for example "rate_limit_error"). It never includes the body text: the body can echo the request, and the
// error ends up in logs and in HTTP responses of the host application.
func statusError(status string, body []byte) error {
	var e struct {
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && validErrType(e.Error.Type) {
		return fmt.Errorf("ai-anthropic: %s (%s)", status, e.Error.Type)
	}
	return fmt.Errorf("ai-anthropic: %s", status)
}

// validErrType accepts only a short snake_case word, so nothing free-form passes through.
func validErrType(t string) bool {
	if t == "" || len(t) > 40 {
		return false
	}
	for _, r := range t {
		if (r < 'a' || r > 'z') && r != '_' {
			return false
		}
	}
	return true
}

func (p *provider) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error) {
	return ai.EmbedResponse{}, errors.New("ai-anthropic: Anthropic has no embeddings API — use ai-openai (or ai-voyage) for embeddings")
}
