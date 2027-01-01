---
title: "Capabilities"
description: >
  Two capabilities for the teams on your platform: static sites behind your
  sign-in, free with an account, and a preview environment for each pull request.
---

A capability is something a platform team offers and a project uses. Holos
publishes two. Static sites runs today on [the project's own
clusters](/clusters/). Preview environments ran there until January 2027, and
come back as a signed package:

- [Preview environments](#preview-environments): a running copy of your app for
  each pull request. It needs a subscription.
- [Static sites](#static-sites): a page or a folder, published at a private
  link. It is free with an account in the Holos Console.

The [Capability Studio](#capability-studio), with which your platform team designs
and delivers its own, is planned.

Capabilities are commercial software, the free one too. The
[foundation](/foundation/) under them is open source.

## Capability Studio

The Capability Studio is how your platform team becomes a publisher of
capabilities. It is planned, and not available yet. It will need a subscription.

- **Design.** Your platform engineers will define what a capability offers, who may
  use it, and the form that people fill in.
- **Sign and deliver.** Your team will sign each capability with a key of your
  own, and deliver it from your own git repository.
- **Decide whom to trust.** Your security team will decide which publishers
  your clusters accept. Holos Distributes will be one publisher among them.

**[Book a briefing about the Capability Studio]({{< param booking_url >}})**

## How a team gets a project

Product engineers ask a platform team for the same things again and again: a
project, access for a colleague, a preview, a place to publish. With Holos, the
platform team answers those requests once.

- **The platform engineer starts.** They install the platform broker, one program
  on each cluster. In git they set who may claim a project, how many, and which
  capabilities are offered.
- **The product engineer serves themselves.** They claim a project in the Holos
  Console, or ask their coding agent to. The broker makes the project on the
  cluster, within the rules of the platform team.
- **The platform team stays in control.** The broker makes a project only for a
  person whom the claim policy allows, and a project can use only what the team
  offers.

The broker and the console are commercial, as the capabilities are.

## Preview environments

Each pull request of a connected GitHub repository gets a running copy of the
app, so a reviewer opens the change itself and not only its diff.

**What a team can do.** The team describes its app once, in one recipe file in
the repository. From then on, a comment on each pull request holds the link to
its preview. The project's members open it after they sign in, and nobody else
can. A new commit replaces what runs, and the preview goes when the pull request
closes.

**What the platform team controls.** It decides which projects may have
previews and which GitHub organizations they may connect. It also sets how many
previews run at once, where their images may come from, and which hosts outside
the cluster they may reach.

**The limits today.**

- It works with GitHub only.
- Your own build makes the images, and pushes a public image for each commit.
- The pull request's branch is in the repository itself. A pull request from a
  fork gets no preview.
- The author may push to the repository, or is on the platform team's list. For
  anyone else, a maintainer adds a label first.

**[Book a briefing about preview environments]({{< param booking_url >}})**

## Static sites

A person asks Claude to publish a page or a folder, such as a report, a
prototype or a set of docs, and gets a link to share. A program can publish the
same way. Static sites is free with an account in the Holos Console, so that you
can see what a capability is.

**What a team can do.** The project's members open the site after they sign in.
Its owners and editors publish it, and can let in more people by email address,
for good or until a date. Publishing again replaces the site at
the same link.

**What the platform team controls.** It decides which projects may publish, and
whether a page may keep data in the reader's browser. Readers open a site with
the company's own sign-in.

**The limits today.**

- A site is files alone, with no server program behind it: at most 1,000 files
  and 10 MiB in all.
- A person named by email needs an account on the platform. Holos sends no
  invitation.
- A site keeps no older versions. Its source stays with the team.

**[Book a briefing about static sites]({{< param booking_url >}})**

## A capability and a control

A capability is something a platform team offers to product teams who claim
projects that host the capability. Its CUE definition holds a contract, access
rules, and how people and agents use it through the Holos Console, ConnectRPC,
and MCP. The CUE definition also defines the form interface, which the Holos
Console shows to people. An implementation fulfills the contract: a
controller, a workflow, or a service that is already running.

A control is something that is true of the whole platform. The platform team
turns it on, and it then holds for everyone, whether they know about it or
not.

The test is whether a project uses it.

| | Capability | Control |
| --- | --- | --- |
| The question it answers | What can I build in my Holos Project? | Does this platform conform to our organization's policies? |
| Who acts | The platform team offers it, and product teams use it | The platform team turns it on |
| Settings | One set for the cluster configured by platform engineers, and one set for projects configured by project owners | One set for the cluster |
| Access rules | Which humans and agents may access resources provided by the capability. Managed by Google Docs style sharing rules. | None, since it applies to everyone |
| Result | What product teams produce in their projects | Evidence the platform conforms to policy controls, or findings where it does not |

**An example of a control: signed changes only.** Argo CD syncs a cluster only
when a trusted key signed the newest commit. No project asks for this or can
leave it out. [Signed and governed
delivery](/foundation/signed-and-governed-delivery/) says how it works.

## Both stand on the foundation

The [foundation](/foundation/) is what capabilities and controls stand on:
identity, certificates, the network, signed delivery and the like. A static
site uses the foundation's sign-in, network and registry, and its author sets
up none of them. A control is mostly a setting of the foundation's components.

The distribution is the open source foundation, and the capabilities are
commercial. The [License](/license/) page says how each is licensed.

## How Holos helps with both

| Step | What works today | What is planned |
| --- | --- | --- |
| Set it up | The platform engineer sets the values of the cluster in CUE, in git, and `cue vet` checks them before a merge | Packages of controls to import |
| Turn it on | Argo CD applies it, and only from a signed commit | |
| Limit a capability | The platform team offers it to every project or only to those it names | |
| Use a capability | Static sites, through Claude or a program | Preview environments, from a pull request, as a signed package |
| Show that it works | A project's members see its sites, and git holds the history of the platform team's settings | Evidence from the live cluster that a control holds |

A contract that states each control, and a schema for its evidence, are
planned too: [Controls contract and
evidence](/foundation/controls-and-evidence/).
