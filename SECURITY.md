# Security Policy

## Supported versions

Only the latest commit on `main` is supported.

## Reporting a vulnerability

Do not open a public issue for security problems.

Use GitHub's private vulnerability reporting: **Security → Report a vulnerability** on this repository.

Include:

- What you found and where (file, function, or screen).
- Steps to reproduce.
- Impact as you understand it.

You can expect an acknowledgement within 7 days. Fixes are released as soon as practical.

## Scope

The app is local-only: no network, no accounts. The main data risk is the unencrypted SQLite file on the device. Reports about that are welcome.

## Diagram: reporting a vulnerability

```mermaid
flowchart LR
  found["Found a problem"] --> report["Private report on GitHub"]
  report --> ack["Acknowledged within 7 days"]
  ack --> fix["Fix and release"]
```
