---
title: "Holos"
linkTitle: "Home"
description: >
  A non-commercial, open source distribution of the CNCF landscape for
  regulated companies, run in your own cloud accounts: the software
  projects and vendors build, integrated into one governed platform.
---

{{< blocks/cover title="Holos is how your platform teams deliver new capabilities to your product teams quickly, easily, and securely." height="auto" color="dark" >}}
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
  <a class="btn btn-lg hr-btn-briefing me-3 mb-3" href="/executives/">For Executives</a>
  <a class="btn btn-lg hr-btn-briefing me-3 mb-3" href="{{< param booking_url >}}">Book a briefing</a>
  <a class="btn btn-lg hr-btn-briefing mb-3" href="/developers/">For Engineers</a>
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

The distribution is the foundation. It is non-commercial and open source, as
Debian is for Linux. New [controls](/capabilities/#a-capability-and-a-control),
such as post-quantum encryption, reach you through it. Holos builds no
cryptography of its own.

The [capabilities](/capabilities/) on top of it are commercial. Holos publishes two.
[Static sites](/capabilities/#static-sites), which the people you choose open
with their sign-in, is free with an account. [Preview
environments](/capabilities/#preview-environments), a running copy of an app for
each pull request, needs a subscription. The [Capability
Studio](/capabilities/#capability-studio) is planned: with it, your platform team
will design, sign and deliver its own.

A single vendor's software package cannot configure itself because it must
operate in the context of the whole platform. Holos distributes the integration
layer: how the projects are configured to work together. It uses each
project's own published releases wherever it can, pinned to exact versions. A
change to the whole platform is one reviewed change, committed to git, signed,
and deployed.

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
[Signed and governed delivery](/foundation/signed-and-governed-delivery/).
{{% /blocks/feature %}}
{{% /blocks/section %}}
