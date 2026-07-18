# Contributing to Sentinel AI

Thank you for your interest in contributing to Sentinel AI!

Sentinel AI is an AI-powered incident investigation platform built around the Model Context Protocol (MCP). The goal of the project is to build secure, explainable, and extensible AI systems for production incident response.

---

## Development Workflow

The project follows a Git Flow-inspired workflow.

### Branches

- `main` → Stable releases
- `develop` → Integration branch
- `feature/<feature-name>` → New features
- `fix/<issue>` → Bug fixes

---

## Commit Convention

We follow Conventional Commits.

Examples:

```
feat(metrics): implement mock metrics server

feat(orchestrator): add investigation workflow

fix(api): validate empty requests

docs: improve architecture documentation

refactor(mcp): simplify tool discovery
```

---

## Pull Requests

Every Pull Request should:

- reference an issue
- contain one logical change
- include tests when applicable
- update documentation if necessary

---

## Project Principles

When contributing, please keep the following principles in mind.

### Explainability

Every AI conclusion should be traceable.

### Modularity

Every infrastructure integration should be isolated behind an MCP server.

### Human Control

AI should recommend actions, not execute sensitive operations without explicit user approval.

### Security

Least privilege by default.

---

Thank you for contributing ❤️
