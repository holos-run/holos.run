---
title: "About"
description: >
  The Holos foundation: a trusted, digitally signed, holistic integration of
  mature projects that supports advanced agentic AI capabilities and workflows.
---

## The Holos foundation

The Holos foundation is a trusted, digitally signed, holistic integration of
mature projects. It supports the delivery of advanced agentic AI capabilities
and workflows on Kubernetes offered through a commercial subscription model.

- **Mature projects.** Holos builds on open source projects such as Argo CD,
  cert-manager, Cilium and Istio. The [Foundation](/foundation/) page lists each
  one, what it does and who builds it.
- **A holistic integration.** The projects are configured to work together, as one
  platform: identity, certificates, the network, secrets, monitoring and
  delivery. Your platform team builds on the result instead of assembling it.
- **Digitally signed.** Every commit to the foundation's repository is signed.
  Each package will be signed too when it is released, with a key of the
  foundation's own. The public key is on the
  [Security](/security/#foundation-packages) page.
- **Ready for agents.** Agents run in sandboxes, and the tools they call over MCP
  sit behind [a proxy that checks who is
  calling](/foundation/agent-and-mcp-control/). The [capabilities](/capabilities/)
  that product teams and their coding agents use stand on the foundation.

### Where it stands today

- The foundation is open source and freely available.
- The packages in the foundation are built in the repository
  [holos-run/foundation](https://github.com/holos-run/foundation).
- Holos is built and tested on Dell Intel servers on premises.
  hardware ([Where Holos runs](/clusters/)).  The reference platform operates
  on all conformant Kubernetes clusters, including EKS, GKE, AKS.

How it is licensed is on the [License](/license/) page, and how it handles
security on the [Security](/security/) page.

## Who is behind Holos

Holos comes from Jeff McCune, co-author of *Pro Puppet* (2011), who has worked
on configuration management since Puppet's early days.

- At Ohio State's mathematics department, from 2004 to 2008, he replaced
  cfengine with Puppet.
- In June 2007 he gave an invited talk on Puppet in the Mac IT track of Apple's
  WWDC. Nigel Kersten told on RedMonk Radio (episode 48, 2008) how his team at
  Google tried Puppet during that talk and went on to run it across Google's
  Macs.
- He co-wrote *Pro Puppet* with James Turnbull, published in 2011.

Open Infrastructure Services, Jeff's company, stewards Holos.

## Use in production

The maintainer's statement:

> Holos is used in production. A neocloud's platform team has used Holos since
> 2025 to spin up clusters and resources for its customers. A large enterprise
> has deployed Holos to integrate vendor software and acquired businesses into
> its platform efficiently and smoothly, and has decided to integrate future
> acquisitions, both vendor software and other assets, using Holos. The Holos
> foundation distribution packages that approach.

Neither user is named here. "Holos" in the statement is the `holos` tool and
the Bank of Holos reference platform, which the distribution is built from.
Both have run in production platforms since late 2024 and early 2025.

## Contact

- [Book a briefing]({{< param booking_url >}}) with Jeff McCune.
- [Jeff McCune on LinkedIn](https://www.linkedin.com/in/jeffmccune).
- Ask in the open on [Discord](https://discord.gg/JgDVbNpye7) or
  [GitHub](https://github.com/holos-run/foundation).
