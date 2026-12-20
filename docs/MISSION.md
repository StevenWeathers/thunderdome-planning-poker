# Mission, Goals and Non-Goals

Thunderdome is an open source suite of agile collaboration and project management tools for software development and
delivery teams. It helps them plan, deliver, reflect and improve together, whether they're across the table or across
the world.

This document is a scope filter for anyone proposing or building a feature, whether a person or an AI agent. It says
what Thunderdome is for and, just as importantly, what it isn't for.

## Goals

- **Run agile ceremonies well.** Planning Poker, Retrospectives, story mapping, team check-ins and health checks that
  are live for everyone, with asynchronous options where they help.
- **Manage software delivery from start to finish.** Work items, boards, backlogs, sprints, releases, dependencies and
  reports, complete enough for a team to make Thunderdome its primary project management tool.
- **Connect daily work to the bigger picture.** Roadmaps, initiatives, objectives and key results, and a catalog of what
  teams own.
- **Support planning and technical design.** Wikis for working agreements, decisions, requirements and runbooks, and
  diagrams for architecture, flows and sequences.
- **Hear from the people you build for.** Feedback portals that feed into the team's work.
- **Help teams and people improve.** Recognition, feedback, 1:1s, reviews, skills and growth, in service of how people
  work together.
- **Scale from one team to an organization,** without making a single team pay for that complexity in setup or clutter.

## Principles

- **People first.** The conversation and the decisions belong to the team. See
  [Human-First](../README.md#-human-first).
- **Ceremonies stand on their own.** Every ceremony works without using Projects, and where it needs work items, it
  works with a team's existing tracker. Moving project management to Thunderdome is a choice, never a requirement.
- **Work well with other tools.** Offer imports, integrations, webhooks, an API and MCP. For the non-goals below,
  connect to a dedicated tool instead of rebuilding it.
- **Easy to run.** A single binary that needs only PostgreSQL, with no dependency on a particular cloud.
- **For everyone on the team.** Usable on any device, accessible, and translated.

## Open Source and Paid Plans

Open source is the commitment that never gives way. All code stays open source, and self-hosting never requires a paid
plan to unlock features. Paid plans on the hosted service help fund hosting and development costs.

When a design has to trade one off against the other, the hosted service comes first and self-hosting second.

## Non-Goals

Thunderdome does not set out to be any of these, and features that would make it one aren't accepted unless the
maintainer changes this document first. Some existing features come close, so each row says where the line is.

| Thunderdome is not | What belongs here | What doesn't |
|--------------------|-------------------|--------------|
| A source control or DevOps platform | Linking commits and pull requests to work items | Hosting repositories, code review, CI/CD, deployments, package registries |
| An HR management system | Feedback, reviews, growth and skills that help teams work together; time off that informs sprint capacity | Payroll, benefits, recruiting, employment contracts, leave approval, attendance, disciplinary records |
| A chat or video tool | Comments, mentions, reactions and notifications tied to the work | Channels, direct messaging, voice and video calls, screen sharing |
| A monitoring or on-call system | Records of who owns each service, incidents, their follow-up work and postmortems | Monitoring, alerting, log collection, being the system of record for on-call, on-call scheduling and paging |
| A CRM | Feedback that leads into the team's work | Sales pipelines, marketing, customer account management |
| A finance or billing tool | Time tracking and timesheets to understand where effort goes | Invoicing, expenses, budgeting, accounting |
| A file storage or office suite | Wikis, and attachments that support the work | General file sync and sharing, spreadsheets, slide decks, email |
| A UI design tool | Diagrams for planning and technical design, on a visual canvas or as text, embedded designs from other tools, and attaching finished mockups to work items | Creating UI mockups, prototyping, graphic design |
| An AI product | Letting your own assistant look up your work over MCP | AI that does the team's thinking, such as estimating, summarizing discussions or deciding what matters |

AI for small, routine chores that nobody collaborates on is considered case by case. Open an issue and get feedback from the maintainer
before building it.

## Open Questions

These are neither goals nor non-goals yet, so discuss them in an issue before building anything.

- **Customer support.** How far Thunderdome should go in helping teams support the users of what they build.

## Deciding Whether an Idea Fits

1. Does it help a software team plan, deliver, reflect or improve?
2. Does it conflict with any of the non-goals above?
3. Do the ceremonies still work without it?
4. Does it keep people doing the thinking and talking?
5. Can it run with only the Thunderdome binary and PostgreSQL?

If you're not sure, [open an issue](https://github.com/StevenWeathers/thunderdome-planning-poker/issues) and get
feedback from the maintainer before you build anything. This document can change as the project and its users do.
