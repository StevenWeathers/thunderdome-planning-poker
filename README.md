![](https://github.com/StevenWeathers/thunderdome-planning-poker/workflows/ci/badge.svg)
[![](https://img.shields.io/docker/pulls/stevenweathers/thunderdome-planning-poker.svg)](https://hub.docker.com/r/stevenweathers/thunderdome-planning-poker)
[![](https://img.shields.io/github/v/release/stevenweathers/thunderdome-planning-poker?include_prereleases)](https://github.com/StevenWeathers/thunderdome-planning-poker/releases/latest)

# ⚡ Thunderdome Planning Poker

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="ui/public/img/previews/home_20261208_dark.png">
    <img src="ui/public/img/previews/home_20261208_light.png" alt="Thunderdome Preview" width="720"/>
  </picture>
</p>

<p align="center">
  <b>The open source tools your team needs to plan, reflect and improve together, whether you're across the table or across the world.</b>
</p>

---

## 🌐 [Try It Free at thunderdome.dev](https://thunderdome.dev/) &nbsp;|&nbsp; 💎 [Plans for Teams and Organizations](https://thunderdome.dev/subscriptions/pricing) &nbsp;|&nbsp; 🏠 [Self-Host It](docs/INSTALLATION.md)

---

## ✨ What You Can Do

Thunderdome brings your team's agile ceremonies into one place, for people in the same room or spread across time zones. Everything updates live for everyone, and it works on any device.

### 🎯 Poker Planning

Estimate stories together, live or on your own time.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="ui/public/img/previews/poker_results_20261212_dark.png">
    <img src="ui/public/img/previews/poker_results_20261212_light.png" alt="Poker Planning results showing the vote distribution, a low consensus warning, who should explain first, vote reasons and a needs more info flag" width="720"/>
  </picture>
</p>

- **Simultaneous reveals** so nobody anchors on the first estimate, with optional anonymous voting
- **Results at a glance:** distribution, average and agreement, with low consensus flagged and the lowest and highest voters named so they can explain first
- **Keep the why:** a short reason with each vote, discussion notes, and a needs more info flag for stories that aren't ready
- **Wrap up:** a game summary with CSV and markdown export, and a clone of the game for the next session
- **Asynchronous voting** with an optional deadline, for teams who can't all be online at once
- **Estimation scales** such as Fibonacci and T-shirt sizes, plus custom ones
- **Bring your backlog:** import stories from other games, story maps, or Jira, GitHub, GitLab, Linear and Forgejo, and write points back to Jira or Linear

### 🔄 Sprint Retrospectives

Turn honest feedback into action items that get done.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="ui/public/img/previews/retro_discuss_20261208_dark.png">
    <img src="ui/public/img/previews/retro_discuss_20261208_light.png" alt="A retrospective discussing the most voted theme, with action items beside it" width="720"/>
  </picture>
</p>

- **Proven formats:** Start/Stop/Continue, 4Ls, Mad/Sad/Glad, Sailboat, Starfish, Rose/Bud/Thorn and more, plus your own templates
- **Guided phases:** brainstorm, group, vote, discuss and agree on action items, with a time limit for each phase and an optional icebreaker
- **Safe feedback:** anonymous by default and hidden while people write
- **Discussion that stays on track,** one voted theme at a time, with threaded comments, mentions and reactions
- **Follow-through:** action items with owners and due dates that carry over to the next retro, ROTI scores, and trends across your team's retros
- **Share the outcome** as PDF or Markdown, or publish it to Confluence or GitLab Wiki

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="ui/public/img/previews/retro_trends_20261208_dark.png">
    <img src="ui/public/img/previews/retro_trends_20261208_light.png" alt="Team retro trends: participation, action item completion, ROTI and recurring tags" width="720"/>
  </picture>
</p>

### 🗺️ Story Mapping

Plan releases around the user journey instead of a flat backlog.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="ui/public/img/previews/storyboard_overview_20261207_dark.png">
    <img src="ui/public/img/previews/storyboard_overview_20261207_light.png" alt="A story map with goals, columns and two releases of pointed stories" width="720"/>
  </picture>
</p>

- **Goals, steps and stories** you can rearrange by dragging, with colors, personas and templates
- **Release lanes** that show the points and progress of every goal
- **Run the workshop** with a countdown timer, hidden brainstorms and dot voting
- **Rich stories** with acceptance criteria, estimates, assignees, due dates, checklists, threaded comments and Jira links
- **Never lose a good map:** history, named snapshots, import and export (CSV, JSON, XML, PNG and PDF)

### 🧩 And More

- **Team Check-ins:** asynchronous stand-ups that surface blockers fast, with kudos for teammates
- **Squad Health Checks:** anonymous pulse checks on how the team is doing
- **Teams and organizations** to share templates, scales and defaults
- **Open source and self-hostable:** a single Go binary that needs only PostgreSQL, available in 8 languages

The screenshots are captured from a running instance by [the landing page screenshot scripts](e2e/screenshots/README.md).

---

## 📚 Guides & Documentation

- 📥 [Installation Guide](docs/INSTALLATION.md)
- ⚙️ [Configuring Thunderdome](docs/CONFIGURATION.md)
- 🧑‍💻 [User Guide](docs/GUIDE.md)
- 🤝 [Contributing Guide](docs/CONTRIBUTING.md)
- 🛠️ [Developing Guide](docs/DEVELOPING.md)
- 🧪 [Testing Guide](docs/TESTING.md)
- 🔒 [Security Policy](docs/SECURITY.md)

---

## 💛 Human-First

Thunderdome is about people talking, disagreeing, laughing and figuring things out together, and we want to keep it that way. So you won't find AI-driven features in the product: no auto-generated estimates, summaries or suggestions. The conversation, and the decisions that come out of it, stay yours and your team's.

That doesn't mean AI has no place around the edges. The line we draw is between replacing human collaboration and supporting it. We won't accept features where AI takes over the team's thinking, such as estimating, summarizing discussions, or deciding what matters. We are open to ideas that make Thunderdome easier to use without taking the conversation away from people. An MCP API is coming soon, for example, so the tools you already use can work with your Thunderdome data. We're also willing to consider AI for small, routine chores that no one collaborates on anyway. If you're not sure whether an idea fits, open an issue and let's talk about it before you build anything.

Everything else is welcome too, and we'd love your ideas, bug reports and contributions. See the [Contributing Guide](docs/CONTRIBUTING.md) to get started.

---

## 💖 Donations

Thunderdome is open source and free to use, and it's maintained by people who love helping teams work better together. If it's useful to your team, there are a few ways to help keep it going:

- **Donate** to cover hosting and development costs, whatever the amount. Every contribution is appreciated.
- **Subscribe** to a [hosted plan](https://thunderdome.dev/subscriptions/pricing) if your team wants the extra features.
- **Contribute** ideas, bug reports and code, see the [Contributing Guide](docs/CONTRIBUTING.md).
- **Spread the word** and tell another team about it.

Thank you for being part of it! 💛

<p align="center">
  <a href="https://paypal.me/smweathers?locale.x=en_US">
    <img src="https://www.paypalobjects.com/en_US/i/btn/btn_donateCC_LG.gif" alt="Donate with PayPal"/>
  </a>
</p>

---