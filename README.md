# Sentinel AI

> AI-powered incident investigation platform built on the Model Context Protocol (MCP).

Sentinel AI helps engineers investigate production incidents by orchestrating MCP-enabled tools, correlating operational data, and providing explainable root cause analysis while keeping humans in control of critical actions.

---

## Motivation

Production incident investigation is often a manual and time-consuming process.

When an alert is triggered, engineers typically need to:

- inspect metrics
- analyze logs
- review recent deployments
- inspect commits
- correlate events
- determine the root cause

This process requires switching between multiple tools and relying heavily on human expertise.

Sentinel AI aims to simplify this workflow by providing a single AI-powered interface capable of gathering operational evidence, correlating information across systems, and producing actionable incident reports.

---

## Vision

Sentinel AI is **not another chatbot**.

It is an engineering platform that securely connects AI to operational infrastructure through the **Model Context Protocol (MCP)**.

The long-term objective is to build an AI assistant capable of:

- investigating production incidents
- explaining root causes
- recommending remediation actions
- requesting human approval before executing sensitive operations

---

## MVP

The first version focuses on a single use case.

**User Story**

> As an engineer, I want to ask why my service latency increased so that I can identify the root cause faster.

The MVP will:

- retrieve application metrics
- inspect recent deployments
- correlate both sources
- generate an explainable incident report

No automatic remediation is performed.

---

## Roadmap

### Phase 1 — Incident Investigation

- Metrics MCP
- GitHub MCP
- AI orchestration
- Root cause analysis

### Phase 2 — Observability

- Prometheus integration
- Grafana integration
- Loki integration
- Incident timeline

### Phase 3 — Autonomous Investigation

- Multi-step planning
- Memory
- Context-aware investigations

### Phase 4 — Secure Operations

- Consent workflow
- OAuth2 Authorization Code + PKCE
- Fine-grained authorization
- Audit logs

### Phase 5 — Autonomous Remediation

- Kubernetes integration
- Rollback recommendations
- Human approval before execution

---

## Architecture

```
                 User
                   │
                   ▼
             React Frontend
                   │
             REST API (Go)
                   │
             AI Orchestrator
                   │
              MCP Client Layer
          ┌────────┴────────┐
          │                 │
     Metrics MCP      GitHub MCP
```

Future versions will integrate additional MCP servers such as:

- Prometheus
- Grafana
- Loki
- Kubernetes
- Slack
- Jira

---

## Tech Stack

### Backend

- Go

### Frontend

- Next.js
- TypeScript

### AI

- OpenAI API
- Model Context Protocol (MCP)

### Infrastructure

- Docker
- PostgreSQL *(future)*
- Redis *(future)*
- OpenTelemetry *(future)*

---

## Guiding Principles

Sentinel AI is built around five core principles:

### Explainability

Every conclusion produced by the AI must be traceable to observable evidence.

### Human-in-the-loop

The AI may recommend actions, but critical operations always require explicit user approval.

### Extensibility

Every operational system is exposed through an MCP server, making new integrations straightforward.

### Security

AI should never receive unrestricted access to production infrastructure.

### Observability

Every investigation should itself be observable and auditable.

---

## Status

🚧 This project is currently under active development.

The first milestone focuses on building a functional AI-powered incident investigation workflow using mock operational data before integrating real observability platforms.

---

## License

MIT
