---
title: "Holos"
linkTitle: "Home"
description: >
  A non-commercial, open source distribution of the CNCF landscape for
  regulated companies, run in your own cloud accounts: the capabilities
  projects and vendors build, integrated into one governed platform.
---

{{< blocks/cover title="Holos is how your platform teams deliver advanced capabilities to your product teams easily, quickly, and securely." height="auto" color="dark" >}}
<p class="lead mt-4">
Your platform teams offer advanced Kubernetes capabilities. Your product teams
use them by prompting their coding agents, connected through MCP. Anything you
can deploy to Kubernetes works well with Holos. You can build and deploy
anything to Kubernetes.
</p>
<p>
<strong>Holos</strong>, from Ancient Greek <span lang="grc">ὅλος</span>: “whole,
entire, complete,” also “safe and sound;” as a noun, “the universe,” as an
adverb, “on the whole.”
<br>
Source: <a href="https://www.etymonline.com/word/holo-">Online Etymology Dictionary, <em>holo-</em></a>
</p>
<div class="mt-4">
  <a class="btn btn-lg hr-btn-briefing me-3 mb-3" href="/executives/">For executives</a>
  <a class="btn btn-lg hr-btn-briefing me-3 mb-3" href="{{< param booking_url >}}">Book a briefing</a>
  <a class="btn btn-lg btn-outline-light mb-3" href="/developers/">Developers</a>
</div>
{{< /blocks/cover >}}

{{% blocks/section color="secondary" %}}
## Why a distribution

A capability is only as sound as the ground it stands on. The distribution is
that ground: a proven, secure assembly of mature CNCF projects that already
work together. Your platform teams build on the foundation instead of
assembling it, and your product teams get the whole solution.

Holos integrates the projects of the CNCF landscape into one holistic, governed
distribution. It runs in your company's own cloud landing zone accounts, not on
infrastructure of a vendor.

Platform engineers, product engineers, vendors, you and your staff build and
deliver new capabilities, such as post-quantum security and agentic AI, and they
reach you through the distribution. Holos builds no cryptography of its own.

Holos is non-commercial and open source. As Debian and Ubuntu are for Linux,
Holos is for the CNCF and the commercial distributions derived from it.

A package cannot configure itself. Each project ships its own settings, but
only the platform knows how the projects must fit together. Holos distributes
the integration layer: how the projects are configured to work together. It uses each
project's own published releases wherever it can, pinned to exact versions. A
change to the whole platform is one reviewed change, committed to git, signed,
and deployed only after Argo CD verifies the signature.

Holos comes from Jeff McCune, co-author of *Pro Puppet* (2011), who has worked
on configuration management since Puppet's early days.
{{% /blocks/section %}}

{{% blocks/section color="secondary" type="row" %}}
{{% blocks/feature icon="fa-solid fa-briefcase" title="For Executives" url="/executives/" %}}
A one-page briefing to read in two minutes, a deck for a meeting, and a
conversation with the maintainer about your platform.
{{% /blocks/feature %}}
{{% blocks/feature icon="fa-solid fa-code" title="For Product Teams" url="/developers/" %}}
Start with your coding agent, llms.txt and AGENTS.md, or try the CLI on
your own machine with no account.
[Learn Holos by hand](/developers/#learn-holos-by-hand).
{{% /blocks/feature %}}
{{% blocks/feature icon="fa-solid fa-shield-halved" title="For Security Teams" url="/security/" %}}
How to report a vulnerability, how commits and releases are signed, and why
the clusters deploy only signed commits.
[Signed and governed delivery](/capabilities/signed-and-governed-delivery/).
{{% /blocks/feature %}}
{{% /blocks/section %}}
