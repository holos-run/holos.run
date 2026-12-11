---
title: "Docs"
linkTitle: "Docs"
description: "The docs of each Holos source repository, at its latest release."
---

Holos is made of several repositories. Each one publishes its own docs, and
this site shows them at the repository's latest release.

| Docs | What it is | Source |
| --- | --- | --- |
| [Holos CLI](/docs/holos/) | The `holos` command line tool, which renders a platform from CUE into plain manifests. | [holos-run/holos](https://github.com/holos-run/holos) |
| [Distro](/docs/distro/) | The Holos distribution: a Kubernetes platform written in CUE, and the programs that build its clusters. | [holos-run/distro](https://github.com/holos-run/distro) |
| [Controller](/docs/controller/) | A Kubernetes controller that manages Keycloak, Quay and Agent Substrate from custom resources. | [holos-run/controller](https://github.com/holos-run/controller) |
| [Authenticator](/docs/authenticator/) | An Istio and Envoy external authorizer that fronts Kubernetes API servers: it checks a caller's OIDC token and maps its claims to Kubernetes groups. | [holos-run/authenticator](https://github.com/holos-run/authenticator) |
| [Secrets manager](/docs/secrets-manager/) | A web console and API for Kubernetes Secrets, with OIDC sign-in and role-based access control. | [holos-run/secrets-manager](https://github.com/holos-run/secrets-manager) |

Each source publishes its docs under `/docs/<source>/` by following
[the docsite contract](/docs/contract/). Each page links to its file on GitHub
at that release.
