# 🔍 LogSherlock

> **"Sherlock Holmes for your logs."**

![Go Version](https://img.shields.io/github/go-mod/go-version/meghal86/logsherlock)
![Release](https://img.shields.io/github/v/release/meghal86/logsherlock)
![License](https://img.shields.io/github/license/meghal86/logsherlock)

**LogSherlock** is a polished, AI-powered CLI tool designed for SREs and developers to investigate incidents directly from the terminal. It reads your logs, applies heuristic analysis, and uses LLMs (like GPT-4o) to generate a **detective-style investigation report**.

## ✨ Features

- **AI Investigation**: Generates root cause hypotheses, timelines, and action items.
- **Privacy First**: Built-in redaction for API keys, emails, and JWTs.
- **Instant Triage**: Fast, local-only analysis of error rates and patterns (No AI required).
- **Flexible Input**: Works with files or stdin (`cat app.log | logsherlock analyze -`).
- **Vendor Neutral**: Compatible with OpenAI-API compliant providers (OpenAI, LocalAI, etc.).

## 🚀 Quick Start

### Installation

```bash
go install github.com/meghal86/logsherlock@latest
```

### Setup

```bash
# Initialize config (optional)
logsherlock config init

# Set your API Key (required for AI features)
export LOGSHERLOCK_API_KEY=sk-...
```

### Usage

**1. Fast Triage (No AI)**
Get a quick snapshot of error rates and critical events.
```bash
logsherlock triage app.log
```

**2. Deep Investigation (AI)**
Analyze the last 1000 lines of logs for root cause analysis.
```bash
logsherlock analyze app.log
```

**3. Pipe from other tools**
```bash
kubectl logs -l app=payment --tail=500 | logsherlock analyze -
```

**4. Demo**
See it in action with bundled sample logs:
```bash
logsherlock demo
```

## 🛠 Configuration

Config is loaded from flags > env > `~/.logsherlock/config.yaml`.

| Flag | Env Var | Config Key | Default |
|------|---------|------------|---------|
| `--config` | - | - | `~/.logsherlock/config.yaml` |
| `--model` | `LOGSHERLOCK_MODEL` | `model` | `gpt-4o-mini` |
| `--max-lines` | `LOGSHERLOCK_MAX_LINES` | `max_lines` | `1000` |
| `--redact` | - | `redact` | `true` |

View effective config:
```bash
logsherlock config show
```

## 🔒 Privacy & Redaction

By default, `analyze` enables redaction. It scrubs:
- Emails
- JWTs / Bearer Tokens
- Common API Key patterns (AWS, generic `api_key`)

Disable with `--redact=false` if investigating non-sensitive logs or if redaction is interfering with debugging.

## 🤝 Contributing

Contributions are welcome! Please open an issue or PR.

1. Fork the repo
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

MIT
