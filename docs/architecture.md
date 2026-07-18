# Sentinel AI Architecture

## Overview

Sentinel AI is an AI-powered incident investigation platform that securely assists software engineers in diagnosing production incidents by orchestrating multiple data sources through the Model Context Protocol (MCP).

The platform is designed around four principles:

- Modularity
- Extensibility
- Explainability
- Security

Rather than directly connecting an LLM to production systems, Sentinel communicates with external services through MCP servers, ensuring a clear separation between reasoning and infrastructure access.

---

# High-Level Architecture

```
                           User
                             │
                             ▼
                     React Frontend
                             │
                             ▼
                      REST API (Go)
                             │
                             ▼
                     AI Orchestrator
                    /               \
                   /                 \
          MCP Client Layer      LLM Provider
                 │
        ┌────────┴─────────┐
        │                  │
        ▼                  ▼
 Metrics MCP         GitHub MCP
```

---

# Components

## Frontend

### Responsibilities

- Chat interface
- Display investigation reports
- Display investigation history
- Display execution timeline
- Collect user approval for sensitive actions (future)

---

## Backend API

### Responsibilities

- Expose REST endpoints
- Validate requests
- Forward investigation requests
- Return investigation results
- Logging

### Endpoints

| Method | Endpoint | Description |
|---------|----------|-------------|
| POST | `/investigate` | Start an investigation |
| GET | `/health` | Health check |
| GET | `/incidents` | Retrieve investigation history |

---

## AI Orchestrator

The orchestrator is the core of Sentinel.

It is responsible for:

- Understanding the user's request
- Selecting relevant MCP tools
- Executing tools
- Collecting evidence
- Correlating information
- Generating the final incident report

The orchestrator never communicates directly with external systems.

---

## MCP Client

The MCP Client provides a generic interface to every MCP server.

Its responsibilities include:

- Tool discovery
- Tool execution
- Error handling
- Standardized communication

Future implementations should allow adding new MCP servers without modifying the orchestrator.

---

## Metrics MCP

Provides operational metrics.

Current data:

- Latency
- CPU Usage
- Memory Usage
- Request Count

MVP implementation uses mock data.

Future implementation will connect to Prometheus.

---

## GitHub MCP

Provides deployment information.

Current data:

- Recent deployments
- Commits
- Pull Requests
- Authors

MVP implementation uses mock data.

Future implementation will connect to the GitHub API.

---

## LLM Provider

Responsible for:

- Reasoning
- Root cause analysis
- Report generation

The provider should remain interchangeable to support different LLMs in the future.

---

# Data Flow

```
User Question
      │
      ▼
Backend API
      │
      ▼
AI Orchestrator
      │
      ▼
Determine required tools
      │
      ▼
Metrics MCP
GitHub MCP
      │
      ▼
Collect evidence
      │
      ▼
LLM analyzes evidence
      │
      ▼
Incident Report
      │
      ▼
Frontend
```

---

# Design Principles

## Modularity

Every infrastructure system is exposed through an independent MCP server.

---

## Extensibility

New MCP servers should be integrated without modifying existing business logic.

Examples include:

- Prometheus
- Grafana
- Loki
- Kubernetes
- Jira
- Slack

---

## Explainability

Every AI conclusion should be supported by observable evidence.

The platform should never produce conclusions without referencing collected operational data.

---

## Human in the Loop

The AI may recommend actions but should never execute sensitive operations without explicit user approval.

This capability will be introduced in future versions.

---

# Future Architecture

Future releases will introduce:

- OAuth2 Authentication
- Authorization Code Flow
- Consent Management
- Audit Logging
- Kubernetes MCP
- Multi-step planning
- Autonomous remediation
