---
title: "License"
description: "The licenses of the Holos foundation, the programs of Holos and the projects they integrate."
---

## Holos

| Project | License | Repository |
| --- | --- | --- |
| The Holos foundation, [holos-run/foundation](https://github.com/holos-run/foundation) | [Apache License 2.0](https://github.com/holos-run/foundation/blob/main/LICENSE) | Public |
| The `holos` CLI, [holos-run/holos](https://github.com/holos-run/holos) | [Apache License 2.0](https://github.com/holos-run/holos/blob/main/LICENSE) | Public |
| The API contracts and their Go client code, [holos-run/api](https://github.com/holos-run/api) | Apache License 2.0 | Private |
| The Holos API server, [holos-run/holos-api](https://github.com/holos-run/holos-api) | Commercial | Private |
| The Holos broker, the agent that runs on your cluster, [holos-run/agent](https://github.com/holos-run/agent) | Commercial | Private |
| The capabilities, [holos-run/capabilities](https://github.com/holos-run/capabilities) | Commercial | Private |
| The Holos console, [holos-run/console](https://github.com/holos-run/console) | Commercial | Private |

Commercial software is copyright Holos Distributes, Inc., all rights reserved.
Your use of it is governed by your agreement with Holos Distributes, Inc.

There is no Contributor License Agreement: contributors to the open source
projects sign off each commit under the
[Developer Certificate of Origin](/blog/developer-certificate-of-origin/).

### Access to private repositories

Access to the private repositories is available to customers upon request.
GitHub answers "not found" on their links until you have access. To ask for it,
[contact us](/about/#contact).

## Capabilities

The [capabilities](/capabilities/) are under a commercial agreement, apart from
the foundation. Static sites is free with an account in the Holos Console. The
others need a subscription.

## Release channels

The foundation has one release channel, the regular one, and it is free.
Security fixes come in its latest version, which is the only one supported. A
stable channel, with security fixes for older versions, is planned for
subscribers.

## The projects Holos integrates

Holos integrates other open source projects. Each ships under its own license,
and Holos does not change it. Holos uses each project's own published releases
wherever it can, pinned to exact versions.

Some projects are built from forks in the holos-run organization, which carry
changes upstream has not taken yet. Each fork keeps its upstream's license.

| Fork | Upstream | License, as GitHub reports it |
| --- | --- | --- |
| [holos-run/substrate](https://github.com/holos-run/substrate) | [agent-substrate/substrate](https://github.com/agent-substrate/substrate) | Apache-2.0 |
| [holos-run/kagent](https://github.com/holos-run/kagent) | [kagent-dev/kagent](https://github.com/kagent-dev/kagent) | Apache-2.0 |

holos-run publishes images built from the Substrate and kagent forks, and a
Temporal server image, to `ghcr.io/holos-run`. Each is under the license of the
project it is built from.
