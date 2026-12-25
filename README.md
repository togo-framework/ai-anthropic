<!-- togo-header -->
<div align="center">
  <picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/togo-mark-dark.svg" /><img src=".github/assets/togo-mark.svg" alt="ToGO" height="64" /></picture>
  <h1>togo-framework/ai-anthropic</h1>
  <p>
    <a href="https://to-go.dev/marketplace"><img src="https://img.shields.io/badge/marketplace-to--go.dev-1F8A99" alt="marketplace" /></a>
    <a href="https://pkg.go.dev/github.com/togo-framework/ai-anthropic"><img src="https://pkg.go.dev/badge/github.com/togo-framework/ai-anthropic.svg" alt="pkg.go.dev" /></a>
    <img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT" />
  </p>
  <p><strong>Part of the <a href="https://to-go.dev">togo</a> framework.</strong></p>
</div>

## Install

```bash
togo install togo-framework/ai-anthropic
```

<!-- /togo-header -->

# ai-anthropic

Anthropic (Claude) driver for the togo `ai` plugin, using the Messages API.

```bash
togo install togo-framework/ai-anthropic
```

Set `AI_DRIVER=anthropic` and `ANTHROPIC_API_KEY=...`. Token usage is reported via `ai.Usage`.

| Variable | Default | Meaning |
|---|---|---|
| `ANTHROPIC_API_KEY` | (required) | sent as `x-api-key` |
| `ANTHROPIC_BASE_URL` | `https://api.anthropic.com` | a gateway, proxy or local fake server; must be `https` (plain `http` only for localhost, because the key is sent to this address) |
| `ANTHROPIC_MODEL` | `claude-3-5-sonnet-latest` | default model; a request's own `Model` wins |

Errors carry the HTTP status and, when Anthropic's error JSON has one, its short error type (e.g. `rate_limit_error`). They never include the response body. (Anthropic has no embeddings API — use `ai-openai` for `Embed`.)

MIT © ToGO

<!-- togo-sponsors -->
---

<div align="center">
  <h3>Premium sponsors</h3>
  <p>
    <a href="https://id8media.com"><strong>ID8 Media</strong></a> &nbsp;·&nbsp;
    <a href="https://one-studio.co"><strong>One Studio</strong></a>
  </p>
  <p><sub>Support togo — <a href="https://github.com/sponsors/fadymondy">become a sponsor</a>.</sub></p>
</div>
<!-- /togo-sponsors -->
