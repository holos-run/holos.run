---
title: "Capabilities and controls"
linkTitle: "Capabilities"
description: >
  A capability is something a platform team offers and a project uses. A
  control is something that is true of the whole platform.
---

A capability is something a platform team offers to product teams who claim
projects that host the capability. Its CUE definition holds a contract, access
rules, and how people and agents use it through the Holos Console, ConnectRPC,
and MCP. The CUE definition also defines the form interface, which the Holos
Console shows to people. An implementation fulfills the contract: a
controller, a workflow, or a service that is already running.

A control is something that is true of the whole platform. The platform team
turns it on, and it then holds for everyone, whether they know about it or
not.

## A capability and a control

The test is whether a project uses it.

| | Capability | Control |
| --- | --- | --- |
| The question it answers | What can I build in my Holos Project? | Does this platform conform to our organization's policies? |
| Who acts | The platform team offers it, and product teams use it | The platform team turns it on |
| Settings | One set for the cluster configured by platform engineers, and one set for projects configured by project owners | One set for the cluster |
| Access rules | Which humans and agents may access resources provided by the capability. Managed by Google Docs style sharing rules. | None, since it applies to everyone |
| Result | What product teams produce in their projects | Evidence the platform conforms to policy controls, or findings where it does not |

**An example of a capability: static sites.** A product engineer asks a coding
agent to publish a folder of pages. The agent publishes it through the
cluster's MCP connector, and the site is open to the members of the project,
behind sign-in. The platform team decides which projects may publish.

**An example of a control: signed changes only.** Argo CD syncs a cluster only
when a trusted key signed the newest commit. No project asks for this or can
leave it out. [Signed and governed
delivery](/foundation/signed-and-governed-delivery/) says how it works.

## Both stand on the foundation

The [foundation](/foundation/) is what capabilities and controls stand on:
identity, certificates, the network, signed delivery and the like. A static
site uses the foundation's sign-in, network and registry, and its author sets
up none of them. A control is mostly a setting of the foundation's components.

The distribution is the foundation together with the capability definitions
that ship in it. Today nearly all of it is foundation. Capabilities are added
on top over time.

## How Holos helps with both

| Step | What works today | What is planned |
| --- | --- | --- |
| Set it up | The platform engineer sets the values of the cluster in CUE, in git, and `cue vet` checks them before a merge | Packages of capabilities and controls to import |
| Turn it on | Argo CD applies it, and only from a signed commit | |
| Limit a capability | The platform team offers it to every project or only to those it names | A project's owner enables it in the console |
| Use a capability | Static sites, through a coding agent or a program | Forms in the Holos Console, and more capabilities, such as databases and previews of pull requests |
| Show that it works | A project's members see the sites it made, and git holds the history of every setting | Daily counts of use, and evidence from the live cluster that a control holds |

A contract that states each control, and a schema for its evidence, are
planned too: [Controls contract and
evidence](/foundation/controls-and-evidence/).
