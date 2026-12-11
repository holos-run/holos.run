---
title: "Docs"
linkTitle: "Docs"
description: "The docs of each Holos source repository, at its latest release."
---

Holos is made of several repositories. Each one publishes its own docs, and
this site shows them at the repository's latest release.

| Source | What it is |
| --- | --- |
| [holos](https://github.com/holos-run/holos) | The `holos` command line tool, which renders a platform from CUE into plain manifests. |
| [distro](https://github.com/holos-run/distro) | The Holos distribution: a Kubernetes platform written in CUE, and the programs that build its clusters. |
| [controller](https://github.com/holos-run/controller) | A Kubernetes controller that manages Quay organizations and repositories and Keycloak instances, groups, users and clients from custom resources. |
| [authenticator](https://github.com/holos-run/authenticator) | An Istio and Envoy external authorizer that fronts Kubernetes API servers: it checks a caller's OIDC token and maps its claims to Kubernetes groups. |
| [secrets-manager](https://github.com/holos-run/secrets-manager) | A web UI for managing Kubernetes secrets, with OIDC sign-in and role-based access control. |

The docs of each source appear here, under `/docs/<source>/`, when the
source makes its first release that publishes them. A source follows
[the docsite contract](/docs/contract/) to publish them.
