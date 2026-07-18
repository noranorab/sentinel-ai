# Sentinel AI MVP

## Objective

Build an AI-powered incident investigation platform capable of explaining why an application's latency increased by correlating operational metrics and deployment information.

The MVP intentionally focuses on a single investigation workflow.

---

# User Story

> As a software engineer, I want to ask why my application's latency increased so that I can quickly identify the root cause.

---

# Scope

The MVP investigates incidents only.

No automatic remediation is performed.

---

# User Workflow

```
User asks:

"Why is Checkout latency increasing?"

            │
            ▼

Sentinel receives request

            │
            ▼

Retrieve metrics

            │
            ▼

Retrieve deployments

            │
            ▼

Correlate both sources

            │
            ▼

Generate incident report

            │
            ▼

Return explanation
```

---

# Functional Requirements

## FR-1

The user can submit a natural language question.

Example:

```
Why is Checkout latency increasing?
```

---

## FR-2

Sentinel retrieves operational metrics.

Available metrics:

- Latency
- CPU Usage
- Memory Usage

---

## FR-3

Sentinel retrieves deployment information.

Available information:

- Deployment timestamp
- Commit SHA
- Author
- Pull Request

---

## FR-4

Sentinel correlates both data sources.

Example:

```
Deployment

↓

Latency spike

↓

Memory increase

↓

Likely root cause
```

---

## FR-5

Sentinel generates an explainable incident report.

Example output:

```
Investigation Summary

Latency increased approximately two minutes after deployment #84.

The deployment introduced commit 6d4af2 authored by Alice.

Memory usage increased by 28% immediately after deployment.

This deployment is the most likely root cause of the observed latency increase.
```

---

# Non-Functional Requirements

The MVP should satisfy the following properties:

- Modular architecture
- Easily extensible
- Testable
- Explainable
- Secure by design
- Response time below 10 seconds

---

# Mock Data

The MVP will use mocked operational data.

No production integrations are required.

This allows validating the platform architecture before integrating real systems.

---

# Out of Scope

The following features are intentionally excluded from the MVP:

- Authentication
- Authorization
- Consent Workflow
- Kubernetes
- Prometheus
- Grafana
- Loki
- Slack
- Incident Memory
- Autonomous Remediation
- Multi-Agent Systems

---

# Success Criteria

The MVP is considered successful if a user can:

1. Ask a production-related question.
2. Trigger an investigation.
3. Retrieve operational evidence.
4. Receive an explainable incident report.

---

# Next Steps

After the MVP, Sentinel will evolve with:

- Real Prometheus integration
- GitHub API integration
- Incident timelines
- OpenTelemetry tracing
- OAuth2 Authentication
- Consent management
- Fine-grained authorization
- Kubernetes MCP
- Secure AI actions
