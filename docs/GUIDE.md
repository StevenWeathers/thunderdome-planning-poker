# A Users's Guide to Thunderdome

Thunderdome is a fun way to facilitate agile scrum practices including Planning Poker, Sprint Retrospectives,
Story mapping, Async Daily Standup (team standup), and to track the work they plan in Projects, with a Wiki, Roadmaps,
Objectives, Initiatives and a Service catalog beside it.

As a new user in this realm, let this be your guide. First, we need to know who you are.

## Table of Contents

- [Register](#register-optional)
- [Login](#login)
- [Password Retrieval](#password-retrieval)
- [Notifications and Invites](#notifications-and-invites)
- [Support Tickets](#support-tickets)
- [Profile](#profile)
  - [Details](#details)
  - [Change Password](#change-password)
  - [API Access](#api-access)
  - [Connections](#connections-premium-only)
  - [Delete Account](#delete-account)
- [Navigating](#navigating)
- [Writing in the text editor](#writing-in-the-text-editor)
- [Planning Poker](#planning-poker)
  - [Create a Game](#create-a-game)
  - [Game](#game)
  - [Asynchronous Voting](#asynchronous-voting)
  - [Affinity Estimation](#affinity-estimation)
  - [Stories](#stories)
  - [Users](#users)
  - [Invite](#invite)
- [Issues from Retrospectives and Storyboards](#issues-from-retrospectives-and-storyboards)
- [Work Items from Retrospectives and Storyboards](#work-items-from-retrospectives-and-storyboards)
- [Retrospectives](#retrospectives)
  - [Create a Retro](#create-a-retro)
- [Sprint Reviews](#sprint-reviews)
- [Story Mapping](#story-mapping)
  - [Goals](#goals)
  - [Columns](#columns)
  - [Add Story](#add-story)
  - [Releases](#releases)
  - [Finding your way around a large storyboard](#finding-your-way-around-a-large-storyboard)
  - [Personas](#personas)
  - [Add Persona](#add-persona)
  - [Color Legend](#color-legend)
  - [Edit Legend](#edit-legend)
  - [Create a Storyboard](#create-a-storyboard)
- [Sketchboards](#sketchboards)
  - [Who can use them](#who-can-use-them)
  - [Draw](#draw)
  - [Work together](#work-together)
- [Risk register](#risk-register)
- [Teams, Organizations, and Departments](#teams-organizations-and-departments)
  - [Organizations](#organizations)
  - [Create Organization](#create-organization)
  - [Organization SSO](#organization-sso)
  - [SCIM Provisioning](#scim-provisioning)
  - [Departments](#departments)
  - [Create Department](#create-department)
  - [Teams](#teams)
  - [Create Team](#create-team)
  - [People Directory](#people-directory)
  - [Add User](#add-user)
  - [Shoutouts](#shoutouts)
  - [Private Feedback](#private-feedback)
  - [Checkins](#checkins)
    - [Check In](#check-in)
    - [Team digest](#team-digest)
    - [Parking Lot](#parking-lot)
    - [Create Planning Poker Games, Retrospectives, and Storyboards](#create-planning-poker-games-retrospectives-and-storyboards)
  - [Working agreement](#working-agreement)
  - [Onboarding checklists](#onboarding-checklists)
  - [Settings](#settings)
  - [Hide features you don't use](#hide-features-you-dont-use)
- [Projects](#projects)
  - [Free and Subscribed Projects](#free-and-subscribed-projects)
  - [Create a Project](#create-a-project)
  - [Project templates](#project-templates)
  - [Wiki](#wiki)
  - [Diagrams](#diagrams)
  - [Feedback portal](#feedback-portal)
  - [Turn off features a Project doesn't use](#turn-off-features-a-project-doesnt-use)
  - [Archive a Project](#archive-a-project)
  - [Favorite Projects](#favorite-projects)
  - [Project status updates](#project-status-updates)
  - [Workload across projects](#workload-across-projects)
  - [Who can open a Project](#who-can-open-a-project)
  - [Members and Invites](#members-and-invites)
  - [Teams and Sessions](#teams-and-sessions)
  - [Work Items](#work-items)
  - [Sprints and the Backlog](#sprints-and-the-backlog)
  - [Cycles](#cycles)
  - [Cooldown](#cooldown)
  - [Pitches](#pitches)
  - [Exporting Work Items](#exporting-work-items)
  - [Export a Project](#export-a-project)
  - [Planning Poker from Work Items](#planning-poker-from-work-items)
  - [Import a Jira project into a Project](#import-a-jira-project-into-a-project)
  - [My Work and Search](#my-work-and-search)
  - [Reports](#reports)
  - [Releases](#releases-1)
  - [Timeline](#timeline)
  - [Dependency graph](#dependency-graph)
  - [Roadmaps](#roadmaps)
  - [Service catalog](#service-catalog)
  - [Objectives and key results](#objectives-and-key-results)
  - [Initiatives and quarterly planning](#initiatives-and-quarterly-planning)
  - [Watching and Notifications](#watching-and-notifications)
  - [Links](#links)
  - [Archive](#archive)
  - [History](#history)
  - [Comments](#comments)
  - [Attachments](#attachments)
  - [Checklists](#checklists)
  - [Acceptance criteria](#acceptance-criteria)
  - [Definition of done and ready](#definition-of-done-and-ready)
  - [Prioritization scoring](#prioritization-scoring)
  - [Requirements and traceability](#requirements-and-traceability)
  - [Tech debt](#tech-debt)
  - [Incidents and postmortems](#incidents-and-postmortems)
  - [Web links](#web-links)
  - [Commits and pull requests](#commits-and-pull-requests)
  - [Outbound webhooks](#outbound-webhooks)
  - [Item templates](#item-templates)
  - [Intake forms](#intake-forms)
  - [Time tracking](#time-tracking)
    - [Timesheet](#timesheet)
    - [Time that isn't on a work item](#time-that-isnt-on-a-work-item)
    - [Ceremonies](#ceremonies)
    - [Suggested time](#suggested-time)
  - [Board](#board)
  - [Item Types, Statuses and Priorities](#item-types-statuses-and-priorities)
  - [Workflow Rules](#workflow-rules)
  - [Automation](#automation)
  - [Custom Fields](#custom-fields)
- [Admin Dashboard](#admin-dashboard)
  - [Statistics](#statistics)
  - [Delivery](#delivery)
  - [Maintenance](#maintenance)
- [Languages](#languages)
- [Contributions](#contributions)

## Register (optional)

Create a new account, or join as guest.

![Register](img/register.png)

Having an account lets you save your games and more.

![Register Details](img/register-details.png)

- Name  
  This will be visible to others.
- Email (for account)
- Password (for account)  
  Use a strong password. Type it again to confirm.

You will receive an email to confirm your new account.

## Login

Use the email/password you created when registering.

![Login](img/login.png)

- Email
- Password

_OIDC Providers coming soon._

### Password Retrieval

Forgot your password? Thunderdome can send a password reset link to your email.

![Password Retrieval](img/password-retrieval.png)

## Notifications and Invites

Registered users have a bell in the header. A dot on it means something is unread, and selecting it lists your
notifications: pending organization, department, team and project invites, and organization or department teams
someone has added you to, with a **View Team** button. Your account email has to be verified to see invites, unless you
sign in with LDAP or header authentication.

Admins are also notified when a support ticket is submitted, and when another admin assigns a ticket to them, with a
**View Ticket** button. When a submitter replies on a ticket, its assignee, or every admin when nobody is assigned, is
notified and emailed.

Admins of a project, team, department or organization are also notified when someone else changes the health of one of
its roadmaps and projects, from one status to another (**On track**, **At risk**, **Off track**, **Completed**,
**On hold** or **Cancelled**). A first update saying **On track** is not news. Anyone who can see a roadmap or a project
can **Follow updates** on it, to be notified of every status update posted, whether the health changed or not. The
notification names the roadmap or project and leads to it, and lasts while you can still see it.

A notification stays unread until you open it or mark it read. Select one or more to mark them read or unread, or to
dismiss them.

Work item notifications (assigned, mentioned, replies and changes to items you watch), parking lot topics assigned to you, requests to acknowledge or review your team's [working agreement](#working-agreement), mentions and replies in storyboard story and team check-in comments, mentions and replies in retro comments, and status updates on roadmaps and projects you
follow or administer, can also be emailed where the server has SMTP on and `config.item_email_notifications` is not turned off, see
[Configuration](CONFIGURATION.md). Then, on the **Notifications** tab of your [Profile](#profile), choose which of the
kinds you want by email, among them changes to the [wiki](#wiki) pages you watch and the [team digests](#team-digest). They are all on until you turn them off. Only a verified email
address is emailed, each email links to the work item and to those choices, and one that couldn't be sent is tried again
a few times.

Selecting an invite, here, on the Dashboard or from the invite email, shows its details. You join only once you select
**Accept Invite**. An invite stays listed until you accept or reject it, or it expires or is withdrawn. You can also
dismiss a notification to stop listing it. That leaves the invite pending, so you can still accept it from the Dashboard
or the invite email. Resending an invite brings its notification back.

An invite lasts 30 days, but the link in its email lasts 24 hours. Whoever manages the team, organization, department
or project can send the invite again from its **Invites** list with **Resend**, which replaces the earlier link and
gives the invite another 30 days. Expired invites stay in that list, marked expired, for 30 days so they can still be
resent. Inviting the same address again replaces its earlier invite. The invite itself can only be accepted from the emailed link, or by someone signed in with the invited email address.
Accepting through the emailed link also verifies your account's email, as it proves you own the address.

Invite emails are sent right away. If one fails to send, the invite still stands, whoever sent it is told the email will
be retried, and it is tried again in the background with a new link, by default up to 5 times (see
`config.invite_resend_max_attempts`). The reason it failed is kept in the `invite_send` table. A later **Resend** that
succeeds ends the retries, as does accepting, rejecting or withdrawing the invite, or its expiry. The same applies to
invitations sent by SCIM provisioning.

Links in invite emails sent before invites worked this way no longer open anything. When Thunderdome is upgraded, the
invites still pending get 30 days and, where email is enabled, are emailed again with a new link in the background.
Invites that had already expired are not sent again, but can be from the **Invites** list.

You are notified of an invite only if you had an account when it was sent. An invite sent before you registered is still
on the Dashboard and in your email.

## Support Tickets

Signal a problem or ask a question from the **Support** page, linked in the footer. You can have up to 3 open tickets at
a time.

**My Support Tickets** in the user menu lists the tickets you have submitted, with whether each is open or resolved, and
opens them. This includes guests, for as long as the guest session lasts.

On a ticket's page you can read replies from support and reply to them. A reply on a resolved ticket reopens it, even
when you already have 3 open tickets. Admins reply from the ticket in the admin area; their internal notes are never
shown to you.

When resolving a ticket, an admin can write a resolution, which is shown at the top of the ticket. Replying reopens the
ticket, and the earlier resolution stays among the replies. Admins can correct the current resolution without changing
when the ticket was resolved.

You are notified, and emailed a link, when an admin replies to your ticket or resolves it. The email goes to your account
email address. Guests have none, so theirs goes to the address entered on the ticket, and is their only notice. The link
opens the ticket only while you are signed in, so a guest needs the browser session they submitted it from.

## Profile

User, it is all about you! Control your Thunderdome experience.

The profile has up to five tabs:

- **Profile:** your details, subscriptions and deleting your account.
- **Notifications:** what you are emailed about, when an admin has turned work item emails on. Guests don't have this
  tab.
- **External Connections:** [API keys](#api-access) and [connections](#connections-premium-only) to other tools.
- **Security:** your [password](#change-password), 2FA and passkeys. Guests don't have this tab.
- **Directory:** what you share in the [people directory](#people-directory). Guests don't have this tab.

The address keeps the tab, so `/profile?tab=notifications`, `/profile?tab=connections` and `/profile?tab=security` open
those tabs.

### Details

![Profile Details](img/profile-details.png)

Your details are shown on the Profile tab. Select **Edit Profile** to change them, then **Update Profile** to save or
**Cancel** to leave them as they were.

- Name  
  This will be visible to others.
- Email  
  Update your account email, or enter one if you are a guest.
- Country (optional)
- Locale, default: English  
  8 locales to choose from.
- Company (optional)
- Job Title (optional)
- Theme, default: auto  
  The default lets the operating system and browser define dark or light, if supported. If you prefer a darker or
  lighter interface, you may choose it here.
- Option: Enable Game Notification, default: true
- Avatar, default: robohash  
  Several others to choose from, pick your flavor; mp, identicon, monsterid, wavatar, retro.
  Where the administrator allows it, you can instead upload your own picture. Choose Upload a picture, and the middle of
  it is used as a square. Remove it to go back to choosing an avatar. When the service requires a subscription, uploading
  needs you to be subscribed, or to belong to a subscribed team or organization.

### Change Password

On the Security tab, select **Update Password**, enter your current password, then the new one twice. Asking for the current password stops
someone who only has your session, such as on a computer left signed in, from taking over the account. Five attempts are
allowed every 15 minutes. You are emailed when your password changes.

Changing your password does not remove passkeys or sign out your other sessions. If you think someone else has access to
your account, use [Password Retrieval](#password-retrieval) (Forgot Password) instead, which removes all passkeys and ends
every session.

An account created from an emailed login link has no password yet, so there is no current password to give. Use
[Password Retrieval](#password-retrieval) to set one.

Through the API, `PATCH /api/auth/update-password` needs `currentPassword` alongside `password1` and `password2`. A wrong
or missing one is refused with `INVALID_CURRENT_PASSWORD`, an account without a password with `PASSWORD_NOT_SET`, and
too many attempts with `RATE_LIMITED`.

### API Access

Create an API key on the External Connections tab to integrate Thunderdome with your tools.

See API Documentation here [Thunderdome API Docs](https://thunderdome.dev/swagger/index.html)

![API Access](img/api-access.png)

![API Key](img/api-key.png)

### Connect an AI agent (MCP)

Unless your instance has turned `feature.mcp` off, the External Connections tab shows the address of its
[Model Context Protocol](https://modelcontextprotocol.io) server and an example client configuration to copy. Put one
of your [API keys](#api-access) in the configuration, and an AI agent can look at your projects, work items, sprints,
releases, reports and teams, your objectives, initiatives, service catalog and incidents, and create and update work
items, as you. It can read and search your wikis, create pages
and change the ones you can write, and read what your teams do in Planning Poker games, retrospectives, storyboards, check-ins and health
checks, but taking part in them stays with people.

Where your instance has [OAuth sign-in](CONFIGURATION.md#oauth-sign-in-for-mcp) turned on, you don't need an API key
for Claude or ChatGPT:

1. Add the server address, such as `https://thunderdome.example.com/api/mcp`, to the app as a custom connector (Claude)
   or a custom app (ChatGPT), and choose OAuth if asked. Clients on the web can only reach an instance that has a
   publicly reachable HTTPS address.
2. Sign in to Thunderdome when the app sends you there.
3. Check the app's details and where you will be sent back to, then choose **Allow**.

![Connect an app](img/connect-app.png)

Command line apps work the same way, signing you in through your browser. For Claude Code, run
`claude mcp add --transport http thunderdome https://thunderdome.example.com/api/mcp`, then
`claude mcp login thunderdome` (or choose it under `/mcp`). For Gemini CLI, run
`gemini mcp add --transport http thunderdome https://thunderdome.example.com/api/mcp`, then `/mcp auth thunderdome`.
These can reach an instance on your own network.

The External Connections tab of your profile lists your **Connected apps**: each one's name, where it redirects to,
when you connected it and when it last used your account. Choose **Disconnect** to end its access straight away.
Disconnect any you don't recognize. The name is the one the app gave itself.

A connection you haven't used for 30 days ends by itself. Resetting your password ends all of them.

An agent can draw diagrams: ask it to diagram a system or a flow, or give it a SQL schema to turn into a data model. It
names the shapes and how they connect, and Thunderdome lays them out. It can list and read the diagrams of a project,
team, department or organization, but not change one that exists, and it asks you before making one.

It can also find and read their [sketchboards](#sketchboards), with the shapes, notes, text and arrows on each, but not
change them.

An agent can also answer questions about the people of your organizations, such as who knows Kubernetes, who could
mentor in it, or who reports to someone. It can find people by skill or role and show a person's title, roles, leads,
reports and skills. It sees what you see in the app: what people hid stays hidden, disabled members are left out, and
no contact details or email addresses are passed on. Where the organization limits who sees the org chart, the agent
gets only the reporting lines you can see. It can't change anything about people.

On the hosted service this needs a subscription of your own, whether or not your organization has one. See [MCP server](CONFIGURATION.md#mcp-server) for the tools and for
what to keep in mind before connecting an agent.

### Connections (premium only)

Connect your accounts in other tools to import your stories to point, or to publish a retro. Jira Cloud, Jira Data Center,
GitHub, GitLab, Forgejo (or Gitea), Linear, Trello, Asana, Azure DevOps, Notion, Confluence Cloud and Confluence Data Center are supported.

On the hosted service this needs your own subscription, or membership of a subscribed Team or Organization. You can
still delete your connections after a subscription ends.

**Add connection** asks for the tool, its address and an access token. The token is tried before it is saved.

- **Jira Cloud:** the address of your site, such as `https://yourteam.atlassian.net`, your account email and an API
  token.
- **Jira Data Center:** the address of your server and a personal access token.
- **GitHub:** `https://github.com`, which is filled in, or the address of your GitHub Enterprise Server (such as
  `https://git.example.com`, or `https://yourname.ghe.com` for Enterprise Cloud with data residency), and a personal
  access token. A fine-grained token needs read access to the **Issues** and **Metadata** of the repositories you
  import from. A classic token needs `repo`, or `public_repo` where the repositories are public. If your organization
  uses SAML single sign-on, authorize the token for it on GitHub. A GitHub connection only reads unless you allow updates, which sending estimates needs: the token must be allowed to write issues (read and write access to **Issues** for a fine-grained token, or the `repo` scope of a classic one).
- **GitLab:** `https://gitlab.com`, which is filled in, or the address of your self-managed GitLab (such as
  `https://gitlab.example.com`), and a personal, project or group access token with the `read_api` scope. Issues are
  only read. To publish retros to a project's wiki, the token needs the `api` scope and at least the Developer role in
  the project, and **Allow Thunderdome to create or update pages** ticked.
- **Forgejo / Gitea:** the address of your instance, such as `https://codeberg.org` or `https://git.example.com`, and an
  access token (in the instance's settings under Applications) that can read issues and repositories. Forgejo and Gitea
  are supported, and Gogs may work for what is read but isn't tested. Connections only read.
- **Linear:** a personal API key, which you make in Linear under **Settings**, **Security & access**. There is no address
  to give, as Linear is only served from `linear.app`, and the key is never sent anywhere else.
- **Trello:** your own API key and a token made for it, used to import boards into projects. At
  <https://trello.com/power-ups/admin> create a Power-Up and generate its API key. Enter the key, then follow **Get a read
  only token from Trello** and paste the token it gives, which lasts 30 days. The key isn't secret, the token is. There is
  no address to give, and Trello connections only read.
- **Asana:** a personal access token, which you make in Asana under **My apps**, **Developer console**, **Create new
  token**. There is no address to give, as Asana is only served from `app.asana.com`, and the token is never sent
  anywhere else. Asana connections only read, and can read what you can see in Asana.
- **Azure DevOps:** the address of your organization, such as `https://dev.azure.com/yourorganization`, or of an Azure
  DevOps Server collection, and a personal access token that you make in Azure DevOps under **User settings**,
  **Personal access tokens**, with **Work Items (Read)**. Azure DevOps connections only read.
- **Notion:** the token of an internal integration, which you make in Notion under **Settings**, **Connections**, **Develop
  or manage integrations**. Share the pages to import with the integration there. There is no address to give, as Notion
  is only served from `api.notion.com`, and the token is never sent anywhere else. Notion connections only read, and are
  used to import pages into a [wiki](#wiki).
- **Confluence Cloud:** the address of your site, such as `https://yourteam.atlassian.net`, your account email and an API
  token. Confluence is used to publish retros, which needs **Allow Thunderdome to create or update pages** ticked so that pages
  can be made.
- **Confluence Data Center:** the address of your server (including its context path, if it has one) and a personal
  access token that can create pages in the spaces you publish to. It also needs updates allowed.

A new connection only reads. Tick **Allow Thunderdome to update issues**, or choose **Allow updates** later, to let
a Jira, Linear, GitHub or GitLab connection send estimates, or a Confluence or GitLab connection publish pages. Estimates can be sent
to Jira, Linear, GitHub and GitLab, and not to Forgejo, Trello, Asana or Azure DevOps.

A connection is yours alone: other people can't use it. A global admin can see that it exists and delete it. The token
is stored encrypted and is never shown again, and API keys can't be used to manage connections.

A connection shows **Reconnect needed** once the tool rejects its token. Use **Replace token** to carry on with the same
connection. Enter the token's expiry date, if it has one, to see a warning in the last 14 days.

_Other integrations coming soon._

### Delete Account

This is the Thunderdome, but you are free to leave. We will erase all data about you.

**This is permanent:** All Planning Poker sessions, retros, storyboards, and orgs/teams directly owned by your account will also
be deleted.

![Delete Account](img/delete-account.png)

## Navigating

The admin, organization, team and project pages share one left navigation. Its items are grouped into labelled sections, always in the same order: Overview, People, Planning, Delivery, Collaboration, Knowledge and Settings. A section shows only when it has something in it, so features turned off for the instance, the scope or the project, and pages you may not use, leave no empty headings.

![Project navigation](img/nav-project.png)

- The top of the navigation names where you are, with the organization, department and team above it as links. The switcher beside the name lists the organizations, teams or projects you can move to.
- Select a section heading to collapse or expand it. Your choice is remembered in this browser, for each kind of page. A collapsed section still shows the page you are on.
- Use the button at the top to shrink the navigation to a rail of icons, which keeps the names as tooltips and labels.
- On a small screen the navigation opens from a button in a bar above the page as a drawer. Escape or the close button closes it.

![Team navigation with the switcher open](img/nav-team-switcher.png)

![Navigation as a rail of icons](img/nav-rail.png)

![Navigation drawer on a small screen](img/nav-drawer.png)

## Writing in the text editor

Descriptions, comments and other long text share one editor.

- Type **/** at the start of a line or after a space to choose a heading, list, checklist, quote, code block, divider,
  table or image. Keep typing to narrow the choices, and press **Escape** to keep what you typed.
- Markdown shortcuts format as you type, such as `#` to `######` for headings, `-` or `1.` for lists, `[ ]` for a
  checklist, `>` for a quote, three backticks for a code block, and `---` followed by a space for a divider.
- A code block can be given a language, which colors it in the editor, and in work item descriptions and comments once
  saved.
- Links can be web or email addresses, or a path within Thunderdome such as `/projects`.

## Planning Poker

In Thunderdome, an agile Planning Poker session is known as a Game.

You can create a game to determine the size of a story, or join one in progress.

New to the practice? The Planning Poker guide at `/guides/planning-poker` explains it, with a worked example.

### Create a Game

![Create Game](img/create-game.png)

- Name
- Team (optional)
- Voting Mode, default: Live  
  Other options; [Asynchronous](#asynchronous-voting). It can't be changed after the game is created. Default Planning Poker
  settings for a team, department or organization can set it.
- Point Range Allowed, default: [ 1, 2, 3, 5, 8, 13, ? ]
- Stories  
  Upload an XML or CSV for stories, or add manually. See note in Stories.
- Point Average Rounding, default: Ceil  
  Other options; Round, Floor.
- Option: Auto Finish Voting, default: true
- Option: Hide Voter Identity, default: false  
  The server leaves out who cast each revealed vote, so names stay hidden for everyone, facilitators included.
- Passcode (optional)
- Leader Code (optional)

### Game

The planning session is real-time, each user chooses the size for the story and votes are shown when everyone has
finished.

If the team agrees, the game is over. If not, then it has just begun!

![Game Session](img/game-session.png)

Under the cards, each player can add a short reason for their vote. See [Discussion notes and reasons](#discussion-notes-and-reasons).

#### Keyboard Shortcuts

Single keys work on the game page while you aren't typing and no dialog is open. Cards are chosen with the arrow keys, so every card can be reached whatever its value.

| Key | Does |
| --- | --- |
| `c` | Move to the cards |
| `Backspace` or `Esc` | Retract your vote |
| `←` `→`, `Home`, `End` and `Enter` or `Space` | Move between the cards and vote |
| `[` `]` | Asynchronous games: focus the previous or next story, `c` moves to its cards |
| `r` | Facilitator: finish voting and reveal the votes |
| `v` | Facilitator: restart voting on the active story |
| `f` | Facilitator: focus the final points, `Enter` saves |
| `s` | Facilitator: skip the active story |
| `n` | Facilitator: add a story |
| `?` | Show the keyboard shortcuts |

### Asynchronous Voting

Let your team estimate in their own time, then meet only to discuss the results. An asynchronous game has three phases,
and the facilitator moves it between them. No emails or other reminders are sent, so share the game link yourself.

1. **Setting up**  
   Add your stories, then open voting, with a deadline if you want one.
2. **Voting open**  
   Players vote on any story in any order, and can change their votes. Nobody sees anyone else's votes. The facilitator
   sees how many stories each player has voted on. The count includes only people who have opened the game, so check
   that everyone you expect is listed. After a deadline passes, votes are no longer accepted until the facilitator
   changes it or closes voting.
3. **Review**  
   Close voting to see every story's results. Stories without agreement are marked for discussion. The facilitator
   assigns points, can revote a story live (which clears its votes), or can reopen voting for latecomers without losing
   votes. Players can change their votes while voting is reopened.

A game that is ended before review can only be cancelled, and its votes stay hidden.

### Affinity Estimation

Size a large batch of stories by comparing them instead of voting on them one at a time. Choose **Affinity Estimation**
as the voting mode when creating the game. The columns are the game's point values in order, plus **?** for stories the
team can't size. The coffee card has no column. The facilitator moves the game through its phases, and nothing ends on
its own.

1. **Setting up**  
   Add your stories, then start sorting. Stories that already have points start in their matching column, the others
   start unsized. Stories added later are unsized.
2. **Sorting**  
   Players and facilitators move cards, by dragging them or with the list on each card. Everyone sees the moves as they
   happen, and a card someone is dragging can't be moved by anyone else. Spectators watch.
3. **Review**  
   Only the facilitator moves cards.
4. **Confirm**  
   Every story gets its column as its points, and the estimates are sent to work items, storyboards and connected tools.
   Unsized stories and those in **?** have their points cleared in the game, while estimates already sent elsewhere are
   left alone.

While sorting, the facilitator can switch between **free sorting**, where everyone moves cards at once, and **turn
taking**. On your turn you place an unsized card, move one that is already placed, or pass. The order is random, late
joiners go to the end, people who have left are passed over, and the facilitator can skip anyone. There is no timer. The
facilitator is prompted to move to review once nothing is unsized and everyone has passed in a row. Hiding voter
identities hides who moved a card, not whose turn it is.

In review the facilitator can put a single card to a normal vote. The board is frozen and votes stay hidden until
revealed, then the facilitator picks the column, with the most common vote preselected. The vote is recorded like any
round and follows the game's auto-finish and vote timer settings.

Organization, department and team settings can make Affinity Estimation the default voting mode, with a default sorting
style.

A card is marked **Contested** after it has moved between columns twice while sorting, each time by someone other than
whoever moved it before. You can reopen a confirmed game to review and confirm again, which updates the points and sends
only the estimates that changed. If you end a game before its first confirm, no points are saved. The summary of an ended
game, and the CSV or markdown export, show each story's column and whether it was contested.

### Stories

This can be a list of Stories, Bugs, Tasks, etc. and serves as a queue for team voting.

**Import Stories** first asks where the stories come from: Thunderdome (work items, another game or a storyboard), a
connected tool, or a file. Only the tools you have a [connection](#connections-premium-only) to are listed. Choose one to
open its import, and **All import options** to go back.

#### Discussion notes and reasons

Record why a round went the way it did:

- **Reason for a vote:** players can type a short reason (up to 280 characters, optional) under the point cards, or next
  to a story in an async game. It is sent with the vote and can be changed until voting ends. Nobody sees it, including
  the facilitator, until the votes are revealed (in async games, in review). Then it is listed with the votes and with
  the story's earlier rounds. With **hide voter identity** the reasons show without names. Retracting a vote removes its
  reason.
- **Why this value:** when saving the points, the facilitator can add a reason for them (up to 500 characters,
  optional). It is cleared when voting on the story restarts, as the points are.
- **Discussion notes:** facilitators can write rich text notes on a story, while voting, after the votes are revealed,
  and after the game ends. Open the story's details, or use the notes under the results.

Notes and the reason for the points are shown to everyone in the story's details. Creating a new game from this one
doesn't carry them over.

#### Estimation aids

![Results with who explains first, vote reasons and a needs more info flag](img/game-results.png)

- **Who explains first:** when the votes are revealed and agreement is under 60%, the results name the lowest and the
  highest vote and who cast them, so they can explain first. With **hide voter identity** it shows only the votes, no
  names. "?" and the coffee card are not counted, nor are spectators.
- **Needs more info:** a facilitator can mark a story as missing information, with an optional note of up to 140
  characters, from the story's details or the discussion panel under the results. The mark shows in the story list and
  in the exports (a note, or a check mark without one). It doesn't stop the story being pointed, and the facilitator
  clears it. Creating a new game from this one doesn't carry it over.

#### Game summary and export

![Game summary](img/game-summary.png)

An ended game shows a **Game summary** above its stories, to everyone in the game: how many stories were pointed,
skipped and not pointed, the total points, the three stories with the least agreement (leaving out those everyone
agreed on) and the three whose rounds took the longest.

**Download CSV** and **Copy as markdown** export one row per story: name, type, reference ID, link, status, final points,
vote distribution (such as `3×2, 5×1`), agreement, number of rounds, time spent, the reason the points were chosen and
what a story needs, when marked.
Facilitators can also export while a game is running, from the game settings menu. The export is built in your browser
from the game you have open.

- **Agreement** is the share of votes on the winning value in the story's last round. Spectators' votes aren't counted.
- **Time spent** adds up the rounds of a story, from when voting started to when it ended. It is left out of async games,
  where rounds last as long as people take to vote.
- **Who voted** is never exported, nor are individual vote reasons or the discussion notes. With **hide voter identity**
  the export is the same, so it can't reveal identities.
- Cells a spreadsheet could run as a formula are written as text.

The game endpoint (`GET /api/battles/{battleId}`) already returns the stories with their votes, earlier rounds and
`voteStartTime` and `voteEndTime`, for anything that needs the raw data. In a game with **hide voter identity**, revealed
votes carry anonymous voter IDs instead of user IDs, and votes from spectators are left out.

#### Clone a game

![Clone Game](img/game-clone.png)

Facilitators can choose **Clone Game** in the game's settings menu, on a running or an ended game.
It asks for a name (the old name with "(copy)" added) and which stories to bring: **only those without points**
(skipped ones included, the default) or **all of them**. The new game takes the point values, rounding, auto finish,
voter identity, vote timer, voting mode and team of the old one, and you are its only player and facilitator. An async
game starts again in setup. Stories keep their details, links, images and the work items they were made from, but lose
their votes, points and timing. The join and facilitator codes, project links and other players aren't copied, so share
the new game's invite link with the team. A game stays in the team only if you are a member of it.

#### Import stories from Jira

Premium feature. Add a [connection](#connections-premium-only) to Jira Cloud or Jira Data Center first.

Choose a connection, then a project. The search can be narrowed by issue type, status (open issues by default),
assignee and words, and the Jira query it makes (JQL) is shown below the choices. To import exact issues, paste their
keys or links into the words field instead. Choose **Edit the JQL** to write the query yourself. The project last used
with a connection is remembered in your browser. Import stories one at a time or with **Import all**. Results are listed
100 at a time. Use **Load more stories** for the next page; **Import all** imports only the stories listed so far.

Facilitators can import. Each story takes the issue's title, key, link, type, priority and description. Everyone in the
game sees them, whether or not they can open the issue in Jira. Images in a description become links to Jira. An issue
already imported into the game isn't added again.

**Include images** copies the images of the descriptions into Thunderdome, so that players see them in the story. It is
off for every import. The stories are added at once, with links, and the images replace them a moment later, using the
importer's own connection. Everyone who can open the game then sees them, **including people who can't open the issue
in Jira**, so leave it off when they may show something others shouldn't see. Images are stored in Thunderdome's
database, up to 5 MB each and 50 MB for a game. They have to be PNG, JPEG, GIF or WebP files on your Jira site. What
can't be copied, or is edited in the story meanwhile, stays as it is. A server can turn this off with
`feature.story_image_import`.

On the create game screen the chosen stories are listed, and are imported when the game is created.

#### Import stories from GitLab

Premium feature. Add a [connection](#connections-premium-only) to GitLab first.

Choose a connection, then search either a project or a group (with its subgroups). Search the project list by name, or
type its full path, such as `group/subgroup/project`, to find one you are not a member of. The search can be narrowed by
status (open issues by default), assignee, labels, milestone and words. The project last used with a connection is
remembered in your browser. Stories are imported one at a time or with **Import all**, as from Jira.

Facilitators can import. Each story takes the issue's title, key (`group/project#12`), link, type, priority and
description. Everyone in the game sees them, whether or not they can open the issue on GitLab. GitLab has no priorities,
so the priority is read from a label such as `priority::high`, `priority::1` or `P1`, and a story without one has none.
Descriptions are GitLab's own rendering of the markdown, with links made absolute, and images become links to GitLab.
**Include images** works as it does for GitHub, for the images uploaded to the issue on the same GitLab.

#### Import stories from Linear

Premium feature. Add a [connection](#connections-premium-only) to Linear first.

Choose a connection, then a team. Search the list by name or key. The search can be narrowed by status (open issues by
default, where open is any state that isn't completed or canceled), assignee, labels, the name of a project, words in
the title or description, and the order. Stories are imported one at a time or with **Import all**, as from Jira.

Each story takes the issue's key (`ENG-123`), title, link, type, priority and description. Linear has no issue types, so
the type is Bug for the label `Bug`, Feature for `Feature` or `Improvement`, Sub-issue for an issue with a parent, and
otherwise Story. The priority is Linear's own: Urgent, High, Medium or Low, and none for no priority. Linear gives
descriptions as markdown, which is shown as formatted text, and images become links. **Include images** works as it does
for GitHub, for the images uploaded to Linear.

#### Import stories from Forgejo / Gitea

Premium feature. Add a [connection](#connections-premium-only) to your Forgejo or Gitea first.

Choose a connection, then a repository. Search the list by name, or type `owner/name` to find a repository you are not
a member of. The search can be narrowed by status (open issues by default), whether they are assigned to you, labels,
milestone and words. The repository last used with a connection is remembered in your browser. Pull requests aren't
listed. Stories are imported one at a time or with **Import all**, as from Jira.

Each story takes the issue's title, key (`owner/name#12`), link, type, priority and description. There are no issue types
or priorities, so the type is Bug or Feature from a label such as `bug`, `kind/bug` or `enhancement`, otherwise Story,
and the priority is read from a label such as `priority/high` or `P1`. Descriptions are the instance's own rendering of
the markdown, with links made absolute, and images become links. **Include images** works as it does for GitHub, for the
images uploaded to the issue on the same instance.

#### Import stories from GitHub

Premium feature. Add a [connection](#connections-premium-only) to GitHub first.

Choose a connection, then a repository. Search the list by name, or type `owner/name` to find a repository you are not
a member of. The search can be narrowed by status (open issues by default), assignee, labels and words, and the search it
makes is shown below the choices. Choose **Edit the search** to write it yourself, in
[GitHub's issue search syntax](https://docs.github.com/en/search-github/searching-on-github/searching-issues-and-pull-requests).
The repository last used with a connection is remembered in your browser. Pull requests aren't listed unless your own
search asks for them. GitHub gives the first 1,000 results of a search, 100 at a time, and allows 30 searches a minute.
Stories are imported one at a time or with **Import all**, as from Jira.

Facilitators can import. Each story takes the issue's title, key (`owner/name#12`), link, type, priority and description.
Everyone in the game sees them, whether or not they can open the issue on GitHub. The type is the issue's GitHub type
where your organization uses them, otherwise Bug for the label `bug`, and a story's type where Planning Poker has it
(Story, Bug, Spike, Epic, Task or Subtask), otherwise Story. GitHub has no priorities, so the priority is read from a
label such as `priority: high` or `P1`, and a story without one has none. Descriptions are GitHub's own rendering of the markdown, with links made absolute. Task list items become ☐ and ☑,
and images become links to GitHub.

**Include images** works as it does for Jira, for the images GitHub holds itself, those uploaded to the issue. An image
of another site, or one GitHub won't give to your token, such as in some private repositories, stays a link.

#### Send estimates back to Jira, Linear, GitHub and GitLab

A facilitator of a game with imported stories can turn on **Send estimates back when a story is pointed**. It is off
for every new game.

Points are sent with the connection of the person who saves them, to the issue the story was imported from. That
connection has to allow updates: choose **Allow updates** for it under [Connections](#connections-premium-only), and use
a token that may edit the issue. Without one, nothing is sent and the story says why.

Thunderdome writes the story points field it finds on the issue. When it can't tell which field to use, choose one; the
choice applies to the game's stories from the same Jira project.

Once an imported story is pointed, the panel lists it and whether its points were sent. Failures that may pass are tried again automatically. Use
**Send** after fixing anything else, or to send points saved before sending was turned on. `?`, coffee and empty points
aren't sent, and sizes such as XL aren't numbers Jira can hold. Jira may notify watchers of the change. Stories
imported before this feature, or added by hand, aren't linked to an issue.

For **Linear** the points go to the issue's Estimate, with the key of the connection's owner. The team has to use
estimates (they are turned on in the team's settings), and the points have to be on its scale: Linear turns down a value
it doesn't have, such as 4 on a Fibonacci scale, and the story says why. Sizes such as XL are sent as the numbers Linear
keeps them as (XS 1, S 2, M 3, L 5, XL 8) where the team estimates in sizes, and are not sent where it doesn't. Half
points and fractions aren't sent either.

For **GitLab** the points go to the issue's Weight, with the token of the connection's owner. The token needs the `api`
scope, and its user the Developer role or higher in the project. Weights are whole numbers, so only whole points are
sent: half points, fractions and sizes such as XL aren't, and the story says so. Nothing is rounded. Weight is a GitLab
Premium and Ultimate feature, so an issue on a Free plan, or of a type GitLab gives no weight, has no Weight to send to.

Choose **Label** as the field instead to send to any plan, and to send what a weight can't hold. The issue gets a label
such as `points:5`, `points:0.5` (for a half) or `points:XL`, made in the project if it isn't there, and the label of
any points it had before is taken off. Other labels are left alone. Nothing is written to a label until it is chosen,
which is the only way to send from a Free plan, as Thunderdome picks the Weight on its own where there is one.

For **GitHub** there is no field for estimates, so choose where the points go. The token needs write access to the repository's issues, and its user triage access or higher. Choose **Label** and the issue gets a label such as `points:5`, `points:0.5` (for a half) or `points:XL`, made in the repository if it isn't there, and the label of any points it had before is taken off. Other labels are left alone. Choose **Comment** and the issue gets a comment saying how many points it was estimated at, which is changed, rather than added to, when the story is pointed again. Only numbers, halves and sizes such as XL are sent.

#### Import stories from Jira XML

Export issues from a Jira search as XML, then choose the file. A server can turn this off with `config.allow_jira_import`.

#### Import stories from a CSV file

The CSV file must include the following fields, in this order. A header row is optional.

_Type,Title,ReferenceId,Link,Description,AcceptanceCriteria_

A server can turn this off with `config.allow_csv_import`.

#### Import stories from Work Items

Where [Projects](#projects) are enabled, a facilitator can choose **Import from Work Items** under **Import Stories** in
a game, then pick work items from any project they can open. See [Planning Poker from Work Items](#planning-poker-from-work-items).

#### Create a Story

- Type, default: Story  
  Other Types: Bug, Spike, Epic, Task, Subtask
- Name
- Reference ID
- Link
- Priority  
  Priorities; Blocker, Highest, High, Medium, Low, Lowest
- Description  
  A full text editor is supplied to provide a detailed description.
- Acceptance Criteria  
  A full text editor is supplied, feel free to use Gherkin statements.

### Users

See who is voting or become a spectator.

### Invite

Send a link for others to join the game.

## Issues from Retrospectives and Storyboards

An action item of a retro, or a story of a storyboard, can be made into a Jira issue. Open it and choose **Create Jira
issue**. This needs a [connection](#connections-premium-only) that allows updates.

Pick the project and issue type, then check the title and description. They start from the action item or story, can be
changed, and are all that is sent, as plain text. Names, assignees, votes and comments are not sent. Retro content can be
sensitive, so read it before sending.

Anyone who can edit the action item or story can create an issue with their own connection. Everyone in the session sees
the issue's key and link, whether or not they can open it in Jira. Creating a second issue asks first.

Nothing is retried automatically. If it isn't known whether Jira made the issue, a note says so: check Jira, then
**Dismiss** the note. Projects that require other fields refuse the issue and say which.

## Work Items from Retrospectives and Storyboards

Where [Projects](#projects) are on, an action item of a retro or a story of a storyboard can be made into a work item.
Open it and choose **Create work item**, then pick one of the projects you are a member of. The project you picked last
is offered first.

- The action item becomes a task and the story a story, in the project's first status, with you as the reporter. The
  action item's first line is its title, a story keeps its name and formatted text as the description. The description
  ends with a link back to the retro or storyboard.
- An action item or story has one work item. **Remove link** takes the link away and leaves the work item as it is, so
  that another can be made.
- The work item's key and status show beside the action item in the retro and on the story's card. They are read when
  the page opens and when someone makes or removes a link, so a status changed in the project shows after the page is
  reloaded. The storyboard also tells how many of its work items are done.
- Everyone in the session sees the key. Only those who can open the project see the status and can follow the key to
  the item, to others the key is all there is.
- Deleting the work item removes the link. Anyone who can change the action item or story can make and remove links.
- An action item's work item can be flagged as [tech debt](#tech-debt) with a checkbox when creating it.

## Retrospectives

Facilitates an agile sprint retrospective.

New to the practice? The Retrospectives guide at `/guides/retrospectives` explains it, with a worked example.

Retrospectives happen in phases. The first phase is the Prime Directive. You may edit or delete the retro at any time.

A retro is made from a template of columns. Besides the five that come with it, Worked/Improvements/Questions,
Start/Stop/Continue, Mad/Sad/Glad, Drop/Add/Keep/Improve and Liked/Learned/Lacked/Longed for, there are Sailboat (wind, anchor, rocks, island),
Starfish (keep doing, less of, more of, stop doing, start doing) and Rose/Bud/Thorn. When you pick one, its columns
are shown under the list, and the templates you used in your latest retros are listed first.

1. Prime Directive  
   While the Prime Directive is shown a facilitator can show an icebreaker, a question for the team to answer out loud
   to warm up. **Show an icebreaker** picks one of 24 at random, **Shuffle** another, and everyone sees it. It is not
   kept: it goes when the retro moves on, and someone who joins or reloads after it was shown does not see it.
2. Brainstorm  
   Add comments. What went well? What needs improvement? I want to ask...
   You can edit or delete your own comments until the facilitator moves on. After that only a facilitator can edit or
   delete any comment.
3. Group  
   Organize comments into topics. Drag and drop to sort. A card someone is holding is marked with their name and can't be
   picked up by anyone else until they drop it, and a group someone is renaming can't be renamed by anyone else.
   Dragging is not the only way: every card has a **Move to…** menu that lists the other groups, and **Remove from
   group** to give a card a group of its own, which works with a keyboard, a screen reader and a touch screen. On a
   touch screen a card is dragged by its grip, or by pressing and holding it, so swiping still scrolls the page.
   Each group shows how many cards it holds. A group with no cards left is removed. A facilitator can merge a group
   into another with **Merge into…**, or **Ungroup** a group so each of its cards but one gets a group of its own, both
   after a confirmation and only during Group.
4. Vote  
   Vote for groups to discuss first.
5. Discuss  
   Talk through the groups, the ones with the most votes first. The facilitator picks the group everyone looks at, and
   it changes on everyone's screen when they move on. A participant can click another group to read it, with a button
   to go back to the one being discussed. The facilitator marks groups as discussed and can move to the next one that
   isn't. Action items can be added while discussing. This phase is optional, see below.
6. Action Items  
   Add Action Items. Grouping and voting are now closed. An action item can have a due date, a day without a time that
   shows as overdue once it has passed while the item is open, and can say which group it came out of: the button
   in the Discuss phase starts one for the group on screen, and the form has a choice of group. If the group is later
   removed from the board, the action item stays without it. Everyone in the retro can comment on an action item with
   the comments button on it, in the Discuss and Action Items phases and on the board of a finished retro, and sees new
   comments as they are made.

   Comments on feedback cards and action items are written in the same rich text editor, and look the same, as the
   comments of work items. **Reply** under a comment to answer it in a thread. Threads go one level deep: a reply
   can't be replied to, and deleting the comment that started a thread deletes its replies too. Select an emoji to
   react, and again to take it back. Type **@** to mention anyone who has joined the retro, whether they are there now
   or not, and the members of its team when it belongs to one. Guests can't be mentioned, as they can't be notified. A
   mentioned person is notified, and so is the author of a comment you reply to, and each is emailed under their **When
   I am mentioned** and **When someone replies to my comment** choices. Only people in the retro or on its team are
   notified, and never yourself. Editing a comment only notifies the people newly mentioned. You can edit or delete
   your own comments, and a facilitator or an admin of the retro's team can edit or delete anyone's.
7. Done  
   The results are listed by category, ready to export or publish to Confluence or a GitLab wiki. **Retro Board** shows the board the retro was run on.
   The results show each card with who wrote it, its reactions and comments, and a **Groups** section with the groups
   by votes, the most voted first, and how many cards each holds. Action items show their comments too. The Markdown
   download, **Copy Markdown** and the print view (**Export PDF**) all carry it. Who wrote a card or a comment is left
   out of a retro that is anonymous. Publishing to Confluence or a GitLab wiki still has the cards and action items only.
   Where the wiki is on, a facilitator of a team's retro who can edit the team's wiki can also **Publish to team wiki**,
   which adds a page of the cards and action items there, without who wrote them.
   Everyone scores how worthwhile the retro was, the return on time invested (ROTI), from 1, the time was not worth
   it, to 5, very much worth it. Each person has one score and can change it. Everyone sees how the scores add up, the
   average and how many gave each, but not who gave which. The result is in the export. A facilitator can **Start next
   retro**, which makes a new retro with the same team, template and settings (votes, visibility, anonymity, discussion,
   time limits and codes) under a name they choose, a trailing number counting up. Feedback and votes are not copied,
   and the team's open action items are listed in its introduction as for any retro of the team. It is not added to
   the projects of the first retro.

![Retrospective](img/retrospective.png)

A retro run by a team lists the team's open action items from its earlier retros on the first screen and in the
Discuss phase. For each, **Done** completes it, **Keep** leaves it open so it is listed again next time, and **Drop**
deletes it for good after a confirmation. Each can also be given assignees and commented on from the list, which shows
more as you ask for it. Nothing is copied, an action item stays in the retro it was made in.

#### Action follow through

The facilitator of a team's retro sees a summary above that list on the first screen: how many action items from the
team's earlier retros are still open and how many of them are overdue. It is left out when nothing is open.

The team's page shows the **Action Follow Through** report under its retros, free like the other reports. It reads the
team's action items as follows:

- **Created** and **Completed** add up the action items of the latest 12 completed retros, with the share completed in
  brackets. The table gives the same for each retro, with its completion rate, so that a trend can be seen over time.
- **Open** is every open action item of the team's retros, whether or not the retro is completed.
- **Carried over** counts the open action items whose retro the team has held another retro after, so the team has
  had a chance to finish them and hasn't. For a retro the table counts those of its own.
- **Overdue** counts the open action items whose due date has passed.
- The list of open action items shows the oldest first, with the retro, how many days they have been open, the due date
  and the assignees. It can be narrowed to one assignee and to one retro, whose choices are the people and retros that
  have open items. It shows at most 200 items.
- Where [Projects](#projects) are on, **Count actions as done when their work item is done** also counts an action
  item as completed when the work item made from it is in a done status that was delivered. See
  [Work Items from Retrospectives and Storyboards](#work-items-from-retrospectives-and-storyboards). The figures count the item whether
  or not you can open its project, but nothing else about it is shown.

The report is also available from the API as `GET /api/teams/{teamId}/retro-follow-through`, and by organization and
department like the team's other retro routes. It takes `limit` (up to 50 retros), `assigneeId`, `retroId`,
`excludeRetroId` and `workItems=true`.

When a retro is completed, an overview of its items and action items is emailed to the registered attendees with an
email address (guests have none), if the instance has SMTP enabled. On the **Notifications** tab of your
[Profile](#profile), turn off the retro choice to stop receiving them. It is on until you turn it off.

#### Publish a Retro to Confluence or GitLab Wiki (premium only)

Add a [connection](#connections-premium-only) to your Confluence or GitLab first, with updates allowed. When a retro is
Done, the facilitator sees **Publish to Confluence/GitLab Wiki** beside the export buttons. Choose the connection, the
space (for GitLab, the project whose wiki gets the page) and, if the page should go under another, its parent page
(search by title), then check the page title, which starts as the retro's name.
**Publish** makes a new page with the feedback of each column, and the action items as tasks with who they are for and
whether they are done, and links to it. The page is made from the retro as it is stored, and what you type is only its
title and place. For GitLab, only projects where the connection's token user has at least the Developer role are listed,
and the token needs the `api` scope (`read_api` can't write). If no projects are listed, check both, and that the
project's wiki is enabled. Confluence and GitLab refuse a title the space already has, in which case change the title and publish again.

#### Keyboard shortcuts for Retrospectives

**?**, or **Keyboard shortcuts** in **Retro Settings**, lists what you can do in the current phase. Keys work when you
aren't typing in a field and no dialog is open, and only offer what you can do with the mouse.

| Phase | Keys | What they do |
|---|---|---|
| Brainstorm | **N**, **1** to **9** | Write in the first column, or the one with that number |
| Brainstorm | **R** | Mark yourself ready, or not ready |
| Every phase after the Prime Directive, except Discuss | **J**, **K**, **↓**, **↑** | Next and previous card or group. The arrows work once one has the focus |
| Every phase after the Prime Directive, except Discuss | **←**, **→** | Move between columns or groups |
| Vote | **V**, **Shift+V** | Add or remove your vote on the focused group |
| Discuss | **J**, **K** | Next and previous group. For the facilitator this brings everyone to it |
| Discuss and Action Items | **A** | Add an action item |
| While writing | **Esc** | Leave the text box |
| Any phase, facilitators | **[**, **]** | Previous and next phase, asking first where the buttons do |

To turn single keys off, for example when you use speech input, edit your profile and untick **Single key shortcuts**.
Guests have no profile to change.

### Create a Retro

- Name
- Team (optional)
- Sprint (optional), when you have [projects](#projects) with sprints. See [Retrospectives of a sprint](#retrospectives-of-a-sprint)
- Join Code (optional)
- Fac. Code (optional)
- Max Group Votes per User, default: 3
- Brainstorm Phase Feedback Visibility, default: Feedback Visible  
  The other option is hidden. It determines if team members can see each other's suggestions. While feedback
  is hidden the server doesn't send what others wrote, only that a card exists, so it can't be
  read from the page or the network. Everyone sees all feedback once Brainstorm is over. Until then others can't
  comment on or react to feedback they can't read, and see only how many comments it has. Authors still can on their own.
- Anonymous feedback, default: on  
  Nobody is told who wrote a card, facilitators included, and the retro shows an **Anonymous** badge. Turn this off and
  each card shows the name of the person who wrote it. The server leaves the author off every card it sends, in
  every phase and in the retro's API response. You still see and can change
  your own cards. Comments and reactions on a card still show who made them, and the people in the retro are listed as
  usual. A facilitator can turn it on or off with **Edit Retro**, and Retro Settings can set the default for an
  organization, department or team.
- Discussion phase, default: on  
  Adds the Discuss phase between Vote and Action Items. Turn it off for a retro that goes straight from voting to the
  action items. Retros created before this was added keep the phases they had. It can be turned on or off with
  **Edit Retro**, except while the retro is discussing, and Retro Settings can set the default for an organization,
  department or team.
- Time limit for the Brainstorm, Group, Vote, Discuss and Action Items phases, in minutes (0 to 59), default: none  
  A phase with a limit shows a countdown to everyone, warns when time is almost up and can be given more time by a
  facilitator. The Discuss limit is given to each group and starts over each time the facilitator picks a group. With
  auto advance on, the retro moves on by itself when the time is up. The Discuss and Action Items phases never move on
  on their own, the facilitator decides when the team is done.

Comments can only be added during Brainstorm and cards can only be moved during Group. The server refuses them in
any other phase.

A facilitator can change these, and whether voters can add more than one vote to a group, with **Edit Retro** at any
time. Lowering the votes per user while voting leaves the votes already cast in place. Anyone over the new limit is told
and can remove votes. Only a facilitator can move the retro to another phase, and going back from Vote or later to
Group or earlier asks for confirmation first, since moving on from Group to Vote clears every vote.

## Sprint Reviews

A Sprint Review is a live session for showing what the team finished and collecting feedback from stakeholders. It is
free, and it works with or without Projects. It is not one of the performance reviews.

### Create a Sprint Review

Create one from **Sprint Reviews** or from a team's Sprint Reviews page. Any team member who isn't a viewer can, and
becomes its facilitator. Items can be typed by hand, picked from work items of projects you can open, or taken from a
sprint: the items done so far of an active sprint, or the done items in the report of a completed one. Dropped items are
left out. Items are copied into the review, so it keeps a record of what was shown.

### Import

A facilitator who isn't a guest can import items into a running review from the same sources as Planning Poker: CSV and
Jira XML files, where the instance allows them, and Jira, GitHub, GitLab, Linear and Forgejo or Gitea through your
connections, which on the hosted service needs a subscription. Items are copied once with a link back to where they came
from, and are not kept in sync. Everyone in the review sees the link; the other tool decides who can open it.

### Join

Share the link. The optional join code, facilitator code and guest accounts work as they do for retros, and an instance
with guests turned off has none. Everyone in the review sees each item's key, title, type and description. Only those
with access to the project get a link to the work item. Comments, attachments and other project data are never shown.
Team viewers can leave feedback, and nothing else.

### Run

Facilitators order the items, choose the one being presented, and mark items shown or skipped. Everyone else follows
along, and can still open other items and comment on them. An item can have a presenter, someone who joined or a typed
name, and a time box with a timer that never moves on by itself. Facilitators can add items, including those of the
sprint finished since it was copied, and remove them.

### Feedback

Leave feedback on an item, or on the whole review. It works like comments elsewhere: formatting, links, links to work
items, retros and other sessions, @mentions, replies and reactions. It shows right away with your name, from the moment
the review is created, so people can comment from the link beforehand. You can edit and delete your own feedback, and
facilitators and team admins can edit and delete any. Those mentioned or replied to are notified.

Feedback on the whole review comes after the items in the list. Those following along are brought to it when a
facilitator shows it to everyone, and when the review is completed.

### Notes

**Notes** opens the facilitator's notes, which everyone can read and facilitators write as formatted text, with links and
@mentions.

### Follow up

A facilitator can turn any feedback into something to do, during the review or after it, with **Follow up**:

- an action item, with people to do it and a due date. In a team's review it joins the team's action items, so it shows
  on the team's page and is carried over into its retros while open. Without a team it stays on the review. Facilitators
  and team members can change it.
- a work item in a project you are a member of, where the instance has Projects.
- an issue in Jira through your own connection, which on the hosted service needs a subscription.

### Summary

A completed review is read-only, apart from follow-ups, and a facilitator can reopen it. It shows the items shown and skipped, their
presenters, the feedback with names and what was made of it, the attendees and the facilitator's notes. Registered attendees are emailed the
summary, which each person can turn off under their profile's email preferences.

### Publish to a wiki

A facilitator can publish a completed review by hand to the team's wiki, or with their own connection to Confluence or a
GitLab wiki, which on the hosted service needs a subscription. Unlike a retro's page, it names who gave each piece of
feedback. It is a copy made at that moment: later changes to the review don't change the page.

AI agents connected over MCP can list and read the Sprint Reviews the person can open.

## Story Mapping

New to the practice? The Story Mapping guide at `/guides/story-mapping` explains it, with a worked example. The guides
are listed by category at `/guides`, and each category has a page linked under Learn in the footer. None needs an account.

Stories are units of work that need to be sized.

### Goals

A goal is a way to group stories.

- Name (optional)

#### Columns

A column is customizable and serves as a way to track stories throughout the goal.

- Title Text (optional)

#### Activities

An **activity** is something a user sets out to do, such as checking out. It heads neighbouring columns of a goal, the
steps it takes, so it is named once and reads as one heading across them.

- **Add** one from a column's menu: choose **Edit**, pick **New activity…** under **Activity** and name it (up to 500
  characters).
- **Add more columns** to it the same way, by picking the activity, or drag a column between two of its columns in the
  column order mode. A column picked into an activity moves next to its other columns.
- **Take a column out** by picking **No activity**, or by dragging it away from the activity. Columns don't need one.
  Moving the only column of an activity, to another goal for example, takes the activity along.
- **Rename** it, **move** it earlier or later with all its columns, or **remove** it with the buttons on its heading.
  Removing an activity keeps its columns. One that loses its last column is removed.

Activities are part of the board's history, snapshots, duplicates, templates, share links and exports. Anyone who can
edit the columns can change them. Over REST, `POST /api/storyboards/{id}/activities` takes a `name` and the
`columnIds` of neighbouring columns in no activity, `PUT` and `DELETE` on `.../activities/{activityId}` rename and
remove one, `PUT .../activities/{activityId}/position` takes the column to `placeBefore` (empty for the end), and `PUT
.../columns/{columnId}/activity` takes an `activityId`, empty for none. A goal lists its `activities` and each column
its `activity_id`.

#### Add Story

A story is a unit of work. Its status is To do, In progress or Done, or one of the statuses of the project the
storyboard belongs to. A story that is done is closed.

- Name
- Link
- Points
- Color
- Status
- Release (once the storyboard has releases)
- Assignee, due date and labels
- Acceptance criteria, notes and dependencies
- Content
- Discussion

#### Story details

A story can carry more than a name and a description. These are all set in the story, and the cards show them as small
badges. Everyone on the storyboard sees the changes as they are made.

- **Assignee** is anyone on the storyboard, or, when the storyboard belongs to a project, anyone who is a member of the
  project. A story assigned to someone who has since left shows as **Former member**.
- **Due date** shows on the card in red once it has passed and in yellow when it is within two days. A story that is done
  is never late.
- **Labels** are labels from a palette that belongs to the storyboard, with a name and a color each. Add one while giving
  a story its labels, or choose **Manage labels** in **Storyboard Settings** to rename, recolor and delete them. Deleting a
  label takes it off every story. A story has up to 10 labels, and a storyboard up to 50.
- **Acceptance criteria** are a checklist. The card shows how many are done.
- **Notes** record a risk, question, dependency or assumption about the story. The card counts each kind. Whoever wrote
  a note, and the facilitators, can remove it.
- **Dependencies** list the stories that have to be done first. The card shows a lock with the number of those that
  aren't done yet, and hovering a card outlines the stories it waits on and the ones that wait on it. A story that is
  scheduled into a release before one it waits on, or that is in a release while that one isn't scheduled, is marked
  with a warning, in the card and the story. A dependency can't be made on the story itself, on a story of another
  storyboard, or in a loop.
- **Attachments** are files kept with the story. They are off unless the server enables them, and then only for people
  with a subscription of their own or through their team or organization, when subscriptions are on. See
  [Storyboard attachments](CONFIGURATION.md#storyboard-attachments).

The **Filters** can also show only the stories of one assignee, or of none, or with one label, and the JSON, CSV and XML
exports include the assignee, due date, labels and criteria.

### Releases

A release is a milestone that stories are scheduled into, across all the goals of a storyboard.

- Name
- Description (optional)
- Target date (optional)

Choose **Releases** next to the view switch to see the storyboard as one lane for each release, with the stories that
aren't scheduled in an **Unscheduled** lane. Drag a story from one lane into another to schedule it, or choose its
release in the story. The story's goal, activity and column are shown above it, and the lanes show the points and the open and
closed stories of each release, and of each goal within it. Switch back to **Goals** to see the board as it was.

To slice the map itself, turn on **Release swimlanes**, the button next to **Compact cards** in the **Goals** view once
the storyboard has releases. Each goal's columns are split into a row for each release, in release order, and a row for
unscheduled stories, so the rows line up across the columns and a column with nothing in a release is left empty there.

- Drag a story into another row to set its release, and into another column as before.
- The **+** at the foot of a cell adds a story in that column with that row's release. It shows when the pointer or the
  keyboard is on it, and always on touch screens.
- The swimlanes are your own view, kept on your device. The picture and PDF exports show them while they are on, and
  people opening a view only link can turn them on too.
- While columns are reordered or selected for deletion, that goal shows its whole columns.

Open **Storyboard Settings** and choose **Manage releases** to add, edit, reorder and delete releases. Deleting a
release returns its stories to Unscheduled. Releases are included in the JSON, CSV and XML exports.

### Finding your way around a large storyboard

The bar under the title helps you keep to the part of a big storyboard that matters to you. Everything here is for you
alone, and other people on the storyboard see the board as they had it.

- **Search** finds stories by their name and content, and marks the matches on the cards. Press **Enter**, or the arrow
  buttons, to jump to the next or previous match. The goal and column it is in are opened if they were collapsed.
- **Filters** show only the stories that have a color, status or persona (of the goal or column) you choose, that have
  points or none, a link or none, are open or closed, or are in a release or unscheduled. **Hide closed** is the quick
  way to leave the finished stories out. The search and filters are kept in the address of the page, so a link to it
  shows the same, and they are still there after a reload. While filters are on, stories can't be dragged, as only some
  of a column is shown. Clear the filters to rearrange them.
- **Collapse** a goal with its arrow, or a column with the arrows in its header, to leave only its name. They stay
  collapsed on that device the next time you open the storyboard.
- **Zoom** the storyboard in and out, and turn on **Compact cards** to fit more of them on the screen. These are
  remembered too.
- **Select stories** (or press `s`) to pick stories from any goal and change them together: set their color or status,
  schedule them into a release, close or reopen them, or delete them. **Select all** takes every story that is shown.
  Everyone on the storyboard sees the changes.
- A **goal** can have a description of up to 1000 characters, set in **Goal Settings → Edit**, which shows under its name for
  everyone. It is kept in templates, snapshots and the JSON and XML exports.

#### Keyboard

Single keys work when you aren't typing in a field and no dialog is open. **Storyboard Settings** has **Keyboard
shortcuts**, which lists them.

| Key | Does |
| --- | --- |
| `f` | Search the stories |
| `l` | Show or hide the filters |
| `h` | Hide or show the closed stories |
| `s` | Start or stop selecting stories |
| `n` | Add a story to the column of the story that has the focus |
| `m` | Choose where to move the story that has the focus |
| `Alt` + `↑` `↓` | Move the story that has the focus up or down its column |
| `Alt` + `←` `→` | Move the story that has the focus to the previous or next column |
| `?` | Show the keyboard shortcuts |

These are the alternatives to dragging. The page also adds them to the command palette (`Ctrl` + `K`) where it has one.

#### Screen readers and right-to-left languages

Stories, columns and goals are named for screen readers, and dragging with the keyboard (`Tab` to a story, then `Space`
or `Enter`) announces what is picked up and where it is put, in the language of the page. A story that is moved with
`Alt` and an arrow or with `m` is announced as well. In a language that is read from right to left, such as Persian,
the board is laid out from the right, and `Alt` + `←` `→` follow what is on the screen: `←` goes toward the left, which
is the next column.

### Sending stories to Planning Poker

Facilitators can take the stories of a storyboard into a Planning Poker game to estimate them. Choose **Send to Planning
Poker** from the menu of a goal or a column, from the icon on a release lane (or the **Unscheduled** lane), or from
the bar that appears while you **Select stories**. The dialog offers a new game, named after what you are sending, or
a game you already facilitate.

- A new game uses the point scale of the storyboard, or the default scale when it has none, and allows every point of
  the scale. It belongs to the storyboard's team when you are a member of it, and to the storyboard's project when it has one. Change its settings in the game.
- The stories are added in the order of the storyboard, with their name and content, and their acceptance criteria as
  the story's criteria. A story the game already has from the storyboard isn't added twice. At most 100 stories are sent
  at once, and stories that a brainstorm still hides can't be sent.
- Cards that were sent show a link to the game. When a story is finalized in the game, its points are written to the
  card, and everyone on the storyboard sees them. If someone changed the card's points since it was sent, the final
  points replace them. Points that say nothing about size (`?`, a coffee) and points longer than a card holds are left
  out.

Each goal and release also shows a progress bar: the points of its closed stories over all of its points. Stories
without numeric points are left out, and where none of the stories have points the bar counts closed stories over all
stories. The work item a story is linked to shows its key and status on the card.

Sending is also available as `POST /api/storyboards/{storyboardId}/poker` with the story IDs and either a `gameId` or
the `name` of a new game. It needs the Planning Poker feature to be on.

### Running a workshop

Facilitators open **Storyboard Settings** and choose **Workshop** to run a session with the people on the storyboard.
A bar under the title shows what is going on to everyone. The workshop controls are only for facilitators, and they are
only available through the page, not the REST API.

- **Countdown timer.** Start a timer of 1, 3, 5, 10 or 15 minutes, or of a length of your own (10 seconds to 4 hours).
  Everyone sees the time left, even if they join late, and is told when the time is up. The timer is kept with the
  storyboard, so a reload doesn't lose it.
- **Pause editing.** While editing is paused only facilitators can change the storyboard. Everyone else sees why, and
  can still look around and zoom. Resume editing from the bar or from the workshop.
- **Brainstorm mode.** Stories added while it is on are hidden: their author sees them, everyone else (the facilitator
  too) only sees a placeholder, and the details are not sent to their browsers. The bar counts the hidden stories, and
  **Reveal** shows them all at once. Turning the mode off doesn't reveal them.
- **Dot voting.** Start a round with up to 20 dots for each person (5 by default). People put dots on the stories that
  matter most, several on one story if they like, and take them back while the round is open. The counts, and which
  stories have them, stay hidden until the facilitator reveals them. Once revealed, anyone can **Sort by votes** for
  themselves, and the facilitator ends the round, which clears the dots.
- **Share my view.** A facilitator who turns this on takes everyone who has **Follow the facilitator** on to where they
  are scrolled and zoomed to. People can turn following off for themselves.
- **Who is editing.** A pencil on a card shows that someone else has the story open. While someone drags a card, it
  stays in place for everyone else, dimmed and outlined with a move icon, until it is dropped, and no one else can move
  it meanwhile. The hold is let go of if the person stops renewing it for 10 seconds or leaves. This, and the shared view,
  are only passed on between the people who are there, and are not kept.

The timer, the pause, the brainstorm and the dots are kept in the database with the storyboard, and need no
configuration.

### Personas and journeys

Personas are added to a storyboard from **Storyboard Settings → Personas**, and to a goal or a column from its menu. Add
a set at once from a **persona template**.

- **Filter by persona.** The filter bar lists the personas of the storyboard. A story belongs to the personas of its
  column and of its goal. Choose **No persona** to see the stories whose column and goal have none, alone or together
  with personas. The choice is kept in the address like the other filters (`persona=none`).
- **Columns with no persona.** Once a storyboard has personas, a warning icon marks the column headers that have none,
  neither on the column nor on its goal. It is only a hint, and it is only shown to you.
- **Journey rows.** Facilitators open **Storyboard Settings → Journey and templates** and turn on **Show the journey
  rows**. Under the headers of every column appear four rows: **Step**, **Emotion** (from 1, unhappy, to
  5, happy), **Pain point** and **Opportunity**. Each is a short text of up to 500 characters, and emotion and pain
  point can say which persona they are about. Everyone on the storyboard can write in them, and they follow the editing
  pause of a workshop. Turning the rows off hides them without losing what was written, and deleting a column deletes
  its cells. The rows are off by default. The journey once had an **Activity** row too; what was written in it became
  [activities](#activities), with neighbouring columns that had the same text under one.

### Storyboard templates

A **storyboard template** keeps the structure of a storyboard without its stories: its goals, activities and columns,
their default colors, the color legend, the personas, and whether the journey rows are shown.

- **Start from a template.** **Create Storyboard** offers a **Start from** list. Three templates are built in and free
  for everyone: **Story map**, **User journey** (with a Customer persona and the journey rows on) and **Impact map**.
  Storyboards of a team also see the team's templates and those of its organization. A color legend picked in the form
  is kept; otherwise the template's is used. The same field, `templateId`, is accepted by the REST calls that create a
  storyboard.
- **Save as a template.** A facilitator opens **Storyboard Settings → Journey and templates → Save as template** and
  chooses where to keep it: the storyboard's **team**, its **organization** (when the team belongs to one), or
  **everyone** (instance admins only). Saving for a team or organization needs its admin.
- **Manage templates.** Team and organization admins list and delete their templates under **Settings → Storyboard** of
  the team or organization, and instance admins under **Admin → Storyboard Templates**. Deleting a template doesn't
  change storyboards that were made from it. A team's departments use the team's own scope, as persona templates do.
- When subscriptions are enabled, team and organization templates are a subscription feature, as persona templates are.
  The built in templates and the ones admins keep for everyone are always free.

Over REST: `GET /api/storyboard-templates` (built in), `GET /api/teams/{teamId}/storyboard-templates/available`
(everything a team's new storyboard can use), and `GET`, `POST` and `DELETE` on `.../storyboard-templates` for the
`/api/admin`, `/api/organizations/{orgId}` and `/api/teams/{teamId}` scopes. A `POST` takes the `storyboardId` to
save, a `name` and a `description`.

### The story template

A story can follow the "As a …, I want …, so that …" shape. In a story whose description is empty, **Start from the
story template** puts it in the editor, with the persona filled in when the story's column and goal have exactly one.
Facilitators can also turn on **New stories start from the story template** in **Storyboard Settings → Journey and
templates**, which fills it in for every story that is opened while it is empty. The description stays rich text, and the
setting is off by default.

### Story comments

Each story has a discussion, written in the same rich text editor as work items.

- **Reply** under a comment to answer it in a thread. Threads go one level deep: a reply can't be replied to. Deleting
  the comment that started a thread deletes its replies too.
- **React** to a comment with an emoji. Select the emoji again to take your reaction back.
- Type **@** to mention someone. You can pick people who joined the storyboard and, when it has no join code, the
  members of its team and project. They are notified, and so is the author of a comment you reply to.
  A mention or reply shows in the person's [notifications](#notifications-and-invites) and, when an admin has turned on
  emails, is emailed under the person's **When I am mentioned** and **When someone replies to my comment** choices.
  Only people who can open the storyboard are notified, and never yourself.
- A facilitator or an admin of the storyboard's team can edit or delete what others wrote. Comments from before this
  feature are kept as they were.

### Links to a story

A story has its own link. **Copy link** in the story (beside its name) copies an address ending in `?story=<id>`, and
opening it shows the storyboard with that story open. The link is used once and then dropped from the address bar. The
notifications and emails about a mention or a reply in a story use it too. A story that was deleted or archived since
simply isn't opened, and people still need access to the storyboard.

### Wiki pages, diagrams and sketchboards

A story can link to the material that supports its details, such as a requirements page, a flow diagram or a UI
sketch. Open the story and choose **Link** under **Links**, then pick from what you can open, whatever it belongs to. A
story has at most 20 links, and titles open in a new tab.

- Anyone who can edit the story can link and unlink: viewers can't, and while editing is paused only facilitators can.
  Links on the storyboard as a whole, above the board, are still managed by facilitators.
- A link grants no access. People who can't open what is linked are only told how many links they can't open.
- A story card shows how many links its story has.
- A story linked to a work item also lists that item's wiki pages, diagrams and sketchboards, which can't be removed
  from the story.
- A story hidden during a brainstorm shows its links only to its author.
- Copying or moving stories to another storyboard and duplicating a storyboard carry the stories' links, and so does
  sending a story to a Planning Poker game, whose story gets them.
- **Used in** on a wiki page, diagram or sketchboard names the storyboard and the story.
- Public share links and email summaries leave these links out.
- Only the kinds that are turned on for the instance are offered and shown.

Over REST, use `/api/storyboards/{id}/stories/{storyId}/links`, and `GET /api/storyboards/{id}/story-link-counts` for how
many each story has.

### Importing stories from a file

Facilitators choose **Import** in the storyboard menu to add stories from a CSV, JSON or XML file, such as one exported
from this storyboard or made in a spreadsheet. **File format** in the dialog opens an example of each.

- A **CSV** has a header row naming its columns, in any order: `goal`, `column`, `story`, `points`, `closed`, `color`,
  `link`, `release`, `assignee`, `due`, `labels`, `criteria` and `activity`. Only `goal`, `column` and `story` are
  needed. A new column is put in the activity its row names; a column already on the board stays as it is. Rows that
  name the same new activity for columns that aren't next to each other make separate ones, as an export does. Labels
  and criteria are separated by semicolons, and a criterion starts with `[x]` when done or `[ ]` when open.
- A **JSON** file can be the JSON export of a storyboard, or a list of rows with the CSV column names. The export names
  releases, labels and people by id, so a person is only found when the export lists them, which the JSON export leaves
  out; write an `assignee` by name to import one.
- An **XML** file is read in the shape of the XML export: `storyboard`, `goal`, `column` and `story`, with `link`,
  `labels` and `criteria` inside a story. A story names its release and assignee, as in the export.
- It **adds to the board**. Nothing that is there is changed or removed. A goal, column, label or release is matched by
  its name, ignoring case, and a goal, column or label that isn't found is created. Releases and people are never
  created: a name that matches no release, or an assignee who isn't on the storyboard or who matches several, is left
  off the story with a warning.
- **Preview** reads the file and shows what would be added, and the rows that can't be, without changing anything. A row
  without a story name or goal or column, or with a name over 256 characters, is an error, and while there is one the
  import can't run. Values that can't be used, such as an unknown color, a link that isn't `http` or `https`, a date
  that isn't valid, points over 8 characters, or more than 10 labels on a story or 50 on the board, are warnings: the
  story is added without them.
- A file holds up to 1000 stories, and up to 4 MiB. The import is all or nothing, and everyone on the storyboard sees
  the result at once. It shows in **History** as an import.

Over REST, facilitators `POST` rows to `/api/storyboards/{id}/import` with `dryRun` to preview.

### Exporting as an image or to PDF

**Export** also makes a picture of the board. **PNG Image** draws the goals, columns and stories as they are, and
downloads it. **Print or PDF** opens the print dialog with the board laid
out for paper, where you can choose **Save as PDF**. Nothing is sent to the server, and the board is not changed.

### Duplicating a storyboard

Facilitators choose **Duplicate storyboard** in the storyboard menu to make a copy under a name of their own, and are
taken to it. The copy has the goals, columns, stories with their points, colors, links, labels, criteria, due dates and
dependencies, the releases, personas, color legend, point scale and settings. It does not have people (assignees, who
joined), comments, attachments, the history or snapshots, archived stories, the join and facilitator codes, or links to
projects. The copy belongs to the same team when you are on it, and you are its facilitator. Over REST, `POST
/api/storyboards/{id}/duplicate` with an optional `name`.

### Copying and moving stories to another storyboard

Select stories (or press `s`) and choose **Copy or move** to send them to another storyboard that you facilitate, or to
another column of this one when copying. Choose its goal and column; the stories go to the end of the column in the
order they have now.

- Labels and releases are matched by name, and the target gets the labels it lacks, in their colors. A story keeps its
  assignee when the person is on the target, and its project status when both storyboards belong to the same project.
- Points, color, link, due date, criteria and comments, with their replies and reactions, come along.
- A **copy** makes new stories and leaves the originals, their attachments and their dependencies as they are. A
  **move** keeps the stories themselves, so their attachments and links to Planning Poker stay with them, and lets go of
  dependencies on stories that stay behind.
- Stories that the board has archived can't be sent, and a storyboard's labels stay within the limit of 50.

Over REST, `GET /api/storyboards/{id}/transfer-targets` lists where stories can go, and `POST
/api/storyboards/{id}/stories/transfer` takes `targetStoryboardId`, `goalId`, `columnId`, `storyIds` and `move`.
### History, snapshots and the archive

**Storyboard Settings → History** has three tabs.

- **Activity** lists what people did on the storyboard, the latest first, for everyone on the board: who added, moved,
  changed, archived or deleted what. It shows names and short values such as a color or points, never the text of a
  description or a comment, and the names of stories a brainstorm still hides stay blank until they are revealed.
  Repeated edits of one story by one person within a minute are one entry. The log is kept for 30 days, which
  `config.storyboard_history_days` changes (a value of `0` turns the log off).
- **Snapshots** (facilitators) saves the goals, columns and stories as they are, under a name, up to 20 per storyboard.
  **Restore** puts the storyboard back to a snapshot for everyone on it: stories that still exist keep their comments
  and attachments and go back to where and what they were, stories deleted since come back, and stories, goals and
  columns added since are removed with what was on them. A person who has since been deleted is left off what they
  were assigned to. Save a snapshot first if you may want to return to how the board is now.
- **Archive** lists the stories that were archived. **Archive** (in a story's menu, or on the bar when you select
  stories) takes a story off the board and out of Planning Poker without deleting it, **Restore** puts it back where it
  was, and **Delete forever** removes it for good. **Delete** on a story stays permanent.

**Undo** and **redo** (the arrows in the toolbar, `Ctrl`/`Cmd` + `Z` and `Ctrl`/`Cmd` + `Shift` + `Z`) take back your
own moves of stories, archiving, and changes of a story's color, points and status. They belong to the page you have
open and start empty when you open the board, and they don't touch what other people did.

### Persona fields

- Name
- Role
- Description

### Color Legend

A palette is provided so that you can choose to apply meaningful colors to story cards.

#### Edit Legend

This is where you can define what each color means.

![Color Legend](img/color-legend.png)

### Create a Storyboard

- Name
- Team (optional)
- Passcode (optional)
- Facilitator Code (optional)

## Sketchboards

A sketchboard is a freeform board for whiteboarding and rough wireframes. Organizations, departments, teams and projects
each have their own, under **Sketchboards** in their sidebar. Drawing on them is free, and they are on unless the `feature.sketchboard`
setting is turned off, see [Configuration](CONFIGURATION.md). Admins can
[hide them](#hide-features-you-dont-use) where they aren't used.

### Who can use them

- Anyone in the organization, department, team or project can create sketchboards, draw on them and rename them.
- Project viewers, and everyone in an archived project, can only look.
- Whoever made a sketchboard, and the admins of what owns it, can delete or move it.

### Find and organize

- **Search** looks in names, descriptions and what is written on the boards.
- The star marks a favorite. Favorites are your own, and viewers can mark them too.
- **Labels** adds, renames, recolors and deletes labels, for those who can draw. Edit a sketchboard to choose its labels,
  up to 20. A team, department or project also sees the labels of what is above it, and each can have 100.
- **Clone** copies a sketchboard, with its pictures and labels, to any project, team, department or organization you can
  draw for, the one it is in too.
- **Move** takes it there instead. It is for whoever made it and the admins of what owns it. Labels the new owner doesn't
  see are dropped. Cloning or moving fails when the pictures don't fit the destination's image allowance.

### History and versions

**History** on a board lists who changed it and when. One person's changes made close together are one entry: after five
minutes without any, or once an entry covers half an hour, the next starts another. **View** shows the board as an entry
left it, and **Restore** takes it back there, which is itself an entry you can go back from. The last 100 entries are
kept.

**Versions** keeps the board as it is now, with an optional note. A published version never changes, and can be viewed
and restored. A board can have 100. Anyone who can draw can publish and restore; viewers can look.

Cloning a board starts the copy without the history and versions of the original. Moving a board takes them along.

### Comments and watching

**Comments** opens the threads beside the board. With one element selected, a new comment is about it, and the element is
marked with the number of comments in its open threads; otherwise it is about the whole board. Reply, mention people with
`@`, react, add images, and resolve a thread when it is done. Writers edit and delete their own comments, and admins of
the owner can delete any. Viewers can read them.

**Watch**, in the board's **…** menu with its versions and history, tells you of new comments and published versions, in the app and by email as your notification settings say.
You are also told when someone mentions you or replies to you.

### Compare and sign-off

In **Versions**, **Compare** shows two states of the board side by side: two published versions, or a version and the
board as it is now. What was added, removed, changed or moved is outlined and listed.

**Sign-off** asks people who can open the board to approve a published version. Writers choose who to ask and whether
all of them or a number must approve. Those asked, viewers too, approve or request changes with a note. They are told in
the app and by email, as is whoever asked when they decide. Anyone requesting changes holds the approval back. A writer
can take back a request not yet answered; only an admin of the owner can remove someone who has decided.

### Templates

A new sketchboard can start blank, from a built-in template (web page wireframe, mobile wireframe, flowchart, mind map,
or a board with columns) or from a saved one.

Admins of an owner save a board as a template with **Save as template** on the board, and rename or delete them under
**Templates** above the list. Saving needs a subscription where the instance requires one; the built-in templates don't.
Those below an owner see its templates. A template keeps the canvas color and everything drawn, and each owner can have
50.

### Draw

| Tool | Key | What it does |
|---|---|---|
| Select | V | Move, resize and rotate. Drag over several to select them together, or Shift+click to add one. |
| Hand | H | Move around the board. |
| Rectangle, diamond, ellipse | R, I, O | Drag to draw one. |
| Arrow | A | Drag to draw one. An end dropped on a shape or note stays attached to it, see [Lines and arrows](#lines-and-arrows). |
| Line | L | Drag to draw one. |
| Draw | D | Draw freehand, with pressure from a pen. |
| Text | T | Click and type. |
| Sticky note | N | Click to place one and type. |
| Components | C | Pick a piece of an interface, then click to place it, see [Components](#components). |
| Frame | F | Drag around a part of the board to name it. Moving the frame moves what is wholly inside it. |
| Lasso | Q | Draw around elements to select those wholly inside. |
| Bucket fill | B | Click a shape, a sticky note or a closed pencil loop to color it. |
| Laser pointer | K | Point with a red trail that fades. Others see it in your color, and nothing is saved. Viewers can use it too. |
| Eraser | E | Drag over what you want to remove. |

- Double click a shape, note or frame to write on it.

Select something, or pick a drawing tool, to open the properties on the board. They change what is selected, and what you
draw next. Only those that apply are shown. A sticky note is yellow, as in diagrams, until you choose another color.

| Property | Choices |
|---|---|
| Stroke color and background color | The colors of diagrams, or a custom one. For sticky notes the stroke color is the text color |
| Font family, size and alignment | For text and sticky notes: handwritten, sans-serif, serif or monospace; four sizes; aligned across, and down on notes |
| Stroke width | Thin, bold or extra bold |
| Stroke style | Solid, dashed or dotted, for shapes, lines and arrows |
| Sloppiness | Clean, sketchy or cartoon, for shapes, lines and arrows |
| Edges | Sharp or rounded, for rectangles and diamonds |
| Arrow type | Straight, curved or elbow. Lines are straight or curved |
| Start and end arrowhead | None, open arrow, triangle, circle, diamond or bar, the middle three filled or outlined. An arrow starts with none and ends with an open arrow |
| Opacity | 10 to 100 percent |

With something selected you can also:

- Move it between layers: to the back, down one (Ctrl+[), up one (Ctrl+]) or to the front. Add Shift to the keys to go
  all the way. One step goes past the next element that overlaps it.
- Duplicate (Ctrl+D) or delete it, group it (Ctrl+G, ungroup with Ctrl+Shift+G) or lock it. A locked element can't be
  moved, changed or erased until someone unlocks it; click it to select it.
- Give it a link (Ctrl+K) to a web or email address. Click the mark at its corner to open it.

- **Canvas background** colors the board for everyone.
- **Full screen** gives the board the whole window. Press Escape, with nothing selected, or the button to leave.
- Ctrl+C, Ctrl+X and Ctrl+V copy, cut and paste, also from one sketchboard to another. Ctrl+D duplicates.
- Hold Shift while rotating to turn in steps of 15 degrees.
- Scroll to move around, and pinch or hold Ctrl while scrolling to zoom.
- Ctrl+Z undoes and Ctrl+Y redoes. Delete removes what is selected.

### Lines and arrows

Drag either end of a selected line or arrow to move it. To change the way between the ends, use **Edit arrow** or **Edit
line** in the properties, double click it, or press Ctrl+Enter. Press Escape or click elsewhere when you are done. A
locked one can't be edited.

- Straight and curved: drag the dot in the middle of a stretch to add a point, and drag a point to move it. Click a point
  and press Delete to remove it. The two ends stay.
- Elbow: it runs across and down only, and finds its own way out of and around the shapes it is attached to, though not
  around anything else. Drag the dot in the middle of a stretch to move that stretch, and use **Reset route** to go back
  to the automatic way. Turning an elbow arrow also routes it afresh.

The points stay where they are as the shapes an arrow is attached to are moved.

### Components

Button, text input, checkbox, dropdown, form, card, list, table, navigation bar, dialog and image placeholder. Each is a
group of ordinary shapes and text, in your language, that you can ungroup and change.

The component stays picked, and the list open, so each click places another. Pick another tool, press the component
again or press Escape when you are done.

### Pictures

Add a PNG, JPEG, GIF or WebP image of up to 5 MB with the image button, by pasting it or by dropping it on the board.
Pictures count towards the images of the project, or of the owner's wiki for a team, department or organization, even
where the wiki is turned off: 200 MB, or 100 MB without a subscription where the instance requires one. A picture no
board or other page uses is removed. Adding pictures needs the `feature.project_image_uploads` setting.

### Export and import

**Export** saves the board, or only what is selected, as a PNG or SVG picture, with or without the canvas color, or as
JSON. **Print or PDF** opens the browser's print, which can save a PDF. **Export** and **Import** are in the board's
**…** menu, and in the toolbar when the board fills the screen.

**Import**, on an open board, adds what a JSON export holds to it. **Import** above the list of sketchboards makes a new
board from one. The pictures travel inside the file, so a board can be moved to another owner or instance.

The JSON is versioned, and an import accepts only a version it knows:

```json
{
  "schema": "thunderdome.sketchboard",
  "version": 1,
  "name": "Checkout",
  "background": "blue",
  "elements": [{ "id": "a1", "type": "rect", "x": 0, "y": 0, "w": 120, "h": 80, "angle": 0, "z": 1, "style": "sketchy" }],
  "images": { "<image id>": "data:image/png;base64,..." }
}
```

`name`, `background` (gray, blue, yellow or pink) and `images` may be left out. `elements` are as the
[API](swagger/swagger.yaml) describes a sketchboard element.


### Link and attach

A link can also lead to something in Thunderdome. In the link panel (Ctrl+K), choose **Or link to something here** and
pick a work item, service, diagram or another sketchboard of the board's owner, or of a project under it. Only what you
can open is offered, and whoever follows the link needs access to what it leads to. A link to another sketchboard keeps
working after that board is moved.

On a project's work item, **Add sketchboard** attaches a sketchboard of that project. The item also lists the project's
sketchboards with a shape linking to it. Moving a sketchboard out of the project takes it off its work items.

### Show on wiki pages

In a wiki page, insert the **Sketchboards** block and choose a board and one of its published versions. It can show
boards of the wiki's owner and of what is under it that you can open. The page keeps showing that version until you
choose another. Readers who can't open the board are told that it can't be shown.

### Public links

Admins of what owns a sketchboard can choose **Public link** in the board's **…** menu to let anyone with the link view a
published version, without signing in: a chosen version, or always the latest. Links to pages in Thunderdome are left
out; web and email links stay. Comments, history and who made the board aren't shown. **Stop sharing** ends the link, as
does moving the board. Creating a link needs a subscription where the instance requires one. Instance admins can lock
public sharing of a board. The `feature.sketchboard_public_links` setting turns public links off, see
[Configuration](CONFIGURATION.md).

### Work together

Changes are saved as you draw, and everyone with the sketchboard open sees them.

- You see where others are pointing, what they have selected, and what they are dragging or drawing before they let go.
- While someone moves, resizes or writes on an element it is theirs: it is outlined with their name, and no one else can
  change it until they are done. It is freed if they disconnect, or after about a minute of doing nothing. This is apart
  from **Lock**, which lasts until someone unlocks it. Selecting an element doesn't hold it.
- Undo and redo reverse only your own changes, and leave what someone else has changed since.
- Click a name in the corner of the board to follow where they are looking. Move the board to stop.
- Viewers of a project see all of this, without being able to change anything.

An organization, department, team or project holds up to 200 sketchboards, and a sketchboard up to 5,000 elements.

## Risk register

Each Project, team, department and organization has a list of the things that might go wrong, under **Risks** in its
sidebar. Risks are not work items, so they don't show up in backlogs, sprints or progress counts, and the register works
without Projects. It is free, and on unless the `feature.risks` setting is turned off, see
[Configuration](CONFIGURATION.md). You can also [hide it](#hide-features-you-dont-use) where it isn't used.

A risk needs a title, a likelihood and an impact, each from 1 to 5:

| Rating | Likelihood     | Impact   |
|--------|----------------|----------|
| 1      | Rare           | Minimal  |
| 2      | Unlikely       | Minor    |
| 3      | Possible       | Moderate |
| 4      | Likely         | Major    |
| 5      | Almost certain | Severe   |

Its score is the likelihood times the impact: **Low** from 1 to 4, **Medium** from 5 to 12 and **High** from 15 to 25.
It can also have a description, an owner, a response (avoid, mitigate, transfer or accept), a mitigation plan and a
review date.

The list is sorted by score, under a 5x5 heat map counting the risks in each cell. Select a cell to see only its risks,
and again to see them all. Open risks are shown, and **Show** also lists the closed ones. **Needs an owner** shows the
risks with no owner, or whose owner no longer has access.

### Risks from below

The register of an organization, department or team also lists the risks of the departments, teams and Projects below
it, as far as you can already see them. A team's list takes in the Projects it owns, not those it only takes part in.
**From** says where such a risk is registered, and leads there to change it. The heat map counts whatever the list shows,
and **Owned here only** leaves the risks from below out.

### Move a risk

Open a risk and select **Move** to send it to another team, department, Project or the organization itself, within the
same organization. You see the places you administer. An owner who has no access at the new place is removed.

### Link the work that reduces a risk

Where the instance has Projects, open a risk and select **Link work item** to add the work that reduces it. A Project's
risk links that Project's items; a team's, department's or organization's links items of the Projects it holds or takes
part in, that you can open. Linked items someone can't open are only counted for them. A work item lists the risks it
mitigates under **Mitigates risks**. Those who can edit the risk can link and unlink. Moving a risk removes the links
the new place doesn't allow, and you are warned first.

### Link initiatives

Where the instance has Projects, open a risk and select **Link an initiative**, or open an initiative and select
**Link a risk**. An initiative links the risks of its owner and of what is below it. From the risk, those who can edit it
link and unlink, choosing from the initiatives they can open; from the initiative, admins of its owner do. Each side
shows only what you can open, and the risk says how many initiatives are hidden from you. Moving a risk removes the links
the new place doesn't allow, and you are warned first.

### Risks behind "At risk"

When you check in to an objective, post a roadmap update or save an initiative as **At risk**, pick the open risks behind
it, or add one. The check-in or update shows them to the people who can view those risks. On an initiative they are kept
as its linked risks.

### Attach files

Where the instance has risk attachments turned on, those who can edit a risk can attach files and images to it, of the
same types and sizes as [work item attachments](CONFIGURATION.md#attachments). Anyone who can view the risk can download
them. Who attached a file, or those who manage the register, can remove it, and deleting the risk deletes its files.
They count toward storage. On the hosted service this needs a subscription.

### Score history

A risk keeps each change of its likelihood or impact, with who made it and when, and says whether the score has gone up
or down since the last one. Anyone who can view the risk sees it. History starts from when this was added, with the
rating each risk had then.

### Discuss a risk

Open a risk to comment on it, reply to a comment, react to one or mention someone with @. Anyone who can see the risk can
comment, except viewers. You can edit and delete your own comments, and admins of where the risk is can delete others'.
The owner is notified of new comments. Comments move with the risk, and what rolled up is commented on where it is
registered.

### Watch a risk

Open a risk and select **Watch** to hear about it without owning it. Anyone who can see the risk can watch it, viewers
included, and **Stop watching** ends it. Watchers are told of new comments, changes to its likelihood or impact, and when
it is closed or reopened. Someone who can no longer see the risk is no longer told.

### Label risks

Labels group risks by theme, such as security, supplier or staffing. Admins define them under **Manage labels** on a
register, each with a name and a color. A register offers its own labels and those of what is above it: a team's
department and organization, and a Project's team, department or organization. A label is changed or deleted only on the
register that defines it, and deleting it takes it off every risk.

Those who can edit a risk choose up to 10 labels for it. The **Label** filter narrows the list and the heat map to the
risks with a label. Moving a risk removes the labels that aren't offered where it goes, with a warning beforehand.

### Raise a risk from a Retrospective or Story Mapping

Select **Create risk** on a retro item, or on an open storyboard story, to add it to a register without typing it again.
The title is filled in from the item. You choose the likelihood, the impact and the register, out of those you can add
risks to. The risk shows **Raised in**, a link back to the retro or story, only to people who can open that session. This
works without Projects.

### Import and export

**Export CSV** saves the risks the register lists, closed ones and those from below included.

Select **Import CSV** to add risks from a file, as those who can add risks by hand. The first line names the columns:

| Column | |
|---|---|
| Title, Likelihood, Impact | required, the ratings as numbers from 1 to 5 |
| Description, Mitigation Plan | optional |
| Response | optional: `avoid`, `mitigate`, `transfer` or `accept` |
| Owner | optional, the name of someone who can own a risk there |
| Review Date | optional, as `2027-05-01` |
| Labels | optional, names of the register's labels, separated by semicolons |
| Status | optional, `Closed` adds the risk and closes it |

Other columns are ignored, so an exported file can be imported. Rows that can't be added are listed with the reason, and
the rest are saved. Importing adds risks; it doesn't update those already there.

### Notifications and review reminders

You are told in the app, and by email when you choose to be emailed about what is assigned to you, when:

- someone makes you the owner of a risk
- an open risk you own reaches its review date. Without an owner, whoever added it is reminded.

Changes to risks you watch follow your preference for emails about what you watch.

Each review date is reminded once; set another to be reminded again. Closed risks and the risks of archived Projects
aren't reminded, and no one without access is told.

### Who can do what

- **See** risks: the members of the team, department or organization, viewers included, and the admins above it. A
  Project's risks are seen by everyone who can open the Project. Being in a team or department below doesn't add access.
- **Add, edit, close and reopen**: any member of a team or Project who isn't a viewer. In departments and organizations,
  only admins.
- The **owner** of a risk can edit and close it, wherever it is.
- **Manage labels**: admins of where they are defined.
- **Watch** and **export**: anyone who can see the risks.
- **Delete**: admins of where it is, and whoever added it.
- **Move**: someone who administers both where it is and where it goes.

An owner is an active member of the team, department, organization or Project, or an admin above it. Viewers can't own
risks. An owner who leaves or is disabled stays on the risk, marked as no longer having access, until someone changes
it. Deleting their account leaves the risk without an owner.

Closing a risk records when and by whom, and can be undone. Deleting a Project, team, department or organization
deletes its risks. Project templates don't copy risks. Each team, department, organization and Project keeps up to
1,000 risks, and an archived Project's risks can only be read.


## Teams, Organizations, and Departments

![Organizations](img/orgs.png)

Teams can be simple, or they can be within Organizations and Departments.

### Organizations

![Organization](img/organization.png)

#### Create Organization

- Name

#### Organization page

The Organization page shows where you fit, what is happening and what needs attention. Each card is left out when it
has nothing to show.

- **Set up your organization**, for organization admins only, lists the steps of creating departments, creating teams,
  inviting people, setting up single sign-on and adding roles (or giving members theirs), each linked and marked done
  from what the organization has. Steps for what isn't available to it are left out. It goes away once every step is
  done, or when an admin dismisses it, which dismisses it for all admins.
- **This week** shows the organization's holidays in the next 30 days, the shoutouts shared with the organization in the
  last 7 days, and the open review cycles you take part in.
- **Needs attention**, for organization admins only, counts what awaits them and links to where it is resolved: pending
  invites, expired ones (kept for 30 days), members on no team, teams with no admin, credentials that have expired or
  expire within 60 days (while organization profiles are on), and onboardings in progress. Disabled members aren't
  counted.

#### Exporting people

Organization admins can download a roster for planning, audits or an HR handover with **Export people** on the
Organization page. It is free, and it is a zip of CSV files. It is not a backup and can't be imported.

| File | One row for each | Holds |
|------|------------------|-------|
| `members.csv` | Member | Status, permission role, organization roles (primary first), job title, start date, bio, ask me about, and a column for each contact and about field |
| `teams.csv` | Department or team membership | The department or team, the permission role in it, status, and whether they are a member of the organization |
| `reporting-lines.csv` | Current lead | The lead, their role, and whether it is the primary lead. Ended lines are left out |
| `skills.csv` | Person and skill | Level, mentor and wants to learn |
| `certifications.csv` | Record | The columns of the [certification export](#importing-and-exporting-skills-and-records) |

Every file has the person's user ID, email and external ID, so that the files can be joined.

The export holds what organization admins see in the app, so **contact details that members have hidden, and fields only
admins can see, are included**. Take care with where you keep the file.

- A bio, ask me about line or skills list that a member has hidden is left out. Hidden certifications are left out
  unless an admin added or verified them.
- A job title is given where the [People Directory](#people-directory) shows it, so only for those who share theirs.
- Disabled members are marked **Disabled** and have no job title, bio, ask me about line, start date or skills.
- People on a team who aren't members of the organization are in `teams.csv` only.
- Guests and pending invitations are left out.
- While organization structure is off there are no organization roles or reporting lines. While organization profiles
  are off there are no start dates, bios, ask me about lines, skills or certifications.

An organization has one export at a time. Through the API it is
`GET /api/organizations/{orgId}/people/export`.

#### Organization webhooks

An organization can tell another system, such as an HR tool or your own service, when its people change. Admins add a
webhook on the organization's settings page, under **Outbound webhooks**: enter the address (http or https), tick the
events and copy the signing secret, which is shown once.

![Organization webhooks](img/organization-webhooks.png)

| Event | Sent when | Also carries |
|---|---|---|
| `member.joined` | Someone becomes a member of the organization | |
| `member.left` | A member leaves, is removed or deletes their account | |
| `member.disabled`, `member.enabled` | A member is disabled or enabled in the organization. Disabling someone in one department or team only sends nothing | |
| `member.roles_changed` | The roles a member holds, or which one is primary, change | `roles`, with `from` and `to` lists of `roleId` and `primary` |
| `member.reporting_line_changed` | Who a member reports to, or is supported by, changes | `leads`, with `from` and `to` lists of `leadId`, `roleId` (left out once the role is removed), `kind` (`reporting` or `support`) and `primary` |

The body is JSON with the `event`, when it was noticed (`createdAt`), the `organization` and the `member`, both by ID
only. No names, contact details or review data are sent; look them up with the API. Someone who joins with roles or a
lead already set also sends the events for those, with an empty `from`.

The server looks for changes every ten seconds, however they were made, so a change that is undone before it looks sends
nothing. Changes made while an organization has no webhook turned on are never sent.

Signing, headers, retries, the delivery log, **Send test** and turning off a failing address work as for
[outbound webhooks](#outbound-webhooks) of projects, with up to 10 per organization. They need the organization's
subscription when subscriptions are on, and `feature.project_outbound_webhooks` on. The API is
`/api/organizations/{orgId}/outbound-webhooks`.

#### Organization SSO

Organization admins can let members sign in through the organization's own identity provider (OpenID Connect) from
the organization's settings page. On the hosted service this needs a subscribed organization.

1. Register Thunderdome as an application with your identity provider, using the redirect URI shown on the settings
   page, then enter its issuer URL, client ID and client secret. The secret can't be read back, only replaced.
2. Add your email domains and publish the DNS TXT record shown for each, then select **Verify**.
3. Select **Test sign in** and sign in at your identity provider. SSO can only be turned on after a test passes, and
   again after the issuer or client changes.
4. Turn SSO on. People with an email in a verified domain then see **Sign in with SSO** on the login page.
5. Optionally require SSO for your domains. Choose an organization admin who has a password and two-factor
   authentication as the break-glass account, which can still sign in if the identity provider is down.

People who already have a Thunderdome account link it from their profile, under **Organization SSO**, while signed in.
New people get an account the first time they sign in, with the lowest organization role. When SSO is required,
people who haven't linked yet are asked to link the next time they sign in with their password. The settings page
shows how many haven't.

An organization can verify several domains for one identity provider. Each subdomain is added and verified on its
own. When your email domain changes, verify the new domain too and keep the old one until everyone has linked: an
account under the old domain can link an identity under the new one, as long as no other account uses the new
address. To finish, the member opens a link Thunderdome emails to the account's old address, in the same browser, so
the old addresses must still receive mail and the server must send email. The account keeps its own email until the
member changes it in their profile.

To move to another identity provider, turn SSO off, change the issuer URL, client ID and client secret, and test
again. Each member then confirms their email once, from a link sent to it, the first time they sign in through the
new provider. This needs the server to send email.

Turning SSO off ends the sessions that came through it. API keys created in those sessions keep working unless you
also choose to revoke them.

Instance admins have an **Organization SSO** page in the admin sidebar. It shows whether the feature is available on the
instance and, if not, why; and every organization with SSO set up: whether it is on or required, its identity provider,
domains and linked accounts. If an organization is locked out, for example when its identity provider is down, an
instance admin can **Stop requiring** SSO (which also clears its break-glass admin) or **Turn off** SSO. These only
turn things off, need a signed-in session rather than an API key, and are recorded in the organization's SSO audit log
as `admin_action`.

#### SCIM Provisioning

With SCIM 2.0 your identity provider adds, updates and disables members itself. It needs organization SSO turned on
and a verified domain, and on the hosted service a subscribed organization.

1. On the organization settings page, under **SCIM Provisioning**, select **Create token**. The token is shown once.
2. In your identity provider, set the SCIM base URL shown there, with the token as the bearer token.
3. Run a sync at the provider. Nothing changes yet.
4. Select **Preview changes**, check the list, then **Apply changes**. From then on changes apply as they arrive, and
   are checked again every 15 minutes. If the provider sends something new after the preview, preview again.

**Who is matched.** A member is taken over when their organization external ID is the one sent, or when their email is
in a verified domain. Other members are listed and left alone. Someone in a verified domain with no account gets one,
and uses it by signing in through SSO. Anyone else gets an ordinary invitation and has to accept it. People added by
SCIM get the viewer organization role.

**Disabling and deleting.** A user set inactive is [disabled](#disabling-members) until the provider sets them active.
A SCIM delete disables at once and removes the member after 30 days. Accounts are never deleted. Sessions and API keys
end for accounts that SSO or SCIM created. The last admin and the SSO break-glass account are never disabled. A member
an admin removes isn't added back.

**Large changes wait.** Once a day of changes would disable or remove at least 5 members and over 10% of them, those
wait under **Waiting for approval** until an admin approves them. Accounts SCIM made in the last day don't count
toward the members.

**Departments, titles and managers.**

- A department is matched to yours by name. None are created, and the preview lists the names with no match. Moving
  to another department also leaves the teams of the old one.
- The provider's job title replaces the organization title.
- The provider's manager replaces the member's primary lead, and the old line stays in the history. No manager sent
  changes nothing. Support lines are left alone. This needs organization structure to be on.
- A manager who holds no organization-wide reporting role is given the one you pick. Without one, their lines aren't
  set. A reporting line can grant access to reviews and feedback, so the page shows what the chosen role grants.
- What the provider keeps is read only in Thunderdome: change it in the identity provider.

![The first sync preview](img/scim-provisioning.png)

**Rotate token** replaces the token at once. **Turn off SCIM** ends provisioning and leaves members as they are. Each
change is listed in the SCIM audit log. The endpoints are under `/api/scim/v2`, and are in the API documentation.
Groups aren't supported.

### Departments

![Department](img/department.png)

#### Org Roles

![Org roles](img/org-roles.png)

An organization's **Org Roles** page lists the positions its members can hold, such as CTO, Engineering Manager or
Mentor. Roles are separate from member titles and from admin access. Members can see the list; organization admins add,
edit, reorder and remove roles. Every organization starts with a default set that it can change freely.

Each role has:

- Name, shown as typed, and an optional group
- Kind: **Reporting** roles form the organization's reporting lines, **Support** roles (such as Mentor) are
  relationships outside them
- Whether it can request feedback, can write reviews, and which released reviews it sees: none, those of direct
  reports, or of everyone below (not available to support roles)

The review settings take effect once performance reviews are available.

![Choosing a member's org roles](img/org-member-roles.png)

**Giving members roles.** On the organization's **Users** page, admins choose the **Org Roles** button beside a member
and tick as many roles as apply. One is the primary role, shown beside the member's name in the users list and
directories, where members can't hide it. A title is shown on a member's profile, while org roles drive reporting and
reviews. When the member has no title, you can also use the primary role as their title; setting a title never gives
anyone a role. Roles are removed when a person leaves the organization.

Removing a role that members hold asks whether to give them another role instead.

#### Reporting Lines

![Reporting lines](img/org-reporting.png)

The **Reporting Lines** page records who reports to whom. Organization admins select one or more members, choose who
they report to and which of that person's org roles applies. Lines can cross departments and teams.

- A **reporting** role makes a reporting line. Each person has one primary line, the first one by default, and any
  others are secondary. Lines can't loop, and nobody can report to themselves
- A **support** role, such as Mentor, makes a support link. These are listed separately and two people may support each
  other
- **Direct reports** counts everyone with a reporting line to a person, **Everyone below** follows primary lines only
- A line ends when the lead no longer holds its role or either person leaves the organization. Removing a role with a
  replacement of the same kind moves its lines to the replacement. A role with lines can't change kind
- People at both ends of a change get a notification, and admins are told when a lead leaves
- Every role and line change is logged. Organization admins see the whole log, department admins the changes about
  people in their departments

Ended lines are kept as history. In the organization's **Settings**, admins can switch **Org Structure** off, which
hides roles and reporting lines and keeps what was recorded.

#### Department Roles

![Department roles](img/department-roles.png)

Every department uses all of the organization's roles, including later additions and changes. A department can add roles
of its own on top, from **Org Roles** on the department's page.

Department admins add, change and remove their department's roles, give them to its members and set reporting lines
under them. They can't change organization roles or reuse their names, and only organization admins can let a department
role write or read reviews. A department role's lines only reach people in that department, and a primary lead set
outside the department stays.

Someone leaving a department loses its roles and the lines under them. Adding an organization role whose name a
department already uses offers to merge them, first showing who would gain review access.

In a CSV file a department role is named like any other; the people in the row must be in that department.

#### Importing Reporting Lines

Organization admins can set up roles and reporting lines from the **Reporting Lines** page.

**Export CSV** downloads every member with an email address or external ID, one row for each of their leads. **Import
CSV** reads the same columns:

| Column     | Meaning                                                                        |
|------------|--------------------------------------------------------------------------------|
| Email      | The member's account email. A row needs this or an External ID                 |
| Name       | Ignored, it is there to help you read the file                                 |
| Roles      | Role names separated by semicolons, the first becomes their primary role       |
| Lead email | Who they report to, or are supported by                                        |
| Lead role  | The role the lead holds for this line                                          |
| Primary    | `yes` to make this their primary lead                                          |
| External ID | Matched first, then Email. A row whose two are different people is rejected   |

Every other column whose name matches a [contact field](#contact-details) sets that detail. Empty cells change nothing,
and columns that aren't contact fields are listed and ignored.

Choosing a file first shows what would change and every row that can't be saved, such as an unknown person, a loop or
a lead without the role. Nothing is saved until the whole file is right. An import adds and changes, it never removes
roles or reporting lines. Each affected person gets one notification. Files can have up to 2000 rows.

**Suggest from teams** offers a starting point: people without a primary lead, listed under the admins of their teams.
Choose the role and accept the ones that are right.

Nothing is synced from single sign-on or HR systems.

#### Org Chart

![Org chart](img/org-chart.png)

In an organization's, department's or team's **Directory**, choose **Org Chart** to see the reporting lines as a tree.
Open a person to see who reports to them, search for someone to jump to them, or choose **Show me**. Each person shows
their roles, who they report to and who supports them. Secondary lines are marked, and people without any reporting
line are listed under **Unassigned**. Department and team charts show their own people and the line above them.

Everyone in the organization can see the chart. Admins can limit it in **Settings** under **Org Structure**: members
then see their own leads and direct reports, and department admins their departments' people and the line above them.
The limit applies to the **Reporting Lines** page too.

#### Create Department

- Name

### Teams

#### Latest games, retrospectives and storyboards

The team page shows the latest five Planning Poker games, retrospectives and storyboards of the team. When there are more, **View all** opens
the full list of that type, paginated, at `/team/{teamId}/games`, `/team/{teamId}/retros` or `/team/{teamId}/storyboards`
(under the organization and department path for teams in them). The same lists are read from the team API with `limit` and
`offset`, and the response `meta.count` holds the total.

#### Create Team

- Name

#### Add User

- User Email
- Role  
  Admin, Member or Viewer

#### Viewer role

Organizations, departments, teams and projects each offer a **Viewer** role for people who should follow along without
taking part, such as stakeholders. A viewer sees what a member sees and can't create, change or delete anything.

- In a team, viewers can't create or join in games, retrospectives or storyboards, check in, comment, give kudos or
  answer health checks. They can open the team's sessions to watch. They aren't among those taking part, and are listed by name under
  **Watching** for everyone in the session to see.
- In a project, viewers can't change work items, sprints or releases, comment or add sessions. They can watch and
  export work items.
- The most specific role applies. Someone who views an organization but is a member of one of its teams takes part in
  that team. A role on a project itself applies over the role from its team or organization.
- Admins of a team's department or organization stay admins, whatever role they have in the team.
- Being a viewer limits what the role gives, not what anyone with a link can do. Planning Poker games, retrospectives and storyboards
  that you don't view, such as another team's, stay open to you as before, and so do the ones you join signed out as a
  guest.

#### Disabling members

Disable someone who is away, instead of removing them, to suspend their access without losing their data. Whoever can
remove a member can disable and enable them, with the buttons beside them on an organization's, department's or team's
**Users** page. You can't disable yourself, or the last admin.

- Disabling in an organization covers its departments, teams and projects. In a department it covers its teams and
  projects. In a team it covers that team and its projects.
- Their membership, roles, profile, skills and project roles are kept, but give no access until they are enabled again.
  Enabling lifts the disable at that level. One set lower down stays.
- Admins of a level above the one someone is disabled at keep their authority over it, though they are still marked
  disabled there and left out of its pickers and check-ins.
- They lose the games, retrospectives and storyboards of what they are disabled in, including ones they joined before.
  **Boards without a join code stay open to anyone with the link**, so they can still watch those.
- Reporting lines to and from them are kept but grant nothing: no reviews, shared private feedback or 1:1s.
- They aren't offered in the directory, org chart, skills matrix, assignee pickers or mentions, aren't notified, and
  aren't waited on to check in. They are marked **Disabled** in member lists and where they are already assigned.
- While disabled they can't be added or invited, to projects there either, and earlier invites can't be resent.
  Enable them instead.
- In an organization, disabling and enabling are recorded in the structure log on the **Reporting Lines** page.

Through the API, `PUT` on a member's `/users/{userId}/disabled` path disables them and `DELETE` enables them.

#### Shoutouts

Public praise for the people you work with, for every team, department and organization, teams outside an organization
included. It is free.

![Shoutouts](img/shoutouts.png)

- **Shoutouts** on [My Growth](#my-growth) shows everything from your own teams, departments and organizations, newest
  first. Each team and organization also has a **Shoutouts** page in its side navigation, and a department links to
  one from its page.
- To give one, choose who to **Share with**, add one or more people from it, and say what they did, in up to 500
  characters of plain text. You can praise anyone there but yourself. Everyone in that team, department or
  organization sees it, and nobody else.
- React with an emoji.
- Daily [check-in](#checkins) kudos show in the feed too, marked **Check-in kudos**. They stay visible only to their
  own team, and are changed on the check-in page.
- The author and admins can delete a shoutout. Admins who aren't members find what to moderate on the team's,
  department's or organization's Shoutouts page.
- If you are praised, **Hide my name** removes your name from it for others, and **Show my name** puts it back. Once
  everyone praised has hidden theirs, only they and the author still see it,
  and admins on the team's, department's or organization's page so they can still delete it.
- [Viewers](#viewer-role) can read shoutouts and hide their own name, but not give, react or delete.
- To turn shoutouts off, uncheck them under [Visible Features](#hide-features-you-dont-use). Unlike other features,
  nothing of them is then shown or accepted, the API included, for that level and everything under it. What was given
  is kept and comes back when they are turned on again.

#### Review Templates

Organization, department and team admins build the questions for reviews under **Review templates**.

- Start from a starter (SOIA, SBI, Start/Stop/Continue, self review or upward review) or a blank template.
- A template says which reviews it is used for (self, reporting line, peer, upward and project), and has a rating scale
  of 3 to 5 labeled points.
- Each question has a heading, a statement above the answer, an example answer, an answer type (text, rating, rating and
  text, single choice or multiple choice), whether it is required or hidden from the person reviewed, and the reviews
  that ask it. Questions can be reordered.
- **Preview** shows the template as each kind of review would. Text answers allow formatting only, with no images or
  uploads.
- A team sees its department's and organization's templates, and a department its organization's. Only the owner's
  admins change them.
- Each save keeps the earlier version.
- On the hosted service saving your own templates needs a subscription. Without one they can still be read and deleted.
- Turn **Reviews** off in an organization's, department's or team's settings to hide the templates.

#### Peer Reviewers

When a cycle runs peer reviews, each person it covers names who reviews them. Open **My work**, then **Peer
reviewers** under the cycle.

- You can name up to the number the cycle sets (3 by default) from anyone in the organization, except yourself and the
  lead who approves your list.
- Each person shows how many peer reviews they already have. Someone at the cycle's limit (5 by default) can't be
  chosen.
- Your reporting lead approves or declines the names. You can remove a name until it is approved. If no one leads you,
  your names are approved at once.
- Once approved, the review appears in that person's **My reviews**.

Your reporting lead is whoever writes your reporting line review in the cycle, or otherwise whoever your reporting lines
say could. Leads see a notification and a count under **My reviews** when names are waiting. A name stops waiting, and
frees its place, if either person leaves or the peer becomes your lead. Cycle owners see the names still waiting and can
approve them, or add a peer reviewer to a cycle directly, past both limits.

#### Writing Reviews

**My reviews**, under **My work**, lists the reviews you write with their due dates, and the overdue ones first.

- Answers allow text formatting only, with no images or uploads.
- **Save draft** keeps your answers for later. Only you can read them. Leaving the page saves what you typed, and an
  older copy open elsewhere can't overwrite a newer one.
- **Submit** needs every required question answered, and locks the review.
- Late reviews are accepted until the cycle is closed. Nothing else in the app is blocked.
- You are reminded by notification 3 days before a review is due, and once when it is overdue.
- The reminders are also emailed, one for each cycle and due date however many reviews you have, under **When I am
  assigned to a work item**. Email needs SMTP and `config.item_email_notifications`, and goes only to verified
  addresses. The email names the cycle and links to **My work**, and says nothing of whom you review.
- When an account is deleted, its submitted reviews of others are kept without the author's name, and its
  unfinished ones are removed or left empty to be reassigned.

#### Review Cycles

Organization, department and team admins run periodic reviews of their own people under **Review cycles**. Teams outside
an organization can't run them. Cycles are free.

- A cycle has a name, a period (quarter, mid-year, year or custom) with its dates, a template, and the reviews it runs
  (self, reporting line, peer, upward), each with its own due date.
- The questions are copied when the cycle is set up, so later template edits don't change them. Starters are free to
  use; on the hosted service starting from your own saved template needs a subscription.
- Who reviews whom comes from the reporting lines. Each person reviews themselves, leads review their reports where
  their org role allows writing reviews, and people review the leads they report to. Support roles and department roles
  write only if an organization admin allows it for the role. Viewers and guests are left out.
- Upward reviews are only offered for leads with at least 3 reports in the cycle. With a starter that asks nothing of
  them, they ask the upward review starter's questions.
- Peer reviewers are not set up with the cycle.
- The pairings stay as they were when the cycle started. Whoever runs it can remove them, and add those the reporting
  lines allow. Nobody changes who reviews themselves, or is shown who reviews them upward.
- Organization admins name each cycle's HR reviewers, who may include themselves. People taking part see the names
  under **My work**.
- A cycle shows who reviews whom and how far along they are, never what anyone wrote. Progress of single upward
  reviews isn't shown.
- Whoever runs a cycle can give an unsubmitted reporting line review to another lead the reporting lines allow, who
  starts it afresh.
- No HR reviewer can be added once a review has been submitted.
- Closing a cycle stops all writing and changes to who reviews whom, and it can be reopened. A cycle with a submitted or released review can't be deleted,
  nor can such a review be removed. Removing an unsubmitted one discards its draft. A cycle of a department or team that is deleted stays with
  the organization.
- Turning **Reviews** off stops new cycles there. People in a department with reviews off are left out of new cycles,
  as reviewers and as the people reviewed.

#### Review Results

![Review results](img/review-results.png)

Nothing written in a cycle can be read by the person it is about until they are given it. Being an organization admin
or running a cycle shows no content.

- Whoever runs a cycle chooses **Release results**, which can't be undone. Reporting leads can then share their own
  people's results, one person at a time, and the cycle shows who hasn't. People with no reporting lead get theirs at
  once.
- **History:** choose a name in **Review history for** to see one person's reviews, newest period first. It lists only
  what you can open.
- **Export my reviews** saves your shared results as a CSV file, as you see them on screen. Do it while you are still a
  member: leaving ends your access.
- **Review results** on [My Growth](#my-growth) lists whose results you can open. Those waiting for you to share are also
  under **Results to share** on **My work**. Who can:
  - **The person reviewed**, once their results are shared. They see their self and reporting line reviews, without
    questions marked as hidden from them, and peer and upward reviews without names.
  - **Their reporting lead**, who sees who each peer was.
  - **Others linked to them**, after release, where an organization admin lets their org role see released reviews, of
    direct reports or of everyone below along primary reporting lines. A department's role reaches only its
    department. Peer reviews have no names for them.
  - **The cycle's HR reviewers**, at any time, about everyone but themselves. Each time they read is logged.
- Upward reviews never carry names, for anyone.
- Reviews without names are only shown from 3 responses, as they were at release, in no particular order. Later
  answers are kept but not added.
- The person reviewed can **Acknowledge** their results, which means they have read them, not that they agree, and can
  attach a response that is kept with the review.
- Whoever runs a cycle can **Reopen** a submitted review for its author to change, while the cycle is open.
- Leads linked after a cycle was set up can share its results but don't read them, or see who the peers were, unless
  an organization admin chooses **Allow earlier reviews** on the **Reporting Lines** page. Admins can't choose it for
  themselves, and the choice is logged. A former lead keeps only the reviews they wrote.
- Reviews stay with the organization. Someone who leaves can no longer read them, and deleting an account takes its
  name off what it wrote about others.

![One person's review history](img/review-history.png)

#### Review Reports

- **Completion:** an open cycle shows whoever runs it how many reviews of each kind are submitted, in progress, not
  started and overdue, and under **Still to write** who has reviews left. It shows nothing of what was written. For
  upward reviews only the number submitted is shown.
- **Rating spread:** a cycle's HR reviewers, and no one else, open it from the cycle under **Review results**. It counts
  the ratings of each rating and competency question, by kind of review. A group with fewer than 3 people rated is not
  shown, and reviews of any of the cycle's HR reviewers are left out. Upward ratings appear only after release, and only
  those about people with at least 3 responses. The reading is logged.
- Both are free. Turning **Reviews** off ends them.

![Completion report](img/review-completion.png)

![Rating spread](img/review-ratings.png)

#### Project Peer Reviews

Project admins start a peer review under **Peer reviews** in the project's menu, at any time: at the end of the work,
at a milestone or at a release. A closed (archived) project that has had none suggests it. Project reviews are free
with the starter templates, and work for teams outside an organization. On the hosted service your own project review
templates need a subscription.

- Everyone on the project reviews themselves and everyone else: its own members, its team and the teams taking part,
  up to 50 people. Viewers and guests are left out, as is anyone outside the organization that owns the project. The
  project admin can remove pairs, and put them back until release.
- **Anonymous** is chosen when it starts and can't be changed. The person reviewed then sees peers' answers combined,
  without names, only from 3 responses; self reviews don't count and always carry a name. Their reporting lead still
  sees names. Peers are told which applies before they write.
- **Release results** gives everyone theirs at once. After that, results are read as in other reviews, by the person
  reviewed and those whose org role allows it. There are no HR reviewers, and running the review shows no content.
- Outside an organization, leaving the project's teams ends access. Turning **Reviews** off for the organization,
  department or team stops new project reviews.

#### Company Values

Organization admins keep a list of up to 50 values under the organization's **Settings**. A shoutout shared with the
organization, or one of its departments or teams, can carry up to five of them. Choose a value on a shoutout, or in the
**Value** list, to see only its shoutouts. Renaming a value renames it everywhere; removing one takes it off the list
while shoutouts keep it, and adding the same name again brings it back. Values are free. Teams outside an organization
have none, and each organization, department or team can turn **Company values** off, which hides them there.

#### My Growth

**My Growth** in the menu under your picture brings your feedback and development together, for registered users:

- **Feedback**: [private feedback](#private-feedback), [shoutouts](#shoutouts) and, once you have any,
  [review results](#review-results)
- **Conversations**: [1:1s](#11s)
- **Development**: [goals](#personal-goals), [growth](#growth) and [competencies](#competencies), each shown when an
  organization of yours offers it

Each card gives a short overview:

- **Private feedback**: the latest received, and how many requests wait on you. Looking at the page marks nothing as read
- **Shoutouts**: the latest about you, leaving out any you hid
- **1:1s**: the next meeting, or the last where none is planned, open talking points and action items, and requests
  waiting on you
- **Goals**: the goals whose period you are in, with their progress
- **Growth**: the open action items of your plan
- **Review results**: the most recent cycle

Goals, growth and competencies belong to an organization, so if you are in several you pick one for the page.

Where the command palette is available, it goes to My Growth and, once you type their names, to each of these pages.

#### 1:1s

Members of an organization hold regular conversations under **1:1s** on [My Growth](#my-growth). A 1:1 repeats weekly, every two
weeks or monthly, or happens once.

- **Starting one:** two people where one reports to, or is supported by, the other start at once. Anyone else in the
  organization gets a request to accept.
- **Meetings:** both add agenda topics and action items, and either can tick them. Marking a meeting **Held** plans the
  next one of a repeating 1:1. Unfinished actions carry over. Each person also has a private note nobody else reads.
- **Talking points:** bring a goal, growth action, shoutout or piece of private feedback that both of you can already read. Feedback
  counts only once each of you has written or opened it.
- **Privacy:** only the two people can read a 1:1. Admins and others up the reporting line cannot.
- **Ending:** when a reporting link between you ends, even for a 1:1 you had agreed to, both can still read past meetings and neither can change them; a new lead
  starts with a new 1:1. Leaving the organization ends your access.
- 1:1s are free. Each organization, department or team can turn **1:1s** off, which hides them until turned on again.

![1:1](img/one-on-one.png)

![1:1 list](img/one-on-one-list.png)

#### Competencies

**Competencies** on [My Growth](#my-growth) shows what an organization expects of each of its roles.

- **Library:** organization admins define competencies, each with up to 10 described levels. A level a role expects
  can't be removed until the role stops expecting it.
- **Roles:** organization admins set the level each role expects. Department admins set it for their department's own
  roles.
- **Reading:** every member of the organization sees the library and can look at any role, their own first.
- Competencies are free. Each organization, department or team can turn **Competencies** off for its people.
  Organization admins can still manage them unless the organization turned them off. Role expectations are
  hidden while the organization has roles and reporting lines switched off.

- **Related skills:** a competency can list up to 10 skills from the [Skill Catalog](#skill-catalog), each with an
  expected level or none. It informs only, and changes no rating or profile. Pending and retired skills can't be added,
  and those already listed stay. Merging catalog skills carries over, keeping the higher level. Hidden while profiles
  are off. Through the API, send `skills` as a list of `skillId` and `level` when saving a competency; leaving it out
  keeps them.

  ![A competency with its related skills](img/competency-skills.png)

![Competencies](img/competencies.png)

![Competencies for an admin](img/competencies-admin.png)

#### Growth

**Growth** on [My Growth](#my-growth) shows where you stand against your organization's [competencies](#competencies), and your
growth plan.

- **Ratings:** rate yourself on each competency. Each person you report to, or are supported by, whose role allows
  writing reviews can add theirs beside it.
- **Compare:** pick any role to see the level it expects next to both ratings. Yours is picked to begin with.
- **Growth plan:** actions with an optional competency, due date and note. You and those who can rate you can add and
  tick them off; finished ones stay listed under **Completed**.
- **Skills:** an action can point at a catalog skill, and then shows who offers to mentor it: members who marked
  that on their [profile](#skills-on-profiles) and share their skills. Merging catalog skills carries over. Hidden while
  profiles are off. Through the API, send `skillId` when adding an action.

  ![A growth action showing who offers to mentor its skill](img/growth-skill.png)

- **Who sees it:** you, and anyone linked to you whose role allows reviews. Others you report to see your growth plan
  but not your ratings. Admins see nothing. A new lead sees your plan, past and present; a former one loses access.
- **Reviews:** a [review template](#review-templates) can ask about a competency. Those ratings stay with the review.
- **1:1s:** growth actions can be added as talking points.
- Growth is free. Each organization, department or team can turn **Growth** off. Ratings are also hidden while
  Competencies are off.

![Growth](img/growth.png)

![A lead looking at a report's growth](img/growth-lead.png)

#### Personal Goals

Members of an organization keep their own goals under **Goals** on [My Growth](#my-growth). A goal has a period, a confidence
status, key results moved by hand and check-ins. Progress is the average of its key results.

- **Who sees a goal:** you, and the people you currently report to, on your organization profile. A new lead sees your
  past and present goals, and a former one no longer does. **Shared with** widens this to your teams or the whole
  organization. Being an admin does not show anyone's goals.
- **Roll up:** where OKRs are available, a goal can roll up to an objective of your organization, or of a department or
  team of yours. It does not change that objective's progress. Goals themselves are free.
- **Reviews:** someone writing a review of you sees the goals of the review's period beside the questions, if they can
  see those goals.
- Each organization, department or team can turn **Goals** off, which hides them until turned on again. Leaving the
  organization ends your access to them. A viewer of the organization can read their goals but not change them.

![Personal goals](img/personal-goals.png)

![Goals beside a review](img/personal-goals-review.png)

#### Private Feedback

Named notes to a colleague, asked for or not, that only the two of you can see unless the sender shares it further. It is free, and works for teams outside an
organization too.

![Private feedback](img/private-feedback.png)

- **Private feedback** on [My Growth](#my-growth) has what you **Received**, what you **Sent** and the
  **Requests** still waiting.
- **Give feedback** to anyone who shares a team, department or organization with you, in up to 2000 characters of
  plain text. It always carries your name and can't be edited. No admin can read it.
- Received feedback stays closed until you **Open** it. Until then its author can **Withdraw** it.
- **Ask for feedback** about yourself from up to 10 people at once, saying what about if you like. Each of them can
  answer or decline, and you can cancel. Asking someone again replaces your earlier request, without telling them
  again. Sending feedback to someone who asked for it answers their request.
- **Also share with who they report to** appears when the person has a reporting line in an
  [organization](#organizations) you are both in. Those people see it under **Shared with me**, and the recipient sees
  who that is. An organization that keeps its reporting tree to admins offers this only to them. It is shared with who
  they report to when you send it: a later lead doesn't get it, and a former one
  loses it.
- If your org role allows it, you can **Ask for feedback** **About** someone who reports to you or whom you support.
  You ask other members of the organization, or of the department for a department role. Only you and each author see
  an answer, not the person it is about, and you lose it if the link between you ends.
- Sharing and asking about others stop when the organization switches off its reporting structure, or when the
  organization, or the department of the role, turns **Private feedback** off.
- Those concerned are told in their notifications, not by email.
- [Viewers](#viewer-role) of a team, department or organization can't give or ask for feedback through it, though
  others can send it to them.
- To turn it off, uncheck **Private feedback** under [Visible Features](#hide-features-you-dont-use). No new feedback
  or requests can then pass between people whose only shared teams, departments or organizations have it off. What was
  already sent stays with the two people concerned.
- If an account is deleted, the feedback it sent stays with those who got it, without a name, and what it received is
  deleted.

#### Checkins

Asynchronous daily standup tool to aid in speeding up standup or making standups completely async depending on team
practices.

![Checkins](img/checkins.png)

Visitors who are not signed in can read about it on the public daily standup page at `/daily-standup`, which the
header links to and the home page's daily standup section leads to. It describes the async daily standup, blockers, the
parking lot and the guided stand-up, in every language the app has. In the app the action stays **Check In**.

New to the practice? The Daily Standup guide at `/guides/daily-standup` explains it, live or async.

##### Check In

Provide your daily standup report. What did you do yesterday? What are you doing today? Any blockers? Anything to
discuss?

![Checkin Report](img/checkin-report.png)

Where [Projects](#projects) are on, yesterday, today and blockers each have a **Work items** box. Start typing a work
item's key or title and choose it from the results, which come from every project you can open. The work items show
beside that part of the check-in with their status, and link to the item.

- Up to 10 work items can be named under each of yesterday, today and blockers.
- Everyone in the team sees the key. Those who can open the project also see the title and status, to others the key is
  all there is. Naming a work item doesn't give anyone access to it.
- When you edit a check-in, work items you can't open are kept as they are, whoever named them.
- Deleting a work item takes it off the check-ins naming it.
- API clients name them with a `workItems` object of item IDs in the check-in's request, and read them back as
  `workItems` of each check-in. Leaving `workItems` out when updating keeps the ones named.

##### Flagging blocked work

Where [Projects](#projects) are on, a work item named under **Blockers** can be [flagged](#work-items) from the
check-in: tick **Flag as blocked** before saving. The blockers text, cut to 500 characters, becomes the flag's reason,
so **everyone who can see the project can read it**, including people who can't see the team's check-ins. It is only
offered to people who can change the item, and an item that is flagged already keeps its reason.

##### Carrying work over

A new check-in offers the work items you named under **Today** last time: add them under **Yesterday** one at a time or
with **Add all**, and add those still unfinished under **Today** again. Nothing is added until you choose it, and the
limit of 10 work items per field still applies.

##### Starting and finishing work

A work item named under **Yesterday** can be moved to Done, and one named under **Today** to In progress, by ticking
it before saving. Nothing moves unless ticked, and finished work is never moved back. The moves are yours in the item's
history and follow the project's [workflow](#workflow-rules) and required fields; if an item can't be moved, you're told why
and the check-in is still saved. Ticks are only offered to people who can change the item.

##### Choosing the day

The check-in page opens on today. Choose another day with the date picker, or step a day back or forward with the arrows
beside the date, or with **[** and **]**. You can go back 60 days, and not past today.

The day you choose stays in the page's address (`?date=YYYY-MM-DD`), so refreshing keeps it and you can send the link to a
teammate. An address naming no day, a future one or one further back than the date picker allows shows today. Links to a
comment or from the parking lot open their day however old it is, though refreshing one older than 60 days shows today.
Changing days adds nothing to the browser's history, so **Back** still leaves the page.

##### Table view

Switch from **Cards** to **Table** to fit a larger team on screen; the choice is remembered in your browser. Each
person has one row with their status, blockers, things to discuss and number of comments. People with something to
discuss come first, then those who missed their goals, and everyone with nothing to raise is collapsed into one line.
Expand a row for the whole check-in, with the same actions as its card. The [keyboard shortcuts](#keyboard-shortcuts-for-team-checkins)
work on rows too.

##### Sprint summary

Where the team has an active sprint, the check-in page shows its goal, the days left and its progress, by story points
where the sprint has them and by items otherwise. Below are the unfinished items that need attention: those blocked by
an unfinished item, those flagged, and those in progress for 5 days or more without a status change. It shows the
sprint as it is now, whichever day's check-ins are shown.

Only sprints of projects you can open are shown: the team's own sprints, and sprints without a team in a project the
team works in. Select **Sprint** to collapse it. It is hidden when there is no active sprint or Projects are off.

##### Guided stand-up

For a team that meets live, **Start stand-up** goes through the check-ins of the day shown, one person at a time:
those with blockers or discussion topics first, then the rest, then anyone who hasn't checked in. People who are out
are left out, unless everyone is, as on a weekend. Choose a time per person to show a countdown, which turns red once it runs over. After the last person
comes the parking lot.

Everyone on the check-in page follows along, including anyone who opens it part way through. Any team member except a
viewer can move to the next or previous person or end the stand-up. **Leave** returns just you to the usual page, where
you can join again. A stand-up nobody has moved for an hour ends on its own.

##### Reminders to check in

A team admin can turn on a daily reminder with **Check-in reminder** and choose its time, in the team's check-in time
zone (UTC when the team has none). Members who haven't checked in are reminded in the app, and by email when the
instance sends email and their address is verified. No one is reminded on a day they don't work (Monday to Friday
unless they set their availability otherwise), during time off or on a holiday, and viewers and disabled members never
are. A time that has already passed when it is saved starts the next day.

Each person can turn check-in reminders off under **Notifications** on their profile.

##### Who is out

Team members who aren't working on the day shown are listed as **Out** and aren't counted as missing from the
Participation and Goals Met gauges: those on time off, on a holiday, or outside their working days, which are Monday to
Friday until set otherwise (see [Availability](#availability-time-off-and-holidays)). Why someone is out isn't shown.
Someone who checks in anyway counts as usual. No one is shown as out where Availability is hidden or Projects are off.

##### Offering help on a blocker

A teammate who can unblock someone can say so, instead of only leaving a comment.

- Select **I can help** under the blockers of a teammate's check-in. The author is notified, in the app and, when an
  admin has turned on emails, emailed under the person's **When someone replies to my comment** choice. The check-in
  then lists who offered, the first to offer first.
- Select **Withdraw offer** to take it back. Offering again changes nothing and doesn't notify the author a second time.
- You can't offer help on your own check-in, or on one with no blockers. Viewers and people outside the team can't
  offer.
- API clients offer with `POST .../checkins/{checkinId}/help` and withdraw with `DELETE .../checkins/{checkinId}/help/me`.
  The offers are in the `helpOffers` of each check-in.

##### Check-in comments

Each check-in has a discussion, written in the same rich text editor and looking the same as the comments of work items
and storyboard stories.

- **Reply** under a comment to answer it in a thread. Threads go one level deep: a reply can't be replied to. Deleting
  the comment that started a thread deletes its replies too.
- **React** to a comment with an emoji. Select the emoji again to take your reaction back.
- Type **@** to mention someone in the team. They are notified, and so is the author of a comment you reply to. A
  mention or reply shows in the person's [notifications](#notifications-and-invites) and, when an admin has turned on
  emails, is emailed under the person's **When I am mentioned** and **When someone replies to my comment** choices.
  Only members of the team are notified, and never yourself. Editing a comment only notifies the people newly mentioned.
- You can edit and delete your own comments. Team admins can edit and delete what others wrote. Viewers can read
  comments but not write or react.
- API clients add a comment with `comment` as HTML and, for a reply, the `parentId` of the comment answered. Reactions
  are added with `POST .../comments/{commentId}/reactions` and removed with
  `DELETE .../comments/{commentId}/reactions/{reactionId}`. Comments from before this feature are kept as they were.

Choose your timezone.

![Timezone](img/timezone.png)

Teams spread across time zones can share a default, so everyone sees check-ins under the same calendar days. A team,
department or organization admin chooses a timezone on the check-in page and selects **Set as team default**. The page
then opens in that timezone for everyone; each person can still switch their own view. API requests that don't name a
timezone use the team default too. Existing check-ins keep the day they were recorded under.

##### Team digest

A summary of what happened in a team, in the app and by email. Every team has a **Digest** page, which shows the last day or
the last week of:

- **Check-ins**: who checked in, their answers, blockers and whether their goals were met.
- **Work items**, where [Projects](#projects) are on: those completed, started, blocked (flagged or in a blocked status)
  and newly added in the team's projects, including organization and department projects shared with the team.

A digest only holds what you can open. Work from a project you can't open, or that is archived, is never in it, and the
check-ins are for members of the team only.

![Team digest](img/team-digest.png)

Where an admin has set up email (SMTP, see [Configuration](CONFIGURATION.md)), the digest can also be emailed. There is
nothing more to turn on in the configuration, and with SMTP off the email settings are not shown.

- A team, department or organization admin turns the email on in **Email schedule** on the Digest page, and chooses the
  weekdays (one weekday makes it weekly), the hour and the time zone, which starts as the admin's own. A schedule saved
  without one, through the API, uses the team's check-in time zone, then UTC. It is off until an admin turns it on.
- Each member chooses **Every time it is sent**, **At most once a week** or **Never** in **My digest emails**, and can
  turn all team digests off with **Summaries of what happened in my teams** on the **Notifications** tab of their
  [Profile](#profile). They are on until you turn them off.
- Each email covers what happened since the person's last digest, and at most the last seven days. A digest with nothing
  in it, for that person, is not sent. Only members with a verified email are sent one, and each gets what they can open.
- The email is in English, like the other emails, and shows the first few of each list with a count of the rest.

  ![Team digest email](img/team-digest-email.png)

  ![Team digest preference](img/team-digest-preferences.png)

- API clients read `GET /api/teams/{teamId}/digest?period=daily|weekly`, and read and save the schedule and the member's
  choice at `/digest/settings` and `/digest/me`. The same paths exist under an organization and department.

##### Keyboard shortcuts for Team Checkins

Press **?** on the check-in page, or select its keyboard button, to list them. They work when you aren't typing in a field
and no dialog is open, except **Ctrl+Enter**, which saves from within the check-in form.

| Keys | What they do |
|---|---|
| **C** | Check in, or edit your check-in of the day shown |
| **Ctrl+Enter** (**Cmd+Enter** on a Mac) | Save the check-in |
| **[**, **]**, **T** | Previous day, next day, today |
| **D** | Choose a day |
| **J**, **K**, **↓**, **↑** | Next and previous check-in. The arrows work once a check-in has the focus |
| **←**, **→** | Move between columns |
| **Enter** | Expand or collapse the check-in |
| **M** | Comment on the check-in |
| **B** | Show only check-ins with blockers or discussion items, or show all again |
| **U** | Open kudos |
| **P** | Add a parking lot item |
| **Esc** | Leave the parking lot's title field |

Viewers aren't offered **C**, **M** or **P**. Single keys can be turned off in your profile, as described under
[keyboard shortcuts for Projects](#keyboard-shortcuts-for-projects).

##### Parking Lot

Standups surface topics that don't belong in the meeting but mustn't be forgotten. The **Parking Lot** at the top of
the team's check-in page keeps them, for everyone on the team, until they are dealt with. It is free to use, in teams on
their own and in those of an organization or department.

![Parking Lot](img/parking-lot.png)

- Type a title, choose a severity (low, medium, high or critical) and an owner if there is one, and select **Park it**.
  The topic is added for everyone looking at the page at once.
- **Edit** gives a topic a description, in the same rich text editor as comments, and, where [Projects](#projects) are
  on, links it to a work item. The severity and owner can also be changed from the list itself, such as during the
  standup. The person who raised a topic is kept, and can't be changed.
- Under a person's **Blockers** or **Discuss**, **Park this** makes a topic from what they wrote: its first words are
  the title, the whole text is the description, and it links back to that check-in. Blockers are parked as high
  severity, the rest as medium.
- Where [Projects](#projects) are on, parking a blocker links the work item named under it, or asks which one when
  several are named. A blocker with only a work item can be parked too, and its title gives just the item's key. An
  item that can't be linked, such as one in an archived project, is left off.
- Open topics stay until they are resolved or dropped, whatever the day. They are sorted by severity, then by how long
  they have been parked, which each shows in days.
- **Resolve** and **Drop** take a note on what was decided. They move the topic to the **History**, with who closed it
  and when, where it can be opened again.
- The owner is notified when a topic is assigned to them, and emailed under **When I am assigned to a work item** when an admin has
  turned on emails. You aren't told of what you assign to yourself.
- The team's page shows how many topics are open and the highest severity among them.
- Everyone on the team, viewers included, can read the parking lot, and members can add to it. The person who raised a
  topic, its owner and team admins can change, resolve and drop it. Team admins can delete it.
- A work item a person can't open is shown by its key only, as in a check-in.
- API clients use `GET`, `POST`, `PUT` and `DELETE` on `.../teams/{teamId}/parking-lot` and its `/{itemId}`,
  `/{itemId}/status` and `/summary`. The history is `GET .../parking-lot?status=history`, paged with `limit` and
  `offset`. Leaving `workItemId` out of an update keeps the work item linked.

##### Keyboard shortcuts for Team Health Checks

On a health check, press **?** or select the keyboard button to list them. They work when you aren't typing in a field and
no dialog is open, except **Ctrl+Enter**, which submits from anywhere in the response form.

| Keys | What they do |
|---|---|
| **J**, **K** | Next and previous question, or result once the health check is closed |
| **1**, **2**, **3** | Rate the focused question Good, Some concerns or Needs work |
| **M** | Comment on the focused question |
| **Esc** | Leave the comment box and return to its question |
| **Ctrl+Enter** (**Cmd+Enter** on a Mac) | Submit your response, once every question is rated |

The trend of each question is chosen with **Tab** and the arrow keys. Those who can't respond are only offered **J**,
**K** and **?**. Single keys can be turned off in your profile, as described under
[keyboard shortcuts for Projects](#keyboard-shortcuts-for-projects).

##### Create Planning Poker Games, Retrospectives, and Storyboards

Creating these sessions within a Team, Organization, or Department will pre-populate those fields.

See each individual section for further details about creating games, retrospectives, and storyboards.

### Working agreement

How a team agreed to work together: when it meets, how it reviews, what ready means, how it disagrees. Each team has one,
under **Working Agreement** in the side navigation and on the team's page. It is free to use, in teams on their own and
in those of an organization or department.

![Working agreement](img/working-agreement.png)

- Start from the **starter set**, six common agreements in your language to make your own, or from scratch. Nothing is
  kept until you save.
- Each agreement has a title, a text and a category: meetings, communication, how we work, quality, decisions or other.
  There can be up to 50, in the order you put them.
- Anyone on the team who isn't a viewer can change it. Each save that changes something is a new version, with who made
  it, when, and a note on why if you give one. If someone else saved since you started, yours is refused rather than
  replacing theirs.
- **History** shows what each version added, changed and removed.
- Members are asked to **acknowledge** the agreement, on its page, on the team's page and by a notification. A new version
  asks everyone again, except the person who made it. Someone who joins the team is asked at once on those pages, and is
  notified within an hour or so. Everyone on the team sees who has acknowledged it. Viewers aren't asked.
- Team admins choose how often it is **reviewed**: every month, quarter, six months or year, or never, which is the
  default. The members are notified when a review is due, and the agreement says so until one of them selects **Mark as
  reviewed**, which starts the wait again. Changing the agreement doesn't count as a review by itself.
- Team admins can also turn on **Prompt for a review at the start of a retro**, which is off by default. The first screen
  of the team's retros then links to the agreement when a review is due, or at every retro when there are no planned
  reviews.
- In the team's [wiki](#wiki), type `[[` and choose **Working Agreement** to link to it. From anywhere else, link to its
  address. Only people who can open the team can read it.
- The notifications are emailed under **When I am assigned to a work item** when an admin has turned on emails.
- API clients use `GET` and `PUT` on `.../teams/{teamId}/agreement`, `GET` on its `/versions`, `POST` on `/acknowledge`
  and `/review`, and `PUT` on `/settings`. A `PUT` has all of the agreements and the `version` they were changed from,
  and gives a 409 when that is no longer the one in force.

![Working agreement history](img/working-agreement-history.png)

### Onboarding checklists

Reusable checklists that take a new team member through the same reading and setup every time, so that nobody has to
remember to hand them over. They are free to use. Open **Onboarding** in the side navigation of a team or organization,
or on a department's page.

![Onboarding checklists](img/onboarding.png)

- A **template** is a list of up to 50 steps. Each step has its text, an optional **link** and an optional number of
  days after which it is due. A link is a web address, or a page of this app that starts with `/`, such as a wiki page,
  so paste the address of the page you want read. Other kinds of address, such as `javascript:`, are refused.
- Templates belong to a team, a department or an organization, and their admins make and change them. A team can start
  its own templates and those of its department and organization, and its page tells which are which.
- A team's admins **start a checklist** for a member of the team from a template, and can name a **buddy**, another
  member who follows along. The steps are copied, and a due offset becomes a date counted from the day it starts, so
  changing the template later leaves checklists in progress as they are. Starting the same template for the same member
  twice isn't possible while the first is in progress.
- Choose **Make work items in a project** to also make a work item for each step, assigned to the member, who must be a
  member of the project, as must you be, and not a viewer of it.
- Turn on **Start automatically when someone joins a team** on a template to start it, without a buddy, for each member
  who joins a team it applies to, however they joined. A template of an organization applies to every team in it.
- The new member and the buddy check steps off, and so do the team's admins. The member sees what is left in **My
  Work**, whichever team it is from, and the buddy sees the checklists they follow there too. A checklist is complete
  when every step is, and checking a step back reopens it.
- Viewers of a team can read its checklists but not check steps off.
- A team's page lists the checklists in progress with how many steps are done and how many are overdue. Admins see all of
  them, and other members those they are the new member or buddy of.
- Removing a member from a team removes their checklists in progress. Deleting a template keeps the checklists started
  from it.
- API clients use `GET`, `POST`, `PUT` and `DELETE` on `.../onboarding/templates` of an organization, department or
  team, and on a team `GET` and `POST` on `.../teams/{teamId}/onboarding`, `PUT` on `/{onboardingId}/steps/{stepId}`
  with `{"done": true}` and `DELETE` on `/{onboardingId}`. `GET /api/users/{userId}/onboarding` is the person's own.

### Settings

Each team, department and organization has a **Settings** page. For teams and organizations it is in the side
navigation, and a department links to it from its page. The settings are in groups, one group shown at a time. The
group is kept in the address, as in `?settings=work-items`, so a link opens it.

![Settings](img/settings.png)

- **Planning Poker:** the default game settings and custom estimation scales.
- **Retrospectives:** the default retrospective settings, retro templates and tags.
- **Story Mapping:** color legend and persona templates.
- **Work items:** [types, statuses and priorities](#item-types-statuses-and-priorities) and
  [workflow rules](#workflow-rules).
- **Health Checks:** health check templates.

A group is left out where its feature is turned off, and a department only has **Work items**. With subscriptions
enabled, the groups need a subscription of the team or organization, and the page offers to subscribe without one.

Admins change the settings, and everyone else in the team, department or organization can read them. Admins also
use the page to rename (**Edit**) and **Delete** the team, department or organization, after confirming. A team of an
organization is deleted from the organization's **Teams** page, or from its department's page, instead.

### Hide features you don't use

A team that only runs retros doesn't need to see Roadmaps, Services, Health Checks and the rest. Admins of an
organization, department or team choose what shows from **Visible Features** at the top of its **Settings** page, with
a checkbox each for **Planning Poker**, **Retrospectives**, **Story Mapping**, **Checkins**, **Health Checks**, **Working
Agreement**, **Directory**, **Availability**, **Roadmaps**, **Services**, **Initiatives**, **Objectives**, **Wiki**,
**Projects**, **Shoutouts**, **Private feedback**, **Goals**, **1:1s**, **Competencies** and **Growth**.

- Everything shows until it is unchecked, so existing instances see no change.
- A department inherits what its organization hides, and a team what its department and organization hide. Each level
  can hide more, but not show again what a level above hides: those are checked off and marked **Hidden by a parent**.
- Hiding is presentation only. The navigation, dashboard cards, create buttons and links of the feature go away, and
  its page, if opened by its address, says the feature is hidden. The data is kept and comes back when the feature is
  shown again.
- The API does not refuse a hidden feature. Its endpoints keep working, so API keys, integrations and the MCP server
  are not cut off by a choice about what people see. [Shoutouts](#shoutouts),
  [Private Feedback](#private-feedback), [Goals](#personal-goals), [1:1s](#11s), [Competencies](#competencies) and [Growth](#growth)
  are the exceptions, and are turned off in the API too.
- A feature the instance has turned off, such as with `FEATURE_POKER=false`, stays off whatever is set here, and has no
  checkbox.

API clients use `GET` and `PUT` on `.../features` of an organization (`/api/organizations/{orgId}/features`),
department and team. `GET` returns `hidden`, what the level hides itself, and `inherited`, what it gets from above, and
is for anyone in it. `PUT` takes `{"hidden": ["wiki", "objectives"]}`, with the names `poker`, `retro`, `storyboard`,
`checkin`, `healthCheck`, `workingAgreement`, `directory`, `availability`, `roadmaps`, `services`, `initiatives`,
`objectives`, `wiki`, `projects`, `shoutouts`, `privateFeedback`, `goals`, `oneOnOnes`, `competencies` and `growth`, and is for
admins.

### People Directory

![People Directory](img/directory-team.png)

Every team, department and organization has a **Directory** of its members, so you can find who to ask about a topic.
It is free, and open to anyone who can see the team, department or organization. A team's directory lists its members,
a department's lists those of its teams and the department itself, and an organization's lists everyone in it.

Each person has a card with their name, their teams in that scope, and whatever else they chose to share:

- Role or title, taken from the [title set for them](#add-user) in the team, department or organization
- Their primary [org role](#org-roles), when no title is shown. Org roles can't be hidden
- Skills and areas of expertise
- Time zone, with the current time there
- An "Ask me about" line. In an organization it comes from the person's [organization profile](#organization-profiles)

Search by name, or by any of the shared fields, or choose a skill under **Who knows about** to see who has it, and
select it again to show everyone. Larger directories can also be filtered by team.

**People choose what is shown.** Open **Profile**, then the **Directory** tab, to add your skills, time zone and "Ask
me about" line, and choose which of those and your title others can see. Nothing is shown until you tick it, and search
never matches anything that is hidden. Only people in the same team, department or organization can see your card, and
the directory never shows account email addresses. Guests don't have a directory profile.

#### Organization Profiles

![Organization profile](img/profile.png)

Each member of an organization has a profile there, separate from their account and from their profiles in other
organizations. Open it by choosing a name in the organization's Directory or org chart. It is free, and only the
organization's members can see it; guests and people outside can't.

A profile shows what you write, a **Bio** (up to 1,000 characters, web addresses become links) and **Ask me about**
(up to 200), beside what the organization already knows: title, org roles, reporting lines, direct reports, teams,
contact details and local time, each as visible as it is elsewhere.

- Only you can write your bio and "Ask me about". Members can see them unless you untick **Show my bio** or **Show my
  ask me about line**, which hides them from leads and admins too
- **Copy from my account** fills an empty "Ask me about" from your account, shown or hidden as it is there. When profiles
  were introduced, existing members had it copied for them
- **Download** saves a copy of your profile and contact details
- Organization admins can record a **Start date**, and can remove a bio or "Ask me about" but not change it. The person
  is notified
- Profiles are deleted when the person leaves the organization or deletes their account

Under **Profiles and skills** in the organization settings admins can switch profiles and the [skill catalog](#skill-catalog) off, which keeps what was written, and see how
many members have filled theirs in. They can also have members reminded to review a profile left unchanged for 3, 6 or
12 months; reminders are off by default.

Your account's "Ask me about" is used by teams outside any organization, and only asked for when you're on one.

#### Skill Catalog

![Skill catalog](img/skill-catalog.png)

Each organization has one catalog of skills, grouped in categories, on its **Skills** page. It is free, and only the
organization's members can see it. Skill names are shown as typed and are unique in the organization, ignoring case.

Members add skills that are missing. With **Open catalog** on, the default, these can be used at once and admins merge
duplicates later. With it off, a new skill waits for approval, seen only by whoever suggested it and the admins.

Only organization admins can:

- Rename a skill, change its category, or rename a whole category
- **Merge** a skill into another, which takes its place
- **Retire** a skill, which stops new use and keeps it on people who already have it. It can be restored
- **Approve** a suggested skill, merge it, or **Reject** it, which removes it and notifies whoever suggested it
- **Add starter catalog**, a set of common skills. It is never added automatically and skips names already there

#### Skills on Profiles

Members list the skills they have and those they want to learn on their organization profile, picked from the Skill
Catalog or added to it, following its open catalog setting. A skill they have can carry a level (Beginner,
Intermediate, Advanced or Expert, always self reported) and "happy to mentor". A profile holds up to 50 skills.

Skills are visible to the organization by default. Members can hide the whole section, which hides it from admins and
team leads too, and keeps skills nobody else shows out of the catalog. The directory searches and filters only skills
people show and hold, not ones they want to learn. Admins can remove a skill from a profile, and the person is told;
they can't add or edit anyone's skills. Skills are removed when someone leaves the organization or deletes their
account, and are included in the profile download.

On upgrade, account skills are copied into each organization the person belongs to, shown or hidden as they were. The
account skills field remains only for people on a team outside any organization.

#### Certifications and Training

Members record certifications, courses and training on their organization profile: name, issuer, date earned, expiry
date, credential ID, link and related catalog skills. There are no assignments, completion tracking or proof uploads. A
profile holds up to 100 records, and members can edit or delete any record about themselves, including ones an admin
added.

- Organization admins keep a list of **Known certifications** on the **Skills** page. Members are offered those names,
  and a record that names one takes its spelling. Members can still enter their own
- Admins can add a record for a member, who is notified, and can delete records admins added
- Only admins **Verify** a record. Changing a verified record clears the mark and notifies the admins
- A record past its expiry date stays, marked **Expired**
- The directory filters by certification, leaving out expired records

Records are visible to the organization by default. Members can hide the whole section. The exception: admins still see
records an admin added or verified, and the profile says so on each of those. Records are removed when someone leaves
the organization or deletes their account, are included in the profile download, and are behind the same switch as
profiles.

#### Expiry Reminders

A person is reminded 60 days and again 14 days before one of their records expires, in the app and by email, once each.
Changing the expiry date starts the reminders again. Email needs SMTP and `config.item_email_notifications`, goes only to
verified addresses and follows the **Assigned** choice in the person's notification settings.

Org admins see a list of **Certification records** that have expired or expire within 60 days on the **Skills** page.
Like the export, it holds only records the person shares, plus records an admin added or verified.

#### Importing and Exporting Skills and Records

Org admins can import and export CSV files from the **Skills** page. An import shows what it would change and any errors
first, saves all of the file or none of it, and takes up to 2000 rows. Exported cells that a spreadsheet would run as a
formula are prefixed with an apostrophe, which an import removes again.

| File                  | Columns                                                                                               |
| --------------------- | ----------------------------------------------------------------------------------------------------- |
| Skill catalog         | `Name`, `Category`                                                                                    |
| Certification records | `External ID`, `Email`, `Type`, `Certification`, `Issuer`, `Earned`, `Expires`, `Credential ID`, `Link`, `Skills` |

- A skill import adds skills and moves existing ones to the category given. It never changes anyone's skills
- A record needs `Certification` and either `Email` or `External ID`. People are matched on external ID, then email; a row
  whose two belong to different people is rejected
- `Type` is `certification` (the default), `course` or `other`. Dates are `YYYY-MM-DD`
- `Skills` are names of approved catalog skills separated by semicolons. They link the record, not the person, to the skill
- Imports only add records, counted as added by an admin. A record with the same name, issuer and dates is left alone.
  People are notified of the records added for them
- An export also has `Person` and `Verified` columns, which an import ignores

#### Skills Matrix

The **Directory** of an organization, department or team has a **Skills matrix** view: its members against the skills
they share, with each level, who is happy to mentor, and how many have and want to learn each skill. Wanting to learn
never counts as having a skill. Skills only one person has, and skills three or more want to learn, are marked. Narrow
it by category or to either of those, 20 skills and 50 people a page.

Members who hide their skills are left out of the matrix, its counts and its export, for admins too. So is anyone on a
team who is not a member of the organization, and guests. Org admins can export everyone and every skill the filters
leave as a CSV file. The same data is in the REST API under each scope's `directory/matrix` path.

#### Finding People by Skill

The directory of an organization, department or team can be filtered by skill, department and organization role, and
within an organization by level (that level or higher), "happy to mentor" and certification. With a skill chosen, level and mentoring
apply to that skill. People and skills are loaded a page at a time.

Each skill has a page, reached from the Skill Catalog, a profile or a chosen directory skill, listing who has it and
who wants to learn it. Only what people show is searched, listed or counted, and only organization members can see it.

#### Contact Details

![Contact details](img/directory-contacts.png)

An organization can hold work contact details for its members, shown on their cards in its organization, department and
team directories. They belong to the membership, so someone in two organizations has separate details in each. Nothing
is copied from the account.

Organization admins choose the fields with **Contact fields** on the organization's Directory page. Every organization
starts with work email, work phone, mobile, chat handle, office or location and working hours. For each field admins
choose:

- Who sees it: members of the organization, or only admins and the person
- Whether members may edit their own, which is off by default. A member can also hide a field they may edit

Each field is shown under **Contact details** or **About**. About fields are for things such as languages spoken,
pronouns or interests. They have their own card on the organization profile, not on directory cards, and follow every
rule of contact fields: type, visibility, whether members may edit and hide their own, and CSV import and export. An
organization has up to 30 fields across both. None of the starting fields are under About. Avoid collecting sensitive
information such as age, gender, ethnicity, health or religion.

A field's type decides what it takes:

| Type  | Accepts                                                                                                    |
|-------|------------------------------------------------------------------------------------------------------------|
| Phone | Numbers from any country: `+` and country code (up to 15 digits), or national and internal numbers, with spaces, `- . / ( )` and an extension such as `ext. 12` |
| Email | One address with a full domain, internationalized ones included                                            |
| Link  | An `http` or `https` address without a sign-in in it; `https://` is added when left out                    |
| Text  | A single line                                                                                              |

Digits of other scripts are saved as `0` to `9`. A phone number's form is checked, not whether it is in service. The
same rules apply to CSV imports, and values stored earlier stay until someone changes them.

Admins fill in anyone's details with **Edit contact details** on their card. Members see that on their own card once a
field is editable; other fields are read only to them. Guests and people outside the organization never see contact
details, and they are removed when the person leaves the organization or deletes their account.

Admins can also give each member an **External ID**, unique in the organization, to match an HR system. Only
organization admins see it. Details can be [imported from a CSV file](#importing-reporting-lines) while **Org
Structure** is on.


## Projects

Projects gather the games, retrospectives and storyboards for a piece of work, along with the work items they plan and
track. They are on unless the `feature.project` setting is turned off, see [Configuration](CONFIGURATION.md).

### Free and Subscribed Projects

With subscriptions enabled, anyone can use Projects. A few things need a subscription of the team or organization that
owns the project, an individual subscription doesn't count. Without subscriptions, everything below is included.

| | Free | Team or Organization |
|---|---|---|
| Projects, work items, board, backlog, sprints, releases and reports | Yes | Yes |
| Images per project, in descriptions and the wiki | 100 MB | 200 MB |
| Images in the [wiki](#wiki) of an organization, department or team, each | 100 MB | 200 MB |
| [Automation](#automation) | Yes | Yes |
| [Attaching files](#attachments) to work items and [wiki pages](#wiki-files) | No | Yes |
| [Outbound webhooks](#outbound-webhooks) | No | Yes |
| [Item templates](#item-templates) | No | Yes |
| [Project templates](#project-templates) | No | Yes |
| [Intake forms](#intake-forms) | No | Yes |
| [Custom item types, statuses and priorities](#item-types-statuses-and-priorities) | No | Yes |
| [Custom fields](#custom-fields) | No | Yes |
| Inviting people from outside the owning organization or team | No | Yes |
| [Importing a Jira project](#import-a-jira-project-into-a-project) | No | Yes |
| [Workload across projects](#workload-across-projects) | No | Yes |
| [Availability, time off and holidays](#availability-time-off-and-holidays) | No | Yes |

A team's subscription covers its own projects. An organization's covers its projects and those of its departments and
teams.

When a subscription ends nothing is removed. Items keep their custom types, statuses and priorities, but they aren't
offered for new use, and the project offers all the defaults, including hidden ones. Outside members keep their access.
A project holding more than 100 MB of images takes no new ones.

**View all** in the **My Projects** section of the dashboard opens the Projects page, which lists every project you
can open. With none yet, the section says so and leads to **Organizations & Teams**, where projects are made.

### Create a Project

A project belongs to an organization, a department or a team. Open its **Projects** page and choose **Create Project**.

- Admins of that organization, department or team can create, edit and delete its projects, as can admins above it.
- The project key is 2 to 10 letters or numbers, unique within its owner. It can't be changed once the project is
  created.
- Use **Settings** in the project's sidebar to change the name, description or visibility later, or to delete
  the project. Like the team's, the project's settings are in groups shown one at a time, kept in the address as in
  `?settings=integrations`: **General** (details, logo, features, archive and delete), **Boards** (when the project has a
  board or backlog), **Work items** (lookups, workflow, automation, labels and templates), **Integrations** (code
  webhook, status rules and outbound webhooks) and **Import and export**.
- To fill a new project from Jira, tick **Import the issues of a Jira project into it** when creating it, and
  [see below](#import-a-jira-project-into-a-project).
- Pick how the team works when creating a project: **Scrum** has everything on except Cycles, Pitches and betting,
  Hill charts and Cooldown. **Kanban** also has Sprints off. **Shape Up** has those four on, and the Backlog and Roadmaps off, as it
  plans one cycle at a time. The
  features are listed below the choice, so tick or untick any of them before creating the project. A pattern only
  suggests where to start, and admins can [change the features](#turn-off-features-a-project-doesnt-use) later.
- Through the API, a new project has every feature on unless the request lists some in `disabledFeatures`, apart from
  Cycles, Pitches and betting, Hill charts and Cooldown, which the request names in `enabledFeatures`.

### Project templates

A project's setup can be saved as a template, for new projects to start from. Under **Save as template** in the
project's **Settings**, name it and save. Saving needs a subscription of the team or organization that owns the project.

- A template belongs to the organization, department or team that owns the project, and is offered beside the
  patterns when creating a project there or anywhere below it. A department's template is offered to its teams, an
  organization's to its departments and teams. A team's own template is only offered to that team. When creating a
  project a template replaces the pattern, and its features can still be ticked or unticked before creating.
- It holds the features that are on, the backlog statuses and board limits, [automation](#automation), labels,
  [item templates](#item-templates), the types, statuses and priorities the project made for itself and the ones it
  hides, workflow rules, and sample work items with their description, type, status, priority, story points, original
  estimate, labels and hierarchy. Test folders and the text of test cases that aren't archived are kept too.
- It leaves out people, sprints, releases, roadmaps, capacity and dates, comments, history, attachments, images, work
  logs, links, webhooks, connections, intake forms, sessions and test plans, runs and results. Test cases lose their
  images and files. Sample work items start unassigned.
- A template holds at most 100 sample work items. Saving a project with more asks which to keep, and keeps the parents
  of the ones chosen.
- Choose **Replace** beside a template to save the project over it, keeping its name. Admins of the owner can rename
  and delete its templates from its **Settings**, under work items. Deleting a template doesn't change the projects
  made from it, and a project keeps no link to its template.
- Using a template to create a project, and renaming one, also need that subscription. After it ends, saved templates
  stay listed and can be deleted, but no longer start new projects.
- Through the API, list the templates at `/project-templates` of an organization, department or team, and save from a
  project with `POST /api/projects/{projectId}/project-templates`. Pass a template's ID as `templateId` when creating a
  project. `disabledFeatures` then takes the place of the template's own list when it is sent, even when empty.
### Wiki

A wiki is for writing that outlasts a sprint: decisions, how the team works, notes on the thing being built. Every
organization, department, team and project has one of its own. It is on unless the
`feature.wiki` setting is turned off, see [Configuration](CONFIGURATION.md). It is free.

![A project wiki page with its tree of pages and a decision](img/project-wiki.png)

- Open **Wiki** in the sidebar of an organization, team or project, or from a department's page. **Add page** starts a
  page at the top, and **Add subpage** one under the page you are reading. A page has a title and a body, written as
  rich text in [the text editor](#writing-in-the-text-editor) or as [Markdown](#markdown-pages).
- Paste, drag in or choose an image, which only people who can read the wiki can see. It works as for work item
  descriptions, including the `feature.project_image_uploads` setting. A project's wiki images count towards the same
  total as its work item images; every other wiki has a total of its own. An image is removed a day or more after no
  page or earlier version shows it (for a project, no work item either).
- [Files](#wiki-files) can be added to pages where the server allows it.
- **Write together:** people editing the same rich text page see each other's changes and cursors as they type, and the
  editor says who else is writing. Saving works as before, and saves what everyone has written into the shared page.
  Cancelling leaves what you typed there while others are still writing. Changes nobody saved are forgotten once the
  last writer leaves (your browser keeps your draft). [Markdown pages](#markdown-pages), and new pages, are written by
  one person at a time. A server running several instances must send a page's writers to the same one.
- The sidebar has **Add page** and an **Import & export** menu (Markdown and Notion import for writers, Confluence import and the
  exports of the whole wiki for admins). Above a page, **Organize** holds moving and cloning it, **More actions** its icon
  and cover, public link, downloads and delete, and the page's favorite star, **Add subpage**, **History** and **Edit**
  stay in view.
- Arrange pages with the **Organize** menu above a page, which has: up and down among its neighbors, in under the one above, or out a level.
  **Move to…** puts a page, and the pages below it, under any other page of the wiki or at the top, last among the pages
  there. A page can't go under itself or one of its own subpages.
- **Drag a page in the page tree** to put it somewhere else, if you can write the wiki: drop it on the middle of
  another page to put it under that page, last among its pages, or on the top or bottom edge of a page to put it before
  or after it. The place is marked as you drag, and nowhere is marked where the page can't go, such as under itself
  or one of its own subpages. Without a mouse, focus a page in the tree and press **Alt+Shift** with the **Up** or
  **Down** arrow to move it among its neighbors, and with the arrow that points into the text (**Right** where text
  is read from left to right) to put it under the page above, or the other one to take it out a level. The new place
  is announced to screen readers. Dragging needs a mouse or a pen, so on a touch screen use **Organize**. Pages can't
  be moved while one is being written.
- **Comments** sit under a page. Everyone who can write the wiki can reply, react and **Resolve** a thread, which then
  shows who resolved it and when, and **Reopen** it; the **All**, **Open** and **Resolved** buttons filter the threads.
  Select text in a page and choose **Comment on selection** to start a thread about it: the text is marked in the page
  while the thread is open, and **Show in page** leads to it. When the text is edited away the thread says so and stays
  where it is. Mentions and replies notify as before. Viewers read comments and change none.
- **Labels, owner and review date** are set from **Edit labels, owner and review date** under a page's title, by everyone
  who can write the wiki; viewers see them and change none. A wiki has up to 100 labels of up to 30 characters, any
  writer can add one, and admins can rename or remove them, which takes them off the pages that have them. A page has up
  to 10. Choose a label above the page tree to list just the pages that have it, or type `#label-name` in the search.
  The **owner** is whoever created the page until another person who can read the wiki is chosen, by the page's owner
  or an admin of the wiki's owner only, as the owner can always read and change the page. Give a page a
  **Review by** date and it shows as overdue once the day has passed; on the day the owner gets the page in their
  notifications, and by email where it is on, once for that date. Clearing or changing the date starts over.
- **Verify page** (under a page's title, for everyone who can write the page) says it was checked and found right. Choose how
  long it stands: 30, 60 or 90 days, a number of days of your own, or no end. The page then shows who verified it and
  when, and until when. A page that is unverified, or whose verification has ended, shows a banner that its content may
  be out of date, and each page has a badge in the tree and the search results (verified, expires soon within 7 days,
  expired or unverified; hover it for the words). **Remove verification** takes it away, and verifying again starts the
  time over. Owners are told in their notifications, and by email where it is on, when a verification is about to end
  (7 days before) and when it has, once for each end date, along with review dates. A page that is moved to another wiki
  stays verified; a clone or a copy starts unverified.
- **Stale content** (under the page tree) lists the pages that are unverified, expired or soon to expire, those expired
  first, each with its owner, how long since it was verified or last changed, and its labels, and links to the page.
  Narrow it by status or label. Only pages you can read are listed. Admins of the wiki's owner also choose, under the
  list, whether an edit that changes a verified page by more than a number of characters (0 for any save) takes its
  verification away, measured against the text that was verified (text that is replaced counts, even when the page stays
  the same length), and whether a page must be approved (sign-off) before it can be
  verified. With that on, a verified page that loses its approval is no longer verified. Both are off until chosen, and
  apply from then on.
- **Questions** (under the page tree) is where anyone who can write in the wiki asks what isn't a page yet. A question has
  a title, details written in the same editor as comments, labels, and optionally the page it is about, which is then
  linked from the question and lists it under the page (**Ask about this page**). The list is filtered by **All**,
  **Unanswered** (no answers yet), **Answered** (at least one answer) and **Mine** (asked by you), by label and by words;
  the wiki's search shows matching questions too. Others answer, and can vote an answer up (not their own). The asker, or
  anyone who can write, **accepts** one answer, which can be taken back. An accepted answer can be **added to the wiki**,
  as a new page under a page of your choice or at the top, or at the end of an existing page; the answer then links to
  that page. Anyone who can write can edit or close a question (a closed one takes no new answers, and can be reopened),
  and a question about a page can only be changed by someone who can edit that page. The asker or an admin of the wiki's
  owner deletes a question; the writer of an answer or an admin edits or deletes it. Questions follow who can read the
  wiki, including a page's restrictions: a question about a page you can't read isn't listed or found. Viewers can read
  questions but not ask, answer or vote. You are told, in the app and by email where it is on, when someone answers a
  question you asked or follow, accepts your answer, or mentions you in one. **Follow answers** on a question starts or
  stops that; you follow what you ask, and what you answer or are mentioned in under the same choice as watching pages.
  Questions are free in every plan, and are not carried along when a wiki is transferred.
- **Decision records** keep why something was decided, on top of the wiki rather than beside it. Choose **Decision
  record (ADR)** in **New page from template** (it is in every wiki, with nothing to set up) or **New decision record**
  in the **Decisions** log to start a page with the sections of an architecture decision record: context, decision,
  options considered, consequences and related work. Saving it numbers it from 1 in its wiki (`ADR-1`, `ADR-2`, …;
  a number is never given again). Any page can become one with **Make this a decision record** above it, and stop being
  one with **Stop being a decision record**, which keeps the page. A record has a **status** of proposed, accepted,
  rejected, deprecated or superseded, and the day it was decided, which is set to today when it is first accepted or
  rejected unless you pick one. **Supersedes** chooses the record a new one replaces: that record becomes superseded and
  shows a banner linking to its replacement, and the new one links back. A record can't replace itself or one that
  already replaces it. Work items and requirements are linked by writing their keys (such as `PROJ-12`) in the page, as
  in any wiki page, so they show on the page and the page shows on the item. If you ask for sign off on a record (see
  approvals above), it can only be accepted once its reviewers have approved it. **Decisions** (under the page tree) is
  the decision log: a table of the wiki's records by number with title, status, date, owner and labels, narrowed by
  status and label, listing only the pages you can read. The same table can be put in a page with the `{{decisions}}`
  block (`/decisions`), optionally `{{decisions:status=accepted;label=infra}}`. Changing a record needs the right to edit
  its page, and viewers can read but not change it. Decision records are free, and a page that is sent to another wiki
  is not a record there.
- **Runbooks** are the steps to follow for a known problem, on top of the wiki like decision records. Choose
  **Runbook** in **New page from template** (in every wiki, with nothing to set up) or **New runbook** in the
  **Runbooks** list to start a page with the sections *When to use*, *Impact*, *Checks*, *Steps*, *Rollback*,
  *Escalation* and *Contacts*. Any page can become one with **Make this a runbook**, and stop being one with **Remove
  runbook**, which keeps the page. A runbook has a **severity** (SEV1 to SEV4, the one of the incidents it is for), the
  day it was **last tested**, and the **services** it is for. **Tested today** records a test in one click.

  ![A runbook with its severity, services, tested date and steps being ticked off](img/runbooks-page.png)

  - The services are the [service catalog](#service-catalog) entries of the wiki's team, department or organization,
    and for a project's wiki those linked to the project, that you can see. A runbook can be for up to 20 services. It
    shows on the service as well, with its severity and when it was tested, so it is found from either side.
  - The steps are a checklist that you **tick off while following the runbook**. Ticks stay in your browser, for that
    version of the page, and never change the page, so the next person starts with every step open. **Start over**
    clears them, and saving a new version of the page does too, as its steps may differ.
  - A runbook can be **verified** like any page, so it shows whether it can still be trusted, and is flagged when its
    verification has expired or the page has not been checked.
  - **Runbooks** (under the page tree) lists the wiki's runbooks by when they were tested, those never tested first,
    with severity, verification, services, owner and labels, narrowed by service (or the runbooks for no service),
    label and severity, and only the pages you can read. **Not tested in 90 days** is the report of the runbooks to
    test again, up to 500 runbooks.

    ![The runbooks of a wiki](img/runbooks-list.png)

    ![The runbooks that were never tested, or not in 90 days](img/runbooks-untested.png)

  - An [incident](#incidents-and-postmortems) links the runbooks that were used, and a runbook lists the incidents it
    was used in. Through the API, `GET {wiki}/runbooks` (with `service`, `label`, `severity` and `untestedDays`),
    `GET {wiki}/runbooks/services`, and `PUT` and `DELETE {wiki}/pages/{pageId}/runbook`, where `{wiki}` is the wiki's
    path such as `/api/teams/{teamId}/wiki`. Changing a runbook needs the right to edit its page, and viewers can read
    but not change it. Runbooks are free, and a page that is sent to another wiki is not a runbook there.
- **Watch page** (in **More actions**, for viewers too) tells you when the page is saved, commented on, moved or deleted,
  in the app and, where emailing is on, by email. **Watch page and sub pages** also covers the pages under it, including
  ones added later. Only people who can still read the page are told, and never the one who made the change. A run of
  saves replaces its notice, and is emailed once the page has been quiet for five minutes. You start watching the pages
  you write, comment on or are mentioned in, unless you turn **Watch the wiki pages I write, comment on or am mentioned
  in** off on the **Notifications** tab of your [Profile](#profile); stopping watching a page is kept. Emailing these
  changes has its own choice there, **Changes to wiki pages I watch**.
- **Clone page** copies a page to just after it, under the same parent, named "Copy of" and its title unless you choose
  another. The copy has the page's content, icon and cover, and starts its own history. Comments, favorites and the
  public link aren't copied, and no one is notified of mentions again. Tick **Also clone the pages below it** to copy
  its subpages too, in the same order. Images and files stay shared with the original, as they belong to the wiki. A
  wiki holds up to 2,000 pages, trash included, so a clone that wouldn't fit is refused.
  A clone keeps the page's labels and review date, and is owned by whoever cloned it. Across wikis the labels follow by
  name and are made in the other wiki when it lacks them, within its limit.
- **Move or clone to another wiki…** sends a page to the wiki of another owner in the same line: a project's wiki
  can go to its team, department and organization, and an organization's to its departments, teams and projects. Only
  wikis you can write to are listed, and you choose the page it goes under there, or the top. The images and files the
  page uses are copied into the other wiki, which has to have room for them within its limits, so nothing breaks when
  someone can read one wiki but not the other. Links to pages that aren't copied become plain text, and links to pages
  that are copied follow them. Comments, favorites and the public link aren't copied, and the copies start their own
  history. A clone leaves the page where it is; a move trashes it here once it is copied, and always takes the pages
  below it. Only an admin can move pages that others wrote. All of it is done or none. You are warned when more people
  can read the wiki the page is going to than the one it is in.
- **Print or save as PDF** in **More actions** (for viewers too) lays the page out alone, without the page list, menus
  and comments, and **Print** in it opens the browser's print, where **Save as PDF** is a choice of printer. Choose
  **Print or save page and subpages as PDF** on a page that has subpages for one document of the page and those below
  it, in the order of the tree, each on its own sheet, with a table of contents that can be left out and links between
  its pages that lead to them. **Include comments** adds the comments of each page, replies and resolved threads
  marked. Toggles are printed open, and the document is always printed light, whatever theme is chosen. The browser's
  own print (Ctrl or Command with P) on an open page gives the same page. The PDF is made by your browser, so what it
  can do, such as paper size and margins, is set in its print dialog.
- **Search** is full text, in the search box above the page tree and in the command palette. It matches words in the
  title and in the text, including other forms of a word ("deploying" finds "deploy") and the start of a word as you
  type, and every word you type has to be found. Pages with the words in their title come first, then the better
  matches, and each result shows where the words are. `#label-name` finds pages with that label, alone or beside words.
  In the wiki's search, **Filters** narrow the results by owner and by the date a page was last changed, and the
  command palette finds pages the same way, with the same snippets. Results follow the rules for reading: pages in the trash and
  pages of a project that is archived or has its wiki off are never listed. A very long page is searched up to its
  first 100,000 characters.
- **Home, pinned and recent pages:** admins choose a **home page** with **Make this the wiki home page** in **More
  actions**, and the wiki opens on it when no page is named; with none chosen, or after **Remove as home page**, the
  wiki opens as before, and **Show recent changes when the wiki opens** still wins for the person who turned it on.
  Admins can also **Pin to top of the wiki** up to 20 pages, listed above the page tree in the order they were pinned.
  **Recently viewed** lists the last pages you opened in this wiki, kept for you alone; the pages that others
  opened, and pages you can no longer read, are never shown. The **breadcrumbs** above a page's title lead up through
  the pages it is under. In **Edit labels, owner and review date**, writers can **Sort subpages** by hand (the
  default), by title or by last changed, and tick **List subpages below the page** to show them under its text. The
  page tree, the print order and the keyboard shortcuts follow the sort, and a page dragged under a page sorted by
  title or date lands where the sort puts it.
- **Live work items in pages:** a work item key such as `TD-12` standing alone in a paragraph shows as a **card** with
  the item's key, title, status, priority and who it is assigned to; keys among other words stay links. A **table** is
  made with **Insert a table of work items** in the toolbar of either editor (or `/items` in rich text): choose the
  project, narrow it by status, type, sprint, release, assignee or label from what the project has, tick the columns,
  and a preview shows the table as the page will. With the cursor in a table, the same button changes it. The choices
  are the projects of the wiki's owner that you can open, and what each has. A table is kept in the page as a code
  block written as `work-items`, one `name: value` to a line, which can also be written by hand, and in a Markdown
  page is a fenced block:

  ````text
  ```work-items
  project: TD
  status: open
  sprint: current
  columns: key, title, status, assignee
  ```
  ````

  `project` (the project's key) is needed. `status` is a status name, or `open` or `done` for every status of that
  kind, and `type`, `sprint` (a name, or `current` for the running one), `release`, `assignee` (a name, or `me`) and
  `label` narrow it further. `columns` chooses from `key`, `title`, `status`, `type`, `priority`, `assignee`, `sprint`
  and `release`, and `limit` shows up to 100 items. The items are read when the page is shown, not saved in it, so they
  are always current, and the page keeps working as rich text or Markdown with the table in it. A reader sees only
  items of projects they can open, and the project has to be the wiki owner's or within it: otherwise a card is plain
  text, and a table says its items can't be shown, without saying why. Public links show the block as the code it is,
  with no items. Printing or saving a page as PDF prints the cards and tables as they are shown, and **Print** waits
  until the tables have been read. The editors and the Markdown preview show the block as the code it is until the page
  is saved. It is free. Saved views aren't named in a table, as they belong to the person who made them.
- **Embeds:** videos, designs and boards from other services show inside a page. Type `/embed` in rich text, or use
  **Embed content** in the toolbar of either editor, and paste the link. In rich text, pasting a link of a supported
  service into an empty paragraph embeds it, and anywhere else it stays a link. A page keeps the link, not a frame,
  in a code block written as `embed` (a fenced block in a Markdown page), so it works the same as rich text,
  Markdown and in history:

  ````text
  ```embed
  https://www.youtube.com/watch?v=dQw4w9WgXcQ
  ```
  ````

  Only an allowlist of services can be embedded: YouTube (the no-cookie player), Vimeo, Loom, Figma, Miro, Google
  Docs, Sheets and Slides, Lucid, CodePen and Spotify. The server turns the link into the address the service shows
  it from, and only `https` links of a service's own sites that look like a video, file, board or document are
  embedded, so an arbitrary frame can't be saved in a page. Each embed is a sandboxed frame that loads when it comes
  into view, with a link to open it in the service beneath it. A link that can't be embedded, because the instance
  turned that service or embeds off, shows as a link. A Markdown download or export holds the link in place of the
  embed, **Print** prints the link, and the editors show the block as the code it is until the page is saved. A frame
  shows what the service shows to the reader, so a private document asks them to sign in to it. An included page
  shows its embeds as the link in a code block. Instances choose the services, or turn embeds off, in
  [configuration](CONFIGURATION.md#wiki-embeds). It is free.
- **Page blocks:** type `/` in rich text, or use **Insert block** in a Markdown page, to add a block that is laid out
  when the page is shown. Each is kept in the page as plain text, so it is the same in rich text, Markdown, history and
  in a Markdown export, and a page keeps working without them:

  | Block | Written as | Shows |
  |---|---|---|
  | Table of contents (`/toc`) | `{{toc}}` in a paragraph | the page's headings, linking to each, where the writer put it. A page that has one doesn't also get **On this page** above its text |
  | Child pages (`/children`) | `{{children}}` in a paragraph | the pages under the page, in the order the tree has them. A page that has one doesn't also list its subpages below its text. Not shown on public links or in print |
  | Columns (`/columns`) | `{{columns}}`, then each column's paragraphs, with `{{column}}` between columns and `{{/columns}}` last | two or three columns side by side, one under another on a narrow screen |
  | Date (`/date`) | `{{date:2026-12-15}}` among words | the date in the reader's language, chosen with a date picker |
  | Status (`/status`) | `{{status:green:Done}}` among words | a coloured label: choose its text and its colour (gray, blue, green, yellow, red or purple) |
  | Page properties (`/properties`) | `{{properties}}` in a paragraph | the page's labels, owner and review date, the review date in red once it has passed. Shown only in the app, not on public links or in print |
  | Properties report (`/report`) | `{{report:label=ops;review=overdue;owner=me}}` in a paragraph | a table of the wiki's pages with what is asked for, up to 100: a **label**, a **review** that is `overdue`, `due` (today or within 30 days) or `none`, and an **owner** of `me` for the pages of whoever reads the page. Each shows its page, owner, review date and labels, read when the page is shown. A report with nothing asked for lists every page |
  | Decision log (`/decisions`) | `{{decisions}}` or `{{decisions:status=accepted;label=infra}}` in a paragraph | a table of the wiki's [decision records](#wiki) by number, narrowed by a **status** and a **label** when given, up to 500, read when the page is shown |
  | Include a page (`/include`) | `{{include:<page ID>}}` in a paragraph | another page of the same wiki shown in place, with the page's title linking to it. It is read as the person reading would read it, so a page that is gone, or not in this wiki, shows only that it can't be shown, and a page never includes itself or what the page it includes includes. Work item cards and tables in an included page show as their text. Shown in the app and in print, not on public links |

  The same blocks are in the **Insert block** menu in the toolbar of both editors. A date, status, report or included
  page is made in a small dialog, and choosing the same entry with the cursor in one changes it.

  The editors and the Markdown preview show the blocks as the text they are until the page is saved. A block written
  wrongly, such as a date that isn't one or columns with no end, stays as written. The table of contents, columns, dates
  and statuses work on public links and in print. The blocks that read the wiki (child pages, properties, reports and
  included pages) are shown only to those who open the page in the app, so a public link hides them, and print shows
  all but properties and child pages. Blocks are free.
- **Export wiki as zip** (admins) and **Export page and subpages as zip** (anyone who can read the wiki, shown on pages
  that have subpages) download Markdown files in folders that follow the tree: a page with subpages has a folder named
  like it beside its file, and pages that share a name are numbered. Each file begins with the page's title and icon as
  front matter, and rich text pages are converted to Markdown as their own download is. The images and files the pages
  use are in the `_assets` folder, and the links in the pages are pointed at them and at each other, so the folder can
  be opened as it is by tools that read Markdown. Links to pages that aren't in the zip are left as their text. The zip
  is sent as it is made, and an export of more than 1 GiB is refused before anything is sent. Importing a Markdown file
  takes its title and icon from the front matter.
- **Export wiki for Notion** and **Export wiki for Confluence** (admins) and **Export page for Notion** and **Export
  page for Confluence** (anyone who can read the wiki, on any page) download a zip shaped for the tool, with the same
  size limit as the Markdown export. Each reader gets only the pages they may read, so restricted pages
  they can't open are left out. For **Notion**, the zip has the same folders, images and files as the Markdown export,
  each page's first heading is its title (with its icon), and its owner, labels, review date and verification follow
  as a list; use Notion's Import, choose Text & Markdown, and pick the zip. For **Confluence**, the zip is what its
  HTML importer reads (Spaces, Import from other tools, HTML): one folder, which becomes the space, with a file for
  each page named by its title, and the images of each page in a folder named like it. The importer has no way to read
  a page tree, so every page is at the top of the space, and links between pages and to files are left as their text.
  Task lists and toggles become text, and files are left out, as the importer ignores them. Both zips say what was left
  out (`_export-summary.md` for Notion, an Export summary page for Confluence), by page where it differs: comments,
  history, watchers, public links, covers, decision record and runbook fields, and formatting the tool can't say.
  Pushing pages straight to either tool is not part of this. Exports are free.
- **Export wiki as HTML site** (admins) and **Export page and subpages as HTML site** (anyone who can read the wiki, on
  any page) download a zip of a website that needs no app, for an archive, a handover or a static host. Unzip it and
  open `index.html`. There is a file for each page, in folders that follow the tree, with a navigation tree,
  breadcrumbs and working links between pages. Images, files and the stylesheet are in `_assets`, and the pages ask
  nothing of any other server, so an image from another site becomes a link to it. In a wiki of more than 250 pages,
  each page's navigation shows the top pages and its own branch, and `index.html` lists every page.
  - Each page shows its cover, icon, image captions, owner, labels, review date, verification and decision record. Tables, task lists, code
    blocks, callouts, columns, toggles (open, so that they print) and the other blocks are laid out, and printing a page
    leaves out the navigation.
  - Blocks that read live, such as work item tables and cards, reports, decision logs, child pages and included pages,
    are a snapshot of what the person exporting can see at that moment. A page's first 50 are shown.
  - Pages the person can't read are left out, as are comments and history. Links to pages that aren't in the
    zip, and to other places in the app, are left as their text. Equations and diagrams stay as they are written.
  - The text the export adds, such as property names, is in English.
  - The size limit is that of the Markdown export, and each person can make 10 HTML sites in 15 minutes. It is free.
- Who reads and writes depends on whose wiki it is. Viewers only ever read.

  | Wiki of | Who reads | Who writes |
  |---|---|---|
  | A project | Everyone who can open the project | Its members, until the project is [archived](#archive-a-project) |
  | A team | The team, and admins of its department or organization | The same, apart from viewers |
  | A department | The department, and admins of its organization | The same, apart from viewers |
  | An organization | Everyone in the organization | The same, apart from viewers |

  Being in one of a team's projects doesn't open the team's wiki.
- What you type and haven't saved is kept as a draft in your browser, so that closing it, a crash or being logged out
  doesn't lose it. The page offers to continue from the draft or discard it, and saving, cancelling or logging out
  removes it. A draft stays on that browser only, and a wiki keeps one for a new page. Images and files added to a page
  that isn't saved are removed after a day, even if a draft still shows them.
- Type `@` in rich text to mention someone who can read the wiki. In Markdown, a mention is written
  `[@Name](mention:their-user-id)`. Whoever a save newly mentions is notified, and emailed if they choose to be emailed
  about mentions.
- Owner admins can save a page as a template from **Templates** beside the page tree, up to 50 a wiki, and anyone who
  writes can start a new page from one. Saving templates needs a subscription where the instance requires one. The pencil beside a template opens it in the page editor, in rich text or Markdown, to change its name and
  content; pages already made from it are left as they are, and the images it shows are kept.
- Where the instance turns it on, owner admins can give a page a **public link** that anyone who has it reads without
  signing in: that page and its images only. The page is marked as public for everyone who opens it. Deleting the page
  removes the link. Making one needs a subscription where the instance requires one. Choose **This page and its sub
  pages** and visitors also get the tree below the page, to move between its pages, and nothing above or outside it:
  pages added under it later are included, pages moved out or deleted stop being served, and links in them to other
  pages of the wiki show as plain text. **Stop sharing** ends all of it, and a new link keeps no earlier choice.
  As anyone who can write the wiki can add or move a page under such a page, which makes it public, the dialog warns of
  it and offers **Only admins can add pages under a publicly shared page**. It is off until an admin turns it on, and
  applies to the whole wiki: others can then still edit the pages that are already public, but can't create, move, clone
  or send a page into a shared tree.
- Limit who can read or change a page with **Restrictions** in its **More actions** menu, for the page's owner and the
  admins of the wiki's owner. Choose to let only the people you pick read it, and separately only the people you pick
  change it (**Edit** beside a name lets that person change the page, not only read it). The pages below it are held to
  it too, and can narrow it further but not open it up again; the page shows which page above it restricts it. The
  page's owner and the admins of the wiki's owner, global admins included, can always read and change it. Someone who
  can't read a page does not find it: it is missing from the page tree, search, recent changes and their authors, the
  home page and pins, favorites, watches, recent pages, work item links, backlinks, reports, included pages,
  notifications and emails, exports, MCP, versions, comments and the trash, and asking for it by address says it is not
  found. Someone who may read but not change a page sees it marked, without **Edit**, and can still comment. Restricting
  who can read a page ends its public link and those of the pages below it, and such a page can't be given one, saved
  as a template, or have webhook events sent about it. Copying a restricted page, with **Clone** or **Send to**, keeps
  its restriction and lets in the person who copied it; a page restricted by one above it can't be sent to another wiki,
  and a copy of a page leaves out the restricted pages below it that its copier can't read. Moving a page out from
  under the page that restricts it opens it to everyone its new place allows, so the wiki asks first. A page that
  leaves the trash without the restricted page above it, because that one is still deleted or is deleted forever, keeps
  that restriction as its own. Deleting a page, or moving it to another wiki,
  needs the right to change every page below it. Setting a restriction needs a subscription where the instance requires
  one, lifting one doesn't. Images and files are kept per wiki and are served by their unguessable address to anyone who
  can open the wiki, whichever page shows them.
- **Sign-off** asks named people to approve a page before it is relied on, such as a runbook or a decision
  record. The page's owner, or an admin of the wiki's owner, opens **Ask for sign-off** under its title, picks up to 20 **reviewers** from the
  people who can open the wiki, and chooses whether **every reviewer** or **at least a number of them** must approve.
  The page is a **Draft** until **Ask for review** is chosen, which notifies the reviewers (and emails them where it is
  on) and makes it **In review**; **Ask again** nudges those who haven't decided on the version as it is now. A reviewer
  who reads the page chooses **Approve**, or **Request changes** with a comment saying what is needed, on the version they
  read: if it was saved since, the decision is refused and they read it again. The page is **Approved** once enough
  reviewers approved, and **Changes requested** while any reviewer's request stands. An owner who is not an admin can't
  approve their own page, though they can request changes. The page's owner and creator, and
  those watching it, are notified of each decision. The status shows on the page, in the page tree, and can be searched
  from the wiki search **Filters**. Each decision is kept in the **Sign-off history** with who, when and which version.
  A later edit takes decisions back, so a page that was approved is **In review** again and shows **Changed since
  approval**; the **Edits that leave decisions standing** setting lets a save that changes the text by no more than that
  many characters keep them, measured against the text of the version each was made on, so replaced text counts even
  when the length is the same (0 is any edit). Removing every reviewer ends
  the sign-off but keeps its history. Reviewers who only have viewer access to the wiki can't decide. A
  project's webhooks can choose `wiki.approval_requested` and `wiki.approval_decided`.

  ![A page in review, with who has decided](img/wiki-approval-in-review.png)

  ![Choosing reviewers and the rule](img/wiki-approval-reviewers.png)

  ![A reviewer requesting changes with a comment](img/wiki-approval-decision.png)

  ![A page changed since it was approved, with its history](img/wiki-approval-changed.png)

  ![Searching the wiki for pages in review](img/wiki-approval-search.png)
- Discuss a page in the comments below it, with replies, reactions and @mentions. Viewers read them. Writers edit and
  delete their own, and owner admins anyone's.
- Star a page to list it under **Favorites** above the page tree. Favorites are your own, and viewers have them too.
- Give a page an emoji icon and a cover, a color or an uploaded image, with **Icon and cover** in the **More actions** menu above it. They are not part of the page's history.
- While writing a page, drag the grip beside a paragraph, list, table or other block to move it, or press Alt+Shift+Up or Down with the cursor in it.
- Click an image on a page being written to choose its width and give it a caption. In Markdown the caption is the image's title, `![description](address "caption")`.
- Owner admins can **import from Confluence**: export a space as HTML and upload the zip, up to 200 MB. Its pages keep
  their tree and the links between them, with images and attached files. Information panels, code, task lists and
  expands become their like; other macros are kept as text. Images and files of a type or size the wiki does not take,
  or over the storage limit, are left out and counted. Importing needs a subscription where the instance requires one.
- Admins with a [connection](#connections-premium-only) to Confluence can import a space through it instead of uploading
  an export.
- Anyone who can change the wiki can **import from Notion**, with no subscription. In Notion, export the pages (Export,
  with subpages included) as **Markdown & CSV** or **HTML**, and upload the zip, up to 200 MB. Notion's zip inside a
  zip is read too. Choose a page to import **under**, or the top of the wiki; it starts as the page being read. Pages
  keep their tree, the links between them, images and attached files, and a database's pages keep their properties as a
  table at the top. Callouts, toggles, task lists, code and tables become their like. Databases (their CSV tables)
  are left out, and listed by name along with a count of the parts of pages that couldn't be brought across, and of
  images and files of a type or size the wiki does not take. Pages are only added, and nothing in the wiki is changed or
  overwritten; text goes through the same cleaning as any page. The zip is read by this server, so it works without
  outbound access.
- **Import from Notion** also reads from Notion directly, through a [Notion connection](#connections-premium-only), which
  needs a subscription where the instance requires one, and this server being able to reach `api.notion.com`. Choose
  **Notion integration**, then the connection, **Find pages**, and tick the pages to import (their subpages come with
  them). Only the pages shared with the connection's integration are listed. The connection's token is stored
  encrypted, is only sent to Notion, and is never logged. Notion allows about three requests a second, so a large
  import takes a while. Files Notion hosts are copied into the wiki, and links between the pages are kept.
- Saving a page that shows an image from elsewhere in Thunderdome warns you, as some of its readers may not be able to see it.
- A toggle is a section that folds away under its title. Add one with its button or by typing `/toggle`. It is open while being written, and closed to readers. In Markdown it is written as HTML, `<details>` with a `<summary>`.
- A callout points something out as a note, tip, important, warning or caution. Choose one from the style list, or type `/` and its name. In Markdown it is written as GitHub writes it, a quote that opens with `> [!NOTE]`.
- A diagram is written as [Mermaid](https://mermaid.js.org/) and an equation as LaTeX, and both are drawn when the page is read, on shared pages and in the print view too. Type `/diagram` or `/math` in rich text to start one, with a preview of it beside the page as it is written. In Markdown a diagram is a fenced block of `mermaid` and an equation block one of `math`, and an equation among words is written between dollar signs, as `$x^2$`, which GitHub does too. A price such as `$5 and $6` is left as words. The source stays in the page as text, so it is saved, converted between rich text and Markdown, versioned, compared and searched like the rest. What can't be drawn is shown as its source, with the reason. Diagrams are drawn in strict mode, so a script, link or HTML in one does nothing, and the libraries are only downloaded by a page that has something to draw.
- A page with three or more headings lists them under **On this page**, above its text.
- Selecting text in rich text shows a small bar over it with bold, italic, underline, strikethrough and link.
- Type `[[` in rich text to link to another page of the wiki by its title, or in a team's wiki to its [working agreement](#working-agreement). In Markdown, a link to a page is an
  ordinary link to its address. Each page lists the pages of its wiki that link to it.
- Where Projects is on, the command palette (Ctrl+K, or Command+K) also searches the titles and text of the pages of
  every wiki you can read. Pages of archived projects, and of projects with the wiki turned off, are left out.
- A work item's key written in a page, such as `TD-12`, links to the item for readers who can open it, and the item
  lists the pages that name it. Only the keys of the wiki owner's projects are read, in capitals, and a key two of them
  share is left as text. Items created after a page was saved are linked at its next save.
- **Links between things.** Type `[[` in rich text to link to a page, and the same list also offers the work items,
  retrospectives, storyboards and Planning Poker games you can open, found by their title (or a work item's key). Type `#` and the
  start of a work item's key or title to link to a work item. The same pickers work in work item descriptions and
  comments. Links go by ID, so a page that is moved or renamed is still found, and **Pages linking here** on a page, and
  **Wiki pages** on a work item, list the pages you can read that link to it, by address or by key.
- A link to something that was deleted is shown struck through, and one to something you can't open is shown dotted with
  "You do not have access to this link", without saying what it is called. Which links you see follows what you can open:
  a retro or storyboard you have not joined, a work item of a project you can't open, or a page restricted to others.
- **Broken links**, below the page list, lists the links in the wiki's pages whose page, work item, retro, storyboard or
  Planning Poker game has been deleted, with the page they are in and what the page calls them. Links to something that exists
  but that you can't open are not listed. Searching a wiki also lists the work items, retrospectives, storyboards and Planning Poker games
  you can open that have the words, under **Linked items**. Markdown pages link with the address of the target; the
  pickers are for rich text.
- If someone else saves a page while you are editing it, saving tells you so and shows their version. Your text stays in
  the editor, to save over theirs or to copy what you need before cancelling.
- **History** lists every save of a page, with who and when. Choose one to see what that save changed, how it differs
  from the page now, or the page as it was. The comparison is of the text; a change of formatting alone is only pointed
  out. **Restore this version** saves the old title and text as a new version, so nothing is lost.
- **Recent changes**, below the page list, lists the wiki's pages by their last change, newest first, with who made it
  and when: new, edited, moved and restored pages, and, for those who can see the trash, deleted ones. Narrow it by
  person and by dates. An edited page's **View changes** opens its history at what that save changed. Tick **Show this
  when the wiki opens** to see it whenever you open that wiki without a page; this is kept by your browser. Each page is
  listed once, so a move or restore replaces the edit before it, and only the page you moved, deleted or restored is
  listed, not those that went with it. Changing only the icon or cover is not listed.
- Deleting a page moves it and the pages under it to the **Trash**, below the page list. Admins of whose wiki it is, and
  admins above them, can delete any page, others only pages they created, and only when they also created everything
  under them.
- Restoring from the trash brings back what was deleted together, where it was, or at the top if the page above is still
  deleted. Who can restore follows who can delete. Only admins can **Delete forever**, which removes the pages and their
  history. Viewers can read history, but not the trash.
- Each project can turn its wiki off with its [features](#turn-off-features-a-project-doesnt-use).
- A page holds up to 1 MB, and a wiki up to 2,000 pages, those in the trash included.
- Removing an organization, department, team or project removes its wiki.

#### Keyboard shortcuts for wikis

On a wiki, press **?** to list them. Keys that type a character work when you aren't typing in a field and no dialog is
open. Viewers are only offered what they can do, and **?** works for everyone who can read the wiki, with Projects on or
off.

| Keys | What they do |
|---|---|
| **J**, **K** | Open the next and the previous page, in the order of the page list |
| **E** | Edit the open page (writers) |
| **N** | Start a new page below the open one (writers) |
| **M** | Go to the box for a new comment (writers) |
| **W** | Watch the open page, or stop watching it |
| **Ctrl** or **Command** with **Enter** | Save the page being written, from inside the editor too |
| **?** | List the shortcuts |

Single keys can be turned off in your profile, as described under
[keyboard shortcuts for Projects](#keyboard-shortcuts-for-projects); **Ctrl** or **Command** with **Enter** still works.
They follow the key's place on the keyboard where a layout types another alphabet.

#### Wiki files

Where the server allows [attachments](#attachments), the paperclip above a page's body, `/file`, dropping or pasting adds
a file to a page in either mode. It shows as a link with a paperclip, which downloads it.

- The types and the largest size are those of work item attachments. Files are not scanned for viruses.
- With subscriptions, adding files needs a team or organization subscription. Files already added can still be
  downloaded without one.
- A project's wiki shares the project's attachment total with its work items. Every other wiki has a total of its own,
  of the same size.
- Everyone who can read the wiki can download its files. A link copied to somewhere its readers can't open the wiki
  won't work for them.
- To remove a file, take its links out of the page. It is deleted a day or more after no page or earlier version links to
  it (for a project, no work item either), so an earlier version can still be restored with its files.

#### Markdown pages

Choose **Rich text** or **Markdown** above the body while writing a page.

- Markdown is CommonMark with GitHub's tables, task lists, strikethrough and bare links, and footnotes. HTML in it is
  kept as far as it is safe. Mention someone with `[@Name](mention:their-user-id)`.
- **Write**, **Preview** and **Split** show the source, what it will look like once saved, or both. Rich text has a
  **Preview** too. Images can be pasted, dropped or chosen in both.
- A Markdown page keeps your source exactly as written. Markdown that would take far too much to render, such as a table
  of over 100,000 cells or quotes nested more than 100 deep, is turned down.
- Switching between the two converts the page. Switching back without changing anything gives you what you had, and
  saving without changing anything keeps how the page was written. Once you write in the other mode, the page is saved
  that way.
- What the other mode can't hold is listed before you switch. Rich text loses footnotes, other HTML, table column
  alignment, and the difference between tasks and other items in one list. Markdown loses alignment and indentation.
  Underline, colors, subscript, superscript and resized images are kept in Markdown as HTML.
- **Import Markdown**, above the page list, makes a page of a `.md` file of up to 1 MB, named after the file. Images the
  file refers to by a relative path aren't brought along.
- The download button on a page gives you it as a `.md` file, converted first if it is rich text. Anyone who can read the
  page can download it. Images stay addresses in your Thunderdome, which only those with access can open.
- History keeps each save as it was written, so restoring a Markdown version brings its source back.

### Feedback portal

A project can have a public page where anyone, signed in or not, suggests ideas and votes for the ones they want most.
It is off until the project's admins turn it on. When subscriptions are enabled the project needs a subscription, and
without one its portal is not found. It is not found either while the project is archived or has **Feedback** turned
off under its features. Posts, votes and followers are kept. The instance needs `feature.project_feedback_portal`,
which is on to begin with, see [Configuration](CONFIGURATION.md).

![The public feedback portal](img/feedback-portal.png)

Admins set it up under **Feedback** in the project's sidebar:

- **Address** is the end of the public link, `/feedback/<address>`. Leave it empty to have one made up. Two portals
  can't share an address.
- **Portal title** and **Introduction** are shown at the top of the page.
- **Hold new posts until a moderator approves them** keeps new ideas out of the list until an admin approves them. It
  is on to begin with. Turn it off to show ideas as they come.
- **Require sign in to submit feedback** lets anyone read the portal and its posts, but only signed in people post and
  vote. A signed out visitor sees a **Sign in** prompt instead of the form and on the vote buttons, and returns to the
  portal after signing in. A post is attributed to the account, and its name and email are filled in from it, so the
  address isn't asked for twice. It is off to begin with, so existing portals stay open. Voting follows the same rule,
  there is no separate setting. The server enforces it: the public post and vote endpoints answer `401` without a
  session. When the instance sets `config.feedback_require_login`, see [Configuration](CONFIGURATION.md), every portal
  requires sign in and the setting is shown as on and locked.
- **Categories** group the ideas, up to 20. Posters choose one, and visitors can filter by them.
- **Turned away as spam** appears once the portal has turned something away. The portal keeps out bots without asking
  visitors to prove anything: a hidden field only programs fill in, and a signed token the form carries that shows how
  long it was open. Whoever runs the instance can also limit links, block texts, hold what fails those checks for a
  moderator, and turn away the same text sent again, see [CONFIGURATION](CONFIGURATION.md). Only counts by reason are
  kept, never what was sent. Programs using the API fetch the portal first and send back its `formToken`.

![Setting up the portal and moderating its posts](img/feedback-settings.png)

What visitors can do:

- Post an idea with a title, details, a category and an optional name, with an account when the portal requires one. Posts are plain text, so markup is removed, and
  they are limited in size.
- Vote for an idea once. The browser remembers the vote, and a signed in person's vote follows their account. A vote can
  be taken back.
- Give an email address to be told when an idea changes status. The address is never shown to other visitors. Every
  email has an unsubscribe link, which asks for a click before it removes the address from every idea of the project.
- Search, filter by category or status, and sort by votes or by newest.

What admins can do with a post, under **Waiting for approval**, **Open** and **Closed**:

- **Approve** a post, or **Delete** it.
- **Close** a post so it takes no more votes, or open it again.
- Edit its title, details and category, and set its status: under review, planned, in progress, shipped or declined.
- **Merge** a duplicate into another post. Its votes and the people who asked to be told move to that post, and nobody is
  counted twice.
- **Create work item** from a post that is not linked yet. The work item form opens with the title and details of the
  post, and its category and the name of who posted it added to the description. The email address is never copied.
  Change any field before saving, such as the type, status and assignee. Saving creates the item in the project and
  links the post to it in one step, so a failure leaves neither done. Project admins only, and free like Link.
- **Link** a post to a work item or a release. A linked post takes its status from the work and its status can't be set
  by hand: a work item in progress makes it in progress, a work item that is done makes it shipped and one that was not
  delivered makes it declined. Any other work item makes it planned. A release is planned until it is released, then
  shipped.

Everyone who voted or asked to be told is emailed when the status of a post changes, including when it follows its
work. They are told an idea shipped only once, even when its release is reopened and released again, and that email
links to the [release notes](#release-notes) when they are published. Notes published later send no email, and an idea
linked to a single work item can ship before its release, when the email has no link. Emails need `smtp.enabled`. Without it nothing is queued. Nothing is queued either while the portal is not found,
and emails still waiting then are not sent. Those of a locked portal wait until it is unlocked.

Moving a linked work item to another project unlinks its posts, which keep the status they had.

A work item that posts are linked to shows how many posts, votes and people asked for it, under **Feedback** on the
item. Only what is public is shown on the portal: nothing else of the project, such as work items, comments or people, is
visible to visitors.

An instance admin can [lock a portal](#public-links) that is abused. **Feedback** then shows that it is locked and why.

![A portal an admin locked, as its project sees it](img/feedback-portal-locked.png)

To keep bots out, posting and voting are limited for each address, a hidden field turns away simple scripts, and no more
than 200 posts wait for approval at a time. The limits can be changed, see [Configuration](CONFIGURATION.md).

### Turn off features a Project doesn't use

Under **Features** in the project's **Settings**, project admins can turn off the Board, Backlog, Sprints, Releases,
Timeline, Roadmaps, Reports, Time tracking, Planning Poker, Retrospectives, Story Mapping, Wiki, Traceability, Incidents, Services,
Feedback, Dependencies,
[Cycles](#cycles), [Cooldown](#cooldown), [Pitches and betting](#pitches) and [Hill charts](#hill-charts). Everything
is on to begin with except those last four, which the **Shape Up** pattern turns on.

- A feature that is off loses its sidebar link and pages, and its fields elsewhere. For example, without Releases work
  items have no release field, and without Time tracking there is no logging work or original estimate.
- Nothing is deleted. Everything comes back when the feature is turned on again.
- Without Sprints the backlog lists all unfinished work, including what was left in a sprint.
- Without the Backlog, sprints are planned on a [Sprints page](#without-a-backlog) of their own.
- Cycles are a way of running sprints, so turning off Sprints turns them off too.
- Traceability and Incidents are pages of the Reports, so turning off Reports turns them off too. Turn them back on from
  there, or leave Reports on and turn off just one of them.
- Without Incidents, incident work items show no response section. Without Dependencies, work items don't link to the
  dependency graph. Without Feedback, the project has no feedback page and work items no feedback section. Services,
  Traceability and Dependencies each stand alone, and the links between work items stay as they are.
- A project template, and so a project made from one, keeps its list of features that are off, as it does for the others.
- This only tidies up the app: the [API](#api-access) for a feature that is off keeps working.

### Archive a Project

An archived project is put away without deleting anything. Archiving is free. Admins of the organization, department or
team that owns the project can archive and restore it from **Settings** or the project list, which asks to confirm
before archiving.

- An archived project is read only for everyone, through the app and the [API](#api-access), and changes are refused
  with a "project archived" error. A banner on its pages says when it was archived and by whom.
- It is left out of project lists, pickers, **My projects**, global search, notifications and reports across projects.
  Turn on **Show archived** in a list to see archived projects with an **Archived** badge. The admin project list always
  shows them with their state.
- Links to its work items still open, read only, under the archived banner.
- Webhooks, automation, scheduled work, intake forms and code status rules stop running. Their settings are kept and they
  resume when the project is restored.
- Restoring makes the project editable again. Work items archived one by one stay as they were.
- An archived project still counts to storage, and its key stays taken.
- Through the API, `PUT` archives and `DELETE` restores at `.../projects/{projectId}/archive` of an organization,
  department or team, and at `/api/projects/{projectId}/archive` for project admins. The project list endpoints take
  `archived=true` to include archived projects, and leave them out by default.

### Favorite Projects

Star the projects you open most. Favorites are free and belong to you alone: nobody else sees them, and they aren't part
of a [project export](#export-a-project).

- Select the star beside a project's name, on its page or in a project list, to add or remove it. Viewers and people
  looking at an archived project can favorite it too, as it changes nothing in the project.
- Favorites come first in every project list, **My projects** and the project pickers, then the rest in their usual order.
  Turn on **Favorites only** in a list to see just them.
- The command palette (<kbd>Ctrl</kbd>+<kbd>K</kbd>) offers your favorites by name, as **Go to {project}**.
- A favorite is kept if you lose access to the project. It is left out of your lists while you can't open it, and comes
  back if you get access again.
- Through the API, `GET`, `PUT` and `DELETE` `/api/projects/{projectId}/favorite` read, set and clear it. Project lists
  carry `isFavorite` for the person asking, and take `favorites=true` to list only their favorites.

### Project status updates

Admins of a project, and of the team, department or organization that owns it, can post a status update on the
**Project** overview page: a health, one of **On track**, **At risk**, **Off track**, **Completed**, **On hold** or
**Cancelled**, and a note of up to 2000 characters. Everyone who can open the project can read them. It is free.

- The latest update is the project's health. It shows on the overview page, as a badge on the project lists and on
  **My projects**. **Show all updates** lists the earlier ones, newest first. A project with no update has no health.
- Updates are posted, not edited. An admin can delete one, and the health falls back to the update before it.
- **Follow updates** (anyone who can open the project) notifies you of every update posted, in the app and, if you chose
  that on the Notifications tab of your Profile, by email. **Stop following** ends it. Admins of the project and of its
  owner are told, without following, when an update changes the health. A first update saying **On track** is not news.
- An archived project can be read but takes no new updates.
- The **Delivery health** card on the Organization page lists the projects of the organization, its departments and
  teams whose latest update is **Off track** or **At risk**, off track first and then the newest, up to 50. It shows
  only projects you can open, leaves out archived ones, and is not there when there are none.
- Through the [API](#api-access), `GET` and `POST` `/api/projects/{projectId}/updates`, `DELETE`
  `/api/projects/{projectId}/updates/{updateId}`, and `GET`, `PUT` and `DELETE` `/api/projects/{projectId}/watch`. The
  project has a `health`.

### Workload across projects

Admins of a standalone team, a department or an organization can see the work planned across its projects, to tell where
effort is going and whether it fits what the teams can give. It needs a subscription of the team or organization. Open
**View workload** at the top of the owner's **Projects** page.

- A row for each project the list shows, and a total row. Archived projects are left out. The columns are the periods of
  a date range, by default the next 4 weeks by week. Days and months can be picked too, up to 104 columns.
- **Unit** is the original estimate in hours, story points, or the number of open items. Projects that turned off time
  tracking are left out of hours.
- Only open work counts. Done items, including those closed without being delivered, and archived items are left out.
- An item's weight is spread evenly over the working days from its start to its end date, so a period gets the part of
  it that falls in it. An item with one date sits on that day. Items with no dates go in the **Unscheduled** column.
  An item's own estimate counts even when work under it has estimates too.
- Items with no estimate in the unit are counted apart as **unestimated**. For points, values that aren't numbers, such
  as `?` or `XL`, count as unestimated. Open items need no estimate.
- With hours or points, a project that has sprints in the range shows a capacity line: what its members can give those
  sprints, after time off and allocation, prorated by working days to each period. A cell is flagged when its load is
  more than that capacity. A project without sprints, such as a Kanban one, or with sprints turned off, shows no capacity
  line, and a sprint with no capacity set adds nothing.
- Clicking a cell opens the project's work items, open and planned in that period. The **Unscheduled** column opens the
  items with no dates.
- Through the API, `GET /api/teams/{teamId}/workload`, `/api/organizations/{orgId}/workload` and
  `/api/organizations/{orgId}/departments/{departmentId}/workload` take `from`, `to` (YYYY-MM-DD), `unit` (`hours`,
  `points` or `count`) and `granularity` (`day`, `week` or `month`). The work items list takes `scheduledFrom`,
  `scheduledTo` and `unscheduled`.

### Who can open a Project

Organization and department projects are **private** unless made public.

- A private project is open to the owner's admins, people added to the project and members of its teams.
- A public organization project is also open to everyone in the organization, and a public department project to
  everyone in the department.
- A team project is open to its team.

Removing someone from an organization, department or team also removes the project roles they were given there.

### Members and Invites

A project's **Users** page lists the people added to it. Project admins can add people there.

- Anyone already in the project's organization, or its team when it has no organization, is added right away and
  emailed.
- Anyone else is emailed an invite that lasts 30 days, through a link that lasts 24 hours. Expired invites stay listed
  for 30 days and can be resent, which gives them another 30 days.
  With subscriptions enabled, inviting and resending to them needs a subscribed project.
- If you were invited from outside the owning organization (or the team, for a team without one), **Leave project**
  removes you. Its own members can't leave, a project admin can remove their role.

Giving someone the project `ADMIN` role lets them manage its members, teams and linked sessions, not edit or delete it.

### Teams and Sessions

On the **Users** page of an organization or department project, project admins choose which teams take part.

From the project page you can create games, retrospectives and storyboards, or use **Add existing** to add ones you
facilitate. A session created in a team project belongs to that team. In other projects you can optionally pick one of
the project's teams you belong to.

### Work Items

A project's **Work items** page lists its work in priority order. Everyone who can open the project can create, edit,
assign and reorder items. Deleting one is limited to project admins and the person who created it.

![A work item with its description, fields, comments and linked work](img/project-item.png)

- Choosing an item anywhere in the app opens it in a dialog over the page you are on. The address changes with it, so it
  can be shared or reloaded, and Back closes it. **Open full page**, beside the close button, goes to the item's own
  page, as does opening the link in a new tab.
- An item shows its description, child items, links, comments and history on one side and its other fields on the other.
- Change anything where it is. Fields are saved as soon as you choose a value, or when you leave a text or date box.
  The title and description have **Save** and **Cancel**. Leaving an unsaved title, description or comment asks first,
  whether you close the dialog, go elsewhere in the app or use the browser's Back or Forward button. Reloading or
  closing the page brings up the browser's own warning.
- Saving one field leaves the others as they are stored, so it doesn't undo changes someone else has made meanwhile.
  Two people editing the same field: the later save wins.
- Each item has a key made from the project key and a number, such as `APP-12`. Numbers are never reused.
- Epics contain stories, bugs, tasks, spikes and custom types, which in turn contain sub-tasks. A parent is optional.
- **Skills needed.** In a project that belongs to an organization with profiles on, anyone who can edit an item can give
  it up to 10 skills from the organization's [Skill Catalog](#skill-catalog) on the item's page or dialog. The assignee
  list then shows, under each name, which of them the person has and at what level, or wants to learn. It never stops an
  assignment. Only skills the person shares on their [profile](#skills-on-profiles) are shown, and only to members of the
  organization; people from outside it can still be assigned. Skills waiting for approval and retired skills can't be
  added, and those an item already has stay. Merging catalog skills carries over to items, and moving an item or
  project to another organization drops them, along with their history. History does not show skills while profiles are
  off. Through the API, send `skillIds` when creating or changing an item, list the choices with
  `GET /api/projects/{projectId}/item-skills` and who has them with
  `GET /api/projects/{projectId}/items/{itemId}/skill-holders`.

  ![The assignee list showing who has the skills a work item needs](img/work-item-skills-assignees.png)

- Drag items to reorder them. Reordering is off while the list is filtered.
- **Who is dragging.** On the work item list, the board and the backlog, an item someone is dragging stays in place for
  everyone else, dimmed and marked with their name, and no one else can move it until they drop it. A move made meanwhile
  is refused with a message and the item goes back to where it is, through the API as `409` with `ITEM_LOCKED`. The hold
  is kept in memory, never saved, and is let go of when the item is dropped, when the person leaves, or when they stop
  renewing it for 10 seconds. Viewers can't hold items.
- **Clone** makes a copy of an item, named "Clone of" and its title, and opens it. The copy has the original's
  description, type, priority, story points, labels, assignees, skills still in use and parent. You are its reporter, it takes the first
  status offered and goes to the end of the order. Its checklist and acceptance criteria are copied with none checked or met. Sub-items, comments, attachments, links, sprint, release
  and dates are not copied. An archived item can be cloned, and its copy is active.
- **Move to project** (project admins) moves an item and its sub-items to another project you work in. They get the next
  keys of that project, and their old keys and links still lead to them (a link to the old project redirects, and
  searching an old key finds the item). Comments, links, attachments, web links, logged work, history, images and
  watchers go along.
  The item's own parent stays behind, sprint and release are cleared, as are the skills of another organization, and people who can't open the new project are no
  longer assigned or watching. Types, statuses and priorities the new project lacks under the same key are matched
  by you in the dialog, or copied into the project's owner if you manage it. When subscriptions are enabled the source
  or the target project must be subscribed.
- Tick the boxes beside items on the **Work items** page, the **Board** or the **Backlog** and choose **Edit selected** to
  change them together: status, type, priority, parent, assignees, sprint, release, start and end date, original
  estimate, custom fields, and labels to add or remove. Each box starts at **Don't change**, and dates, the estimate
  and custom fields have **Clear** to empty them. A parent can be chosen when the items, or the type chosen for them,
  are on one hierarchy level. Items are changed by the same rules as one by one (workflow, hierarchy, release and sprint
  rules), and when any of up to 500 items can't be changed none is. Viewers have no boxes. The API is `PUT
  /api/projects/{projectId}/item-bulk`.
- The work item list and board can be filtered by type, status, priority, assignee, reporter, parent (the items under
  it), label, release, sprint, flag and state, and searched. The filters are in the page's address, so copying it
  shares the view and reloading keeps it. **Save view** names the filters that are set, and the **Saved views** box
  applies one again, in any project page that has the filters. **Update view** replaces a saved view with the filters
  set now, and **Delete view** removes it. Saved views are your own, up to 50 in each project, and viewers of a
  project have theirs too. A project admin ticks **Share with the project** when saving a view, or uses **Share with
  the project** on a saved one, and everyone who can open the project then sees it under **Shared with the project** in
  **Saved views**. Anyone can open a shared view and change the filters for themselves, and only project admins update,
  stop sharing or delete it. A project shares up to 50 views, apart from each person's own. Shared views go into
  project templates and the project export, with the filters that fit another project: those that name people,
  sprints, releases, parent items or custom fields are left out. The API takes `shared` on the item view endpoints.
- The work item list has a **Query** box for what the filters can't say, written like
  `type in (Bug, Story) AND priority = High AND (assignee = me() OR reporter = me()) AND updated >= -7d ORDER BY
  priority DESC, updated DESC`. It narrows the list beside the filters, which keep working, and **Save view** keeps it
  with them. The box completes field names, operators and the names the project has, and a query that can't be run says
  at which character it went wrong.
  - **Fields:** type, status, statusCategory (todo, in_progress or done), priority, assignee, reporter, parent (an item
    key), label, release, sprint, key, title, text (the search of the filters), created, updated, startDate, endDate,
    points, estimate, score, flagged, techDebt, archived, and custom fields by name, in quotes when the name has spaces
    (`"Customer tier" = Gold`).
  - **Operators:** `=`, `!=`, `in (...)`, `not in (...)`, `<`, `<=`, `>`, `>=`, `~` for contains (title, text and
    custom text fields), `is empty` and `is not empty`, joined by `AND`, `OR` and `NOT` with brackets, and
    `ORDER BY` one to three fields, each `ASC` or `DESC`. `AND` binds tighter than `OR`. Words are not case sensitive.
  - **Values:** names or keys, not IDs: `status = "In review"`, `type in (Bug, Story)`. A name that matches nothing is
    an error, not an empty list. `me()` is you, `activeSprint()` the running sprints and `unreleased()` the releases
    not shipped. Dates are `YYYY-MM-DD` or relative to today: `-7d`, `+2w`, `-1m`, `+1y`, `today()`,
    `startOfWeek()` (a Monday), `endOfWeek()`, `startOfMonth()`, `endOfMonth()`, `startOfYear()` and `endOfYear()`,
    in your own time zone. A day covers all of it, so `created = -1d` is anything yesterday.
  - Items that are archived are left out unless the query mentions `archived`. `ORDER BY` replaces the sort of the
    list, and grouping still comes first.
  - A query is read on the server and every value is a parameter of the SQL, never part of it. It is at most 1000
    characters, 25 conditions, 6 levels of brackets and 50 values in a list.
  - The API takes it as `query` on `GET /api/projects/{projectId}/items`, with `tz` for the IANA time zone of its
    days (UTC when left out). A query that can't be run answers 400 with the message and position.
- **My work** also holds **views**: queries over the work items of every project you can open, as a table with the
  project as a column. It takes the same query as the work item list, with these changes: types,
  statuses and priorities match by name or key, as projects name them their own way, and a name no project has gives no
  items instead of an error; `project = APP` or `project in (APP, WEB)` narrows to projects by key or name;
  `watcher` joins the fields; custom fields are read in one project at a time, so they aren't offered here. Archived
  projects are left out unless **Include archived projects** is ticked, and a project you can't open adds nothing.
  **Group by** puts the items under headings by project, type, status, priority, first assignee, sprint or release.
  Items are in the order of the query's `ORDER BY`, newest change first without one, so they can't be dragged.
  **Export CSV** downloads up to 1000 of the results. **Save view** keeps the query and grouping as a view of your own,
  or shares it with a team or organization you administer, whose members then see it under **Shared with you** and can
  open it but not change it. A person saves up to 50 views of their own, and a team, department or organization shares
  up to 50. **Assigned**, **Reported** and **Watching**, which are the lists of **My work**, are views everyone has and
  can't be changed or deleted. The API is `GET /api/users/{userId}/item-query`, and `/item-query-views` for the
  saved ones, which also takes `scope` `department`.
  - **Editing several:** tick items (or the box in the header for all that are listed) and choose **Edit selected** to
    change status, type, priority, assignees, start and end dates and labels together. Types, statuses and priorities
    are offered by name across the chosen projects and matched by name or key in each. Each project applies the change
    by its own permissions and workflow, through `PUT /api/projects/{projectId}/item-bulk`. A project without the
    name, one you can only read or an archived one is left unchanged and listed with the reason; where a project
    rejects the change because of some of its items, the others are still changed. Sprint, release, parent, custom
    fields, estimates, tech debt and archiving are changed in a single project's work item list.
- The work item list has two layouts, **List** and **Table**. The list is in rank order, and dragging an item
  changes its place. The table shows one row per item and a choice of columns: key, title, type, status, priority,
  story points, original estimate, assignees, reporter, sprint, release, parent, labels, dates, created and updated. **Columns** picks
  them. Pressing a header sorts all of the project's items by that column, not only those on the page, first
  ascending, then descending, then back to the rank. Items without a value (no priority, no sprint, no dates) come last
  either way, and story points sort as numbers. Status sorts by its category, then the order of the statuses. **Group
  by** puts the items under headings by type, status, priority, first assignee, sprint, release or parent, with the
  sort applied inside each group. Groups are cut at the page, so a group continues on the next page. The layout,
  sort, grouping and columns are in the address too, and **Save view** keeps them with the filters, so a saved view
  can be a table.
- Project pages are live. While a project's work item list, board, backlog, sprint, release or an open item is shown,
  changes appear without reloading, over a websocket at `/api/projects/{projectId}/live`. The
  socket only says what changed, pages read it through the API as they always do, so it needs no setup beyond what
  the other websockets use. An open item holds off while there is unsaved typing in its title or description and
  updates once it is saved or given up. An item open in a dialog over a page without a live connection to its project, such as My work, checks for changes every 15 seconds while the tab is visible. Your own changes are announced too, so a second tab of yours updates.
- On an item, **Add child** opens the form with the parent filled in, and a title alone can be added with the box
  below the child items. Progress counts the children with a **Done** status.
- Labels are typed on the item, up to 10. The project's labels are suggested, and capitals don't make a different
  label: a name is written the way the project's label has it. Typing a name the project doesn't have adds it, gray.
  Filter the list or board by one.
- Project admins manage the labels in the **Labels** section of the project's settings. Each label has a color, shown
  wherever the label is, and a count of the work items that have it. **Edit** renames a label or changes its color:
  a new name is given to every work item that has the label, archived ones too, and shows in their history.
  **Merge** on a label takes labels you choose into it: items that had any of them get this one, once each, and the
  merged labels are removed. **Delete** takes a label off the items that have it. A project has up to 500 labels. The
  API has `GET` and `POST` on `/api/projects/{projectId}/labels`, `PUT` and `DELETE` on `/labels/{labelId}` and `POST`
  on `/labels/{labelId}/merge` (the others only for project admins). Labels already on items when this was added
  became labels of their project, gray.
- **Original estimate** is how many hours an item was first expected to take, up to 1000 with two decimals, such as
  `6.5`. Leave it empty for none. It is set in the form and in the item's fields, can be a table column and sorted by,
  shows in the **Time tracking** summary next to what is logged and remaining, shows in the item's history, and is
  copied by **Clone**. In the API it is `originalEstimateHours`, 0 for none.
- **Flag item**, in the item's **Actions** menu, marks an item that needs attention. It asks in a dialog for a reason,
  which is optional and up to 500 characters. A flagged item shows a small flag icon by its title, with the reason when
  you point at it, and a **Flagged** badge on the list and the board. **Flagged only** in the filters lists just them.
  Anyone who can edit the item can change the reason from the **Actions** menu, or select the flag icon to see who
  flagged it and why and **Clear flag**, giving a reason for clearing it if they like. Flagging, changing and clearing,
  with the reasons given, show in the item's history, and an archived item keeps its flag as it is.
- The reporter is whoever creates the item unless changed. Members of the project's organization, or of its team when
  it has none, can search everyone there, including people who can't open the project. Others can only pick from those
  with access to it.
- Descriptions support formatting, colors, tables, links and images. Paste, drag in or choose an image, which only
  people with access to the project can see. Images wider than 4K are scaled down, and uploads can be turned off with
  the `feature.project_image_uploads` setting.

### Sprints and the Backlog

Choosing how to work? The guides at `/guides/scrum`, `/guides/kanban`, `/guides/shape-up` and `/guides/choosing-a-way-of-working` compare
the ways.

The Project Management guides, from release planning to service ownership, are listed at `/guides/project-management`, and the Feedback and Growth guides, from SOIA feedback to feedback loops, at
`/guides/feedback-and-growth`.

New to the practices? The guides at `/guides/sprint-planning`, `/guides/sprint-review` and `/guides/backlog-refinement`
explain them.

A project's **Backlog** page plans its work into sprints. Everyone who can open the project can create, edit, start and
complete sprints. Deleting one is limited to project admins.

![The backlog of a project with the sprint being planned](img/project-backlog.png)

- The page shows the active sprint, then planned sprints, then the backlog: unfinished items that aren't in either.
- Drag items between them and into order, or use **Move to** on a row. The order is the same as on the **Work items**
  page. A sprint can also be set in the item form, and the work item list filtered by it.
- One sprint is active at a time. In an organization or department project, a sprint can belong to one of
  the teams taking part, set in the sprint form, and each team runs one sprint at a time alongside the others, and one
  runs for the sprints without a team. A team can't be changed once its sprint has started. Capacity for a team's sprint
  lists that team's members, and velocity counts its sprints. The backlog can be filtered to one team, and the API takes
  `teamId` on a sprint and as a filter on `GET /projects/{projectId}/sprints` and `/velocity`.
  A new sprint is suggested to start the day after the last one of its team ends, after the cooldown when **Cooldown**
  is on, and never before today. Choosing a start date, there or at **Start sprint**, suggests an end date: the same
  length as the **Sprint length** set in the project's settings, from 1 to 26 weeks, and 2 weeks until it is set. The
  suggestion follows the start date until you type an end date. Dates a sprint already has are kept. Project
  templates keep the sprint length.
- Moving an item with sub-items offers to move them too. A new sub-item starts in its parent's sprint, unless that is
  completed.
- Points are counted once: an item's own are skipped when items under it in the same sprint have points. Values that
  aren't numbers don't count.
- **Skill gaps.** The page of a sprint that isn't completed lists what its unfinished items
  [need](#work-items) that is thinly held: a skill nobody has, one only people learning it have, or one a single person
  has, with the items that need it. A team's sprint counts that team; a sprint of the whole project counts every member
  of the organization who can be assigned. A holder at any level counts, and only skills people share. People outside
  the organization and disabled members don't count. Only members of the organization see the list, and it is hidden in
  projects without an organization or with profiles off. It doesn't consider availability or capacity. Through the API,
  use `GET /api/projects/{projectId}/sprints/{sprintId}/skill-gaps`.

  ![The skills a sprint's unfinished items need that are thinly held](img/sprint-skill-gaps.png)

- **Complete sprint** asks whether unfinished items go to a planned sprint, back to the backlog, or are dropped. Done
  items stay.
- **Drop** closes unfinished work you've decided not to do. Pick the status it gets, from those that close work
  [without delivering it](#closed-without-being-delivered); **Won't Do** is preselected. Unfinished sub-items are
  dropped with their parent, including those outside the sprint, and the dialog says how many. Dropped items stay in
  the completed sprint, where you can find and reopen them. An item whose workflow doesn't allow the status goes to the
  backlog instead (a sub-item outside the sprint is left as it is), and you're told which ones.
- What was in a sprint when it started and when it was completed is kept, so later changes don't alter a completed
  sprint's figures. A completed sprint takes no new items.
- **Reopen**, on a completed sprint, makes it the active one again, so it's refused while another is running.
  Unfinished items that moved when it was completed come back, unless they have been moved since or the sprint they
  went to has started. Dropped items get their previous status back, unless their status or sprint has changed since
  or they have been archived. What was recorded at completion is discarded until it is completed again.
- Choose a sprint's name for its page. It shows the goal, dates and progress, with its items by status. Once
  completed it shows what was committed at the start and what was completed, added after the start and removed, as
  recorded then. Items closed [without being delivered](#closed-without-being-delivered) are listed as **Dropped**.
  Items deleted since are missing from it.
- Deleting a sprint removes what was kept of it and returns its items to the backlog.

#### Without a backlog

Turn off **Backlog** to run sprints, or cycles, with no list of everything unplanned, as Shape Up does. A **Sprints**
page, **Cycles** in a project with cycles, takes its place in the project's menu.

- It lists the running, planned and completed sprints, to create, edit, start, complete, delete and estimate as on the
  Backlog page, with the same team filter. Items can be moved between the listed sprints and into order.
- Work that isn't in a sprint is found under **Work items**, and put in one from its sprint field.
- Completing a sprint offers to move unfinished work to a planned sprint or drop it, and chooses neither for you
  without a planned sprint, unless cycles are on, which drop by default. Only when there is neither a planned sprint nor
  a status to drop into can the work be taken out of the sprint and left in none.
- There is no ranking by score, which orders the backlog. Turning the Backlog back on brings everything back.
- Through the API, `"unfinished": "backlog"` on completing a sprint still works and leaves the items in no sprint.

#### Retrospectives of a sprint

A retro can be of one sprint, and a sprint can have several retros. Picking a sprint links the retro to the sprint's
project, so **everyone with access to the project can then see the retro**. The sprint's name and link are only shown
to those with access to the project: joining a retro gives no access to it.

- When creating a retro, the sprint picker lists the sprints of the projects you can change. It starts with the sprint
  of the page you are on, or else the team's sprint that was just completed or is about to end. Clear it to leave the
  retro without a sprint.
- The sprint page lists its retros under **Retrospectives**, with **Start retro** and **Link existing retro**. Linking
  offers the retros you facilitate that have no sprint.
- Completing a sprint offers to start its retro.
- A facilitator who can change the project can set, change or clear the sprint with **Edit Retro**, and **Start next
  retro** suggests the sprint that follows.

Deleting the sprint, or removing the retro from the project, clears the sprint and keeps the retro. The sprint is not
shown while Sprints or Retrospectives is turned off for the project.

#### Sprint Capacity

A sprint's page has a **Capacity** section for planning how much its team can take on. Everyone who can open the
project sees it. Members set their own capacity and project admins anyone's; viewers can't change it. A completed
sprint's capacity is fixed.

- The people listed are the project's own members and the members of its team or participating teams. Viewers are not.
- For each person, they enter the **points** and **hours** they have when fully available, their **days
  off** in the sprint (half days count) and their **allocation %**, how much of their time goes to this project.
  Points and hours are optional and can be used together or alone. Someone with nothing entered gives no capacity.
- What a person gives is their points or hours, times their allocation, times their [focus
  factor](#availability-time-off-and-holidays), times the share of the sprint's working days they are in. Working days
  are the Monday to Friday days from the sprint's start to its end date. A person's working days, time off and the
  holidays that apply take days from what they are in, and the days off entered for the sprint come on top. Without
  dates, days off, time off and holidays are not taken from capacity.
- Each person's row shows the points and hours **planned** for them: the work assigned to them in the sprint, shared
  equally when several people are assigned, leaving out archived and dropped items. A person is marked **over
  capacity** when that is more than they can give, in points or in hours, or when work is planned for someone who has
  no capacity set. A unit is only compared where capacity was entered in it. The sprint lists who is over, and the
  holidays that fall in it.
- The summary adds up the team's capacity and shows the points planned in the sprint against it, warning when it's
  over. It also shows the average points finished by the project's latest completed sprints (up to 10), as a guide to
  what the team has managed. Work items have no hours estimate, so hours are shown as capacity only.
- **Ceremonies.** When the project has scheduled [ceremonies](#ceremonies), the section always shows a line such as
  "ceremonies take about 6h per person this sprint": the mean over the people listed of the time of the ceremonies each
  attends on the sprint's working days, leaving out days a ceremony is called off, paused ceremonies and weekends. Each
  person's own hours are in `ceremonyHours` of the capacity API.
  By default that time is only shown. A project admin can turn on **Take ceremony time from sprint capacity** in the
  project settings, under **Ceremonies** on the **Time** tab, to take it from what each person gives: their hours are cut by the ceremony
  hours over the hours they work on the project (their available days, times 8 hours, times their allocation), and their
  points by the same share. It uses the scheduled time, never the time logged, and the forecast is not changed by it,
  as that only looks at finished work.

#### Availability, time off and holidays

A team's **Availability** page says when its people work and when they are away, so sprint capacity can be planned for
who is actually there. It is a subscribed feature for changing things; the team can always read what was set.

- **Working days and focus factor.** Each person sets the weekdays they work, Monday to Friday by default, and their
  **focus %**, the share of their working time that goes to planned work rather than meetings and interruptions. Both
  are the person's own and apply to every team and project they are in. Members change their own, team admins
  anyone's in the team.
- **Time off** is a first and last day, a single day when no last day is given. Only dates are kept, never a reason, and
  every member of the team can see them. A person's time off is changed only by that person and the admins of the team
  (or its department or organization). Past time off isn't listed but still counts for sprints in the past.
- **Holidays** are days off for everyone, with a name and a date. Team admins set a team's, department admins a
  department's and organization admins an organization's, from the team's **Availability** page, the department's
  **Holidays** link and the organization's **Holidays** page. A team lists the holidays set for it and those it
  inherits from its department and organization, and removes only its own.
- **How they reduce capacity.** For each sprint with dates, a person's available days are the sprint's days that fall on
  one of their working days, aren't a holiday that applies to the sprint, and aren't in their time off. A sprint of a
  team uses the holidays of that team, its department and organization. A sprint of the whole project uses those of the
  teams the project belongs to or is shared with, and of the department or organization that owns it. Their capacity
  is what they entered, times their allocation, times their focus %, times their available days over the sprint's
  Monday to Friday days. Someone who works fewer days gives less, and working weekends adds nothing beyond what they
  entered.
- The [workload view](#workload-across-projects) takes the same availability into account in the capacity of its
  sprints.
- Through the API, `GET /api/teams/{teamId}/availability`, `PUT /api/teams/{teamId}/users/{userId}/availability`,
  `GET /api/teams/{teamId}/time-off`, `POST /api/teams/{teamId}/users/{userId}/time-off` and
  `DELETE /api/teams/{teamId}/time-off/{timeOffId}` work with people, and `/holidays` of a team, of
  `/api/organizations/{orgId}/departments/{departmentId}` and of `/api/organizations/{orgId}` with holidays. The team
  endpoints are also served under its organization and department paths.

### Cycles

Teams that work in cycles, as Shape Up teams do, can turn on **Run sprints as cycles**, under **Sprints** in the
**Features** of the project's **Settings**. Sprints can't be turned off while it is on. It needs Sprints, is off unless a project admin turns it on or the project starts as Shape Up, and is free. A
new project can also turn it on in the feature list of the create form.

- The project's pages say "cycle" wherever they would say "sprint", including filters, the board, reports and
  notifications. The [API](#api-access), webhooks, the query language, export columns, addresses and pages that cover
  several projects keep "sprint".
- A new cycle is suggested to be 6 weeks, or the **Cycle length** set in the project's settings, from 1 to 26 weeks.
  It takes the place of the sprint length.
- Completing a cycle starts with **Drop them as** chosen for the unfinished work. The other choices are still there.
- Turning Cycles off brings back the sprint wording and defaults. Nothing else changes.
- Project templates keep whether Cycles is on and the cycle length.

### Cooldown

Shape Up leaves a cooldown after each cycle. Turn on **Cooldown** under **Features** in the project's **Settings**, or
in the feature list of the create form. It needs Sprints and works with or without Cycles, is off unless chosen, as
the Shape Up pattern does, and is free.

- A cooldown is the gap after a sprint, worked out from its end date. It has no dates of its own.
- Work can be picked up in it: drag items into **Cooldown after** the sprint on the Backlog page (or the Sprints or
  Cycles page), or choose it in an item's sprint field, the new item form, **Edit selected** or the filters. A sprint
  needs an end date to have one, and nothing can be added once it is over. Pitches are only bet into sprints.
- An item is in a sprint or a cooldown, never both, so cooldown work counts in none of the sprint's progress, points,
  velocity, burndown or capacity. The sprint's page lists it separately, with how much is done.
- While its cooldown is running, the board can show it. Completing the sprint leaves cooldown work where it is. Once
  the cooldown is over, what isn't finished shows on the backlog again, and still records the cooldown it was in.
- The query language has `cooldown`, such as `cooldown = activeCooldown()`. The API takes `cooldownSprintId` on a work
  item, on bulk edit, on `PUT /api/projects/{projectId}/item-sprint` and as a filter on
  `GET /api/projects/{projectId}/items`.
- It lasts 2 weeks, or the **Cooldown length** set in the project's settings, from 1 to 26 weeks.
- The sprint's page shows its cooldown, and the timeline draws one after each sprint that has an end date.
- Starting a sprint with no dates suggests the day after the cooldown of the team's last started sprint. Creating one
  suggests the day after the cooldown of the team's last sprint by end date, planned ones included. Both count from the
  date the sprint was planned to end rather than when it was completed. You can pick any other date.
- Turning Cooldown off hides it and keeps what was in it. Deleting a sprint takes the items out of its cooldown.
  Project templates keep whether it is on and its length.

### Pitches

Shape Up shapes work into pitches before committing to it. Turn on **Pitches and betting** under **Features** in the
project's **Settings**, or in the feature list of the create form. It needs Sprints and works with or without Cycles, is
off unless chosen, as the Shape Up pattern does, and is free.

- A **Pitch** is a work item type at the epic level. Its scopes are items under it, and their tasks sub-tasks. Epics
  don't change.
- A pitch has a **Problem** (its description), a **Solution**, **Rabbit holes**, **No-gos** and an **Appetite** of a
  small or big batch. The texts take images and mentions, are searched, kept in history, and go with exports, clones and
  moves.
- Any project member can shape a pitch and mark it ready, which needs a problem and an appetite. Clearing either returns
  it to shaping.
- A pitch in a sprint is **Bet**, and keeps its problem and appetite while it is there. One that is **Not bet** stays so
  until someone sends it back to shaping.
- A pitch that isn't bet, and everything under it, is left off the backlog and boards. Search and work item lists still
  find it.
- **Pitches** in the project's menu lists them by state.
- The **Betting table**, linked from the Pitches page, shows the ready pitches beside each team's running and next
  planned sprint, with its bets, how many are big and small batches, and its capacity. Nothing is limited.
- Any project member can bet a pitch into a sprint, withdraw it, or mark a ready one not bet. A pitch is bet by one team
  in one sprint, so work that needs two teams is two pitches.
- Betting moves the pitch and its unfinished scopes and tasks into the sprint, and withdrawing takes them out and returns
  the pitch to ready. Putting a pitch in a sprint any other way (its sprint field, a bulk edit, an import or the API)
  counts as a bet and does the same. A sprint can still hold other items, such as bugs.
- A pitch's page lists its **Scopes** and their tasks. Any project member can mark a scope **Nice to have**.
- A bet pitch shows the time left against its appetite: 6 weeks for a big batch and 2 for a small one, which project
  admins can change in **Settings**. It counts from when work under the pitch first moves to in progress, starts again
  with each new bet, and ends no later than the sprint. Before then it is not started. Running over only warns. Appetite
  has nothing to do with story points.
- Once every scope that isn't nice to have is done, the page offers to mark the pitch done.
- Completing a sprint treats each pitch that isn't done as an unfinished bet, set to **Drop** unless you choose
  **Extend**. A dropped bet returns to shaping and leaves the sprint, and its unfinished scopes and tasks are closed as
  not delivered; finished ones stay done. Work a workflow won't let close is reported. Extend moves the bet and its
  unfinished work into a planned sprint of the same team, and leaves the finished sprint's dates alone. Finishing a
  pitch drops any scopes it left unfinished, must-haves included. Reopening the sprint undoes all of this.
- The API takes the bets to extend as `extend` in the body of
  `POST /api/projects/{projectId}/sprints/{sprintId}/complete`.
- The API marks a scope with `PUT /api/projects/{projectId}/items/{itemId}/nice-to-have`, and sets the lengths with
  `PUT /api/projects/{projectId}/appetite-settings`.
- The API changes a pitch with `PUT /api/projects/{projectId}/items/{itemId}/pitch`.
- With the feature turned off, pitches are ordinary items: they show on the backlog and boards, no new ones can be made,
  and the text of a pitch can be read but not changed. Nothing is deleted.

### Hill charts

Project admins can turn on **Hill charts** in **Settings** under features. It needs sprints, works without pitches, is
off unless chosen, and is free.

- A sprint's page charts its standard items, such as stories and bugs. A bet pitch's page charts its scopes.
- Each dot starts at the foot of the hill. Any project member can drag it, or use the arrow keys, from **Figuring it
  out** over the top to **Getting it done**, and then **Move** it, with a note if they like. Every move is kept.
- Moving a dot never changes the item's status. A done item sits at the far end, and a reopened one goes back to where
  it last was.
- Turning the feature off only hides the charts; the positions and history are kept.
- The API moves a dot with `PUT /api/projects/{projectId}/items/{itemId}/hill-position`, and lists its moves at
  `GET /api/projects/{projectId}/items/{itemId}/hill-moves`. A script that sends
  `PUT /api/projects/{projectId}/features` a fixed list without `hillCharts` turns it on.

### Exporting Work Items

- On the **Work items** page, select items, choose **CSV**, **XML** or **JSON**, then **Export**. **Select all on this
  page** selects a page at a time, and the selection is kept across pages and filters. One export holds up to 500 items,
  so take a larger project in parts. Archived items can be exported; filter to them first.
- Each item has its key, type, title, description, status and status category, priority, story points, parent key,
  assignees, reporter, labels, release, sprint, dates, external reference and link, and when it was created, updated and
  archived. People are named, without email addresses.
- The acceptance criteria are listed, each with its Given, When and Then and whether it is met and by whom. In CSV they share
  a cell, a line for each, starting `[x]` or `[ ]`.
- Descriptions are HTML. **Images are left out**, as are comments, links between items and history. To take those too, [export the whole project](#export-a-project).
- In CSV, assignees and labels share a cell, separated by `; `. A value starting with `=`, `+`, `-` or `@` gets a `'`
  in front, so that a spreadsheet doesn't run it as a formula.
- To make a PDF of one item, open it, choose **Export PDF** (the printer) and pick **Save as PDF** in the print dialog.
  It has the item's fields, description with images, and child items.

### Export a Project

So that nothing is locked in, admins of a project, and of the team, department or organization that owns it, can download
everything it holds in one file. Open **Settings** and choose **Export everything**. It is free, and an archived project
can be exported.

The file is a ZIP of open formats:

```text
README.md          what the files are
manifest.json      the format and its version, the project, how many records each file has, and any file whose bytes were missing
data/*.jsonl       one JSON object per line, one file for each kind of record
attachments/<attachment id>/<file name>
images/<image id>.<extension>
wiki/files/<file id>.<extension>
wiki/attachments/<file id>/<file name>
test-attachments/<attachment id>/<file name>
```

- **What is in it.** The work items, archived ones too, with their comments and reactions, links to other items, web links, commits and
  pull requests, history, worklogs and attachments. The pictures in descriptions and comments. Sprints and their
  capacity, releases, labels, the board and backlog settings, item types, statuses and priorities, workflow rules, custom
  fields, templates and intake forms, webhooks, status updates, members, and the sessions linked to the project.
- **Project time.** Time categories and the time logged against them, scheduled ceremonies with their attendees,
  called-off days, answers and capacity setting, and which suggested time was confirmed or dismissed.
- **Tests.** Test folders, cases and the work items they check, plans, runs, results with the bugs linked to them, and
  the files of cases and results under `test-attachments/`.
- **The wiki.** The pages of the project's wiki, those in the trash too, with every saved version of each, and their
  pictures and files under `wiki/`. Wikis of its team, department or organization are not part of it.
- **Rows keep the database's columns** and refer to each other by id, so a work item's comments are the rows of
  `comments.jsonl` with its `item_id`. Descriptions and comments are HTML, and the images in them point at
  `/api/projects/<project id>/images/<image id>`, which is the file in `images/`. A deleted comment keeps its place
  in the thread without its words.
- **What is left out.** Secrets and API keys, such as the secret of a webhook or of the code integration, email
  addresses (`people.jsonl` has the names of those who took part), invitations, form submissions and Jira import
  records.
- The records are read as they were at one moment, so they agree with each other, and the files are read after. A file
  whose bytes can't be found, which happens when a storage place has lost it, is named in `manifest.json` under
  `missing` and doesn't stop the export.
- One export of a project runs at a time; asking for another meanwhile is told to wait (429). A download that fails
  halfway ends with an error rather than a file that looks whole.
- Through the [API](#api-access), `GET /api/projects/{projectId}/export` sends the file.

Importing an export back into Thunderdome is not available yet. The `version` in the manifest changes when a file
changes in a way a reader would need to know about.

### Planning Poker from Work Items

Work items can be estimated in a game without retyping them.

- Select items on the **Work items** page and choose **Create Planning Poker game**, or use the same button on a sprint
  or the backlog on the **Backlog** page, where items without story points start selected. The game belongs to the
  project.
- Facilitators can also add work items to a game that already exists, with **Import Stories**.
- Each story takes the item's title, key, type, priority and description, images included, and links back to the item.
  **Everyone who joins the game can read this**, whether or not they can open the project.
- Images show only to people who can open the project. Others see a placeholder saying they don't have access, in
  their browser's language. An image a story shows is kept, and counts toward the project's image storage, until the
  story or game is deleted.
- Stories are copies: later changes to the item don't change the story.
- When a story's final points are saved they become the item's story points, and its history records who saved them.
  This happens only when that facilitator can open the item's project and the item isn't archived. `?` and the coffee
  cup aren't saved.
- A game takes up to 100 items at a time and skips ones it already has.

### Import a Jira project into a Project

Copy the issues of a Jira Cloud or Jira Data Center project into a project as work items. It is a one time copy, not a
sync: later changes in Jira don't reach the items, and changes to the items don't reach Jira. Anyone who
administers the project can do it, with their own [connection](#connections-premium-only), and the team or organization
that owns the project needs a subscription. Open **Settings** in the project's sidebar and choose **Import issues**.
Without one, the settings page and the import page say so, and offer to subscribe, instead of the import. An
import already under way can still be looked at and cancelled, but a new one can't be started or run.

**From GitHub.** Choose **GitHub connection** as the source, and a repository in place of the Jira project. The steps
below are the same, with these differences:

- A repository's issues are read, oldest first. Pull requests aren't imported. The key is `owner/name#12`.
- The type is the issue's GitHub type, or Bug or Feature from a `bug`, `enhancement` or `feature` label, otherwise
  Issue. The status is Open, Closed, Closed (not planned) or Closed (duplicate), and closed ones are done. The priority
  is read from a label such as `priority: high` or `P1`, and the labels themselves are kept as labels.
- **Milestones** become releases, closed ones as released, with their due dates. A sub-issue becomes a child of its
  parent. GitHub has no sprints, and files attached to issues are not imported, only the pictures in their text, which
  can be copied as from Jira. Issues are not linked to each other.
- **People** are known by their GitHub login, as GitHub doesn't give an email, so they are matched to members in step 3
  by hand, and stay as the login written on the issue unless you do. Comments are imported with their authors' logins.
- Reading a page of issues takes a request for each issue that has comments. When GitHub's rate limit is reached, the
  import waits and carries on.
- Only an existing project can be filled from GitHub. The option on creating a project is for Jira, as it takes the
  project's key from Jira's.

**From GitLab.** Choose **GitLab connection** as the source, and a project in place of the Jira project. The steps below
are the same, with these differences:

- A project's issues are read, oldest first, and the key is `group/subgroup/project#12`. Epics and merge requests aren't
  imported, and incidents and tasks come in as issues of that type.
- The status is Open or Closed, and closed ones are done. The priority is read from a scoped label such as
  `priority::high`, and the labels themselves are kept as labels. An issue's weight, where your GitLab has one, becomes
  its story points.
- **Milestones** become releases, closed ones as released, with their dates. GitLab's iterations, parent and linked
  issues are not imported.
- **People** are known by their GitLab account, as GitLab doesn't give an email, so they are matched to members in step 3
  by hand. Comments are imported with their authors. What GitLab writes about the issue's own changes isn't a comment,
  and internal notes are left out, as everyone here could read them.
- Reading a page of issues takes a request for each issue and for each comment, to have GitLab render its markdown.
  When GitLab's rate limit is reached, the import waits and carries on.
- Only an existing project can be filled from GitLab.

**From Linear.** Choose **Linear connection** as the source, and a team in place of the Jira project. The steps below
are the same, with these differences:

- A team's issues are read oldest first, archived ones too. The key is `ENG-123`.
- The type is as for [stories](#import-stories-from-linear): Bug, Feature, Sub-issue or Issue. Sub-issues become children
  of their parent issue. The status is the name of the issue's state, and its kind (backlog and unstarted, started,
  completed and canceled) decides whether it is to do, in progress or done. The priority is Urgent, High, Medium or Low,
  and the labels are kept as labels.
- The **estimate** becomes the story points. A **cycle** becomes a sprint, and a **project milestone**, or else the
  project, becomes a release. Blocking, duplicate and related issues are linked.
- **People** are matched by the email Linear gives for the members of your workspace. Comments are imported with their
  authors. Linear doesn't count comments, so a limit on the number read is shown as at least one comment left out.
- Reading a page of issues takes a request for each issue with more comments than fit in the first, and Linear limits how
  much can be asked in a minute. When the limit is reached, the import waits and carries on.
- Only an existing project can be filled from Linear.

**From Forgejo / Gitea.** Choose **Forgejo / Gitea connection** as the source, and a repository in place of the Jira
project. The steps below are the same, with these differences:

- A repository's issues are read in the order the instance gives them, which is the newest first. Pull requests aren't
  imported. The key is `owner/name#12`.
- The type is Bug or Feature from a label, otherwise Issue. The status is Open or Closed, and closed ones are done. The
  priority is read from a label such as `priority/high` or `P1`, and the labels themselves are kept as labels.
- **Milestones** become releases, closed ones as released, with their due dates. Parent issues, dependencies and
  sprints are not imported, and files attached to issues are not imported, only the pictures in their text, which can be
  copied as from Jira.
- **People** are known by their login, as the instance doesn't give an email, so they are matched to members in step 3 by
  hand. Comments are imported with their authors.
- Reading a page of issues takes a request for each issue and for each comment, to have the instance render its
  markdown.
- Only an existing project can be filled from Forgejo / Gitea.

**Into a new project.** When creating a project, tick **Import the issues of a Jira project
into it**, choose the connection and the Jira project, and the project's key and name are filled in from it where
they fit, so that `ABC-12` stays `ABC-12`. A key is 2 to 10 letters or numbers and can't be changed afterwards, so
one Jira has that doesn't fit, such as one with an underscore, is left for you to choose. **Create and read the
issues** makes the project and takes you to the import, which carries on from step 2 below, as the issues are already being read. If the import can't be
started, the empty project is removed again. Those who administer the team, department or organization can do
this from its **Projects** page, once it is subscribed.

For an existing project:

1. **Choose** a connection and the Jira project, then **Read the issues**. They are read in the background, so you can
   leave and come back. One import reads up to 10,000 issues, and a project has one import at a time. A connection
   that needs its token replaced can't be used.
2. **Match** what Jira calls things to the project's own types, statuses and priorities. Each has a suggestion, by
   name where one matches, otherwise by what it stands for: a sub-task type for Jira's sub-tasks, a status of the same
   category (to do, in progress or done). Every type and status needs a match. An issue with no priority match has
   none.
   Where one is missing, each choice offers **Make "Name" a new type** (or status, or priority). Those are made in the
   team, department or organization that owns the project, when you import, and then belong to it like any custom
   entry, so its other projects offer them too. Only those who administer that owner can ask for them, and it needs
   a subscription, as [custom types, statuses and priorities](#item-types-statuses-and-priorities) always do. A type made
   is a standard one, so Jira's epics and sub-tasks are matched to the project's own. Statuses are put after those
   there are, to do before in progress before done. Priorities are put after the lowest, in the order your Jira
   site ranks them, highest first, which the match also lists them in. A priority the site doesn't list, or a site that
   won't say, has them after those, alphabetically. You may want to reorder them in the settings.
   A name the owner already has, hidden or not, can't be made again.
3. **People** are matched to the project's members by their **verified email**, which Jira Cloud only shows for people
   who allow it. Anyone not matched stays as the name written on the issue, shown under **Reporter** and
   **Assignees**. They can't be notified or filtered by.
4. **Save and preview** shows how many work items will be made, and what changes to fit: titles over 255 characters are
   cut, story points over 8 characters and labels past the first 10 are left out, labels over 50 characters are cut, and
   issue links of kinds other than blocks, duplicates and relates become related links. Nothing is left out without
   being listed. Then **Import**.

What the import makes:

- Work items keep their **original created and updated times**, and the Jira number where the project hasn't issued
  it yet, so `ABC-12` becomes `KEY-12`. Other issues take the next free number, and numbers are never reused.
- Each item has the Jira key and link as its **external reference**, and its history starts with **Imported from**
  the key. Descriptions are cleaned like any description. Pictures in them stay links to Jira unless they are copied, see below.
- A parent stays where the types allow it: an epic holds items and an item holds sub-tasks. Where they don't, the item
  is linked to its parent as **related** instead.
- **Nobody is notified**, and nobody starts watching.
- Epic links of Jira Data Center and parents of Jira Cloud both become parents.
- **Comments** come with each issue, as they were written: when, and by whom. An author with a verified email that
  matches a member of the project is that member, and any other keeps the name written on the comment. People who
  commented are listed to match like those who are assigned. They are plain comments in the order they were written. A
  reply in Jira comes across as a comment of its own, as Jira's API doesn't say which comment it answers. Nobody is
  notified or mentioned, and pictures in them stay links to Jira unless copied, see below. An issue's first 500 comments are imported, and one
  over 200,000 characters is left out.
- Comments that only some people could see in Jira, those limited to a group or role and the internal notes of a
  service project, **are left out**, as everyone who can open the project would see them here. The preview says how many.
- **Sprints** and **releases** (Jira's fix versions) are made in the project. One with a name the project already has is
  joined instead of made again. A work item is in one sprint and one release:
  - Its sprint is the one running, otherwise one planned, otherwise the last completed one when the item was
    finished. An item that wasn't finished in a completed sprint goes back to the backlog, as completing a sprint here
    does. Its release is the latest of its fix versions, and one with no date counts as later than those with. The
    preview says how many issues have more than one.
  - A completed sprint is made completed, with the dates Jira has, and **what it showed is recorded**, so that its
    figures and its report work like those of a sprint completed here: who was in it when it started, and who when it
    was completed and whether they were done. Jira doesn't say who was added after a sprint began, so those created
    before it started count as in it at the start. An issue is done in a sprint when it was resolved by the time the
    sprint was completed. Points are counted as they are for any sprint, once for each piece of work.
  - A project runs one sprint at a time. When Jira has several running, the one that began last stays running and the
    others are made planned, and so is a running sprint when the project already has one.
  - A sprint only shows through the issues that are in it, so one with none isn't made.
- **Pictures** that Jira shows in descriptions and comments, from its own site, can be copied the same way, with the
  files below. They are kept as the pictures of any description are, and the text shows the copy. A picture that can't
  be copied stays a link to Jira, and so does one in a description or comment that was changed here meanwhile.
- **Attachments** can be copied too, where the server keeps files in a directory or a bucket (see [Attachments](#attachments)),
  and only when the issues have some. **Copy the files attached to the issues** is ticked then, and the preview says how
  many will be copied and how large they are. They are fetched with your Jira connection after the work items are made,
  so the import shows **Copying files** for a while, and **everyone who can open the project can then download them**,
  including people who can't open the issue in Jira. Each keeps the day it was attached and who attached it, matched to a
  member of the project like comment authors, otherwise by name. Files are left out and counted when they are of a type
  that attachments don't accept, larger than the server allows, or would fill the project, when an issue has more than
  50, or when what arrived isn't what its name says. A file Jira won't give is counted as failed. If your connection stops
  working meanwhile, the work items stay and the rest of the files are counted as failed. Files that were copied are
  not copied again when the project is imported again.
- **Custom fields**: the other fields of Jira's issues, the custom fields of Trello cards, Asana tasks and Azure DevOps work items, and any column of a CSV file
  that isn't one of an issue's own, are listed in the match step. Each can go to a custom field of the project, or be
  left out. Those who can make entries can choose **Make a text field named ...**, which makes a field of the project.
  Values are read as the field holds them: numbers may have thousands commas, dates are taken from the day, a choice is
  matched ignoring case, several choices are separated by commas or semicolons and a checkbox is on for yes or true. A
  value that doesn't suit its field is left out, and the preview counts them. A person field can't be imported into,
  and Jira's own boards' fields, rich text fields and those beyond the first 40 are not read.

An issue that fails is skipped and counted in the report, and the rest go on. **Cancel import** stops it at any point
and keeps the items already made. Importing the same Jira project again adds only issues that are new: those imported
before are left alone, whatever was done to them since, and new sub-tasks go under their parents.

#### Import from a CSV file

No connection or account is needed. On the import page choose **CSV file** (when the instance allows it, see
`config.allow_csv_import`), pick a file of up to 10 MB and 10,000 issues, and **Read the issues**. The import then goes on
from step 2 above: you match the file's types, statuses, priorities and people to the project's, look at the preview,
and import. Importing from a file needs the project's owner to be subscribed, like importing from Jira.

The first row is a header, and columns are matched by their name, ignoring case, spaces and punctuation. **Title** (or
**Summary**) is needed, and the others are used when they are there. Comma, semicolon and tab separated files are read.

| Column                                         | Becomes                                                                          |
| ---------------------------------------------- | -------------------------------------------------------------------------------- |
| Key, Issue key, ReferenceId                    | the work item's external reference. Without one it is `row_` and the line it is on.        |
| Title, Summary                                 | the title                                                                        |
| Description                                    | the description, as plain text                                                   |
| Acceptance Criteria                            | acceptance criteria, one for each line. A line starting `[x]` is met, others aren't. Lines past 50 are left out. |
| Type, Issue Type, Status, Priority             | what you match in step 2. Status names such as Done or In Progress are matched by category. |
| Labels                                         | labels, separated by commas or semicolons, or one column each                    |
| Story Points, Story point estimate, Points     | story points                                                                     |
| Parent, Parent key                             | the parent, by the parent's key, when it is in the file                          |
| Assignee, Reporter                             | matched to a member by **verified email** where it is one, otherwise kept as the name |
| Link, URL                                      | the external link                                                                |
| Created, Updated, Resolved                     | dates, as `2024-01-31`, `2024-01-31 15:04:05`, RFC 3339, or as Jira writes them  |
| Sprint, Fix versions                           | sprints and releases by name. A column may be repeated.                          |
| Tech Debt, Debt Impact, Debt Effort            | the [tech debt](#tech-debt) flag (`yes`, `true` or `1`) and its `low`, `medium` or `high` ratings. Ratings of a row that isn't debt are left out. |

A file can be Thunderdome's own template (`Type,Title,ReferenceId,Link,Description,AcceptanceCriteria`) or a CSV export
from Jira. A Jira export's comments and attachments aren't imported. Keys must be unique in a file. An issue with no key
is always added, while one with a key that was imported before into the project is left alone, as with Jira. A file
tells nothing of how far a sprint got, so an issue's earlier sprints are made as completed and its last as planned.

#### Import from a Jira XML file

For a Jira site you have no connection to, or no access to the API of. In Jira's issue navigator choose **Export**, then
**XML**, and save the file (Jira Cloud has dropped this export, Jira Data Center and Server have it). On the import page
choose **Jira XML file** (when the instance allows it, see `config.allow_jira_import`), pick the file, up to 10 MB and
10,000 issues, and **Read the issues**. It goes on from step 2 above like an import from a connection, and needs the
project's owner to be subscribed.

It makes what Jira shows of each issue: key and link, title, description, type, status and its category, priority,
labels, story points, assignee and reporter, parent or epic, issue links, comments, sprints, fix versions, dates and an
**Acceptance Criteria** field. Differences from importing through a connection:

- Files attached to the issues are only named in the export, and pictures in descriptions and comments are links to
  Jira, so neither is imported. The pictures are dropped from the text.
- Comments and people are known by the username Jira exports, not the name or email, so people are not matched to
  members automatically, and stay as the name written on the issue unless you match them yourself in step 3. Comments only some can see in Jira are left out and counted.
- Sprints are only named, so an issue's earlier sprints are made as completed and its last as planned.
- Importing the file again adds only the issues that are new.

#### Import a Trello board

Copy a Trello board with a [connection](#connections-premium-only), or from its JSON export. Either goes on from step 2
above, needs the project's owner to be subscribed, and notifies nobody.

- **With a connection:** choose **Trello connection** as the source, then the connection and an open board. Files
  uploaded to cards can be copied, and all comments are read.
- **From a file:** every Trello plan can download it, and it needs no connection. In the board's menu choose **Print,
  export, and share**, then **Export as JSON**. On the import page choose **Trello board file**, pick the file, up to
  10 MB, and **Read the issues**.

Up to 10,000 cards are imported.

| Trello                  | Becomes                                                                                         |
| ----------------------- | ----------------------------------------------------------------------------------------------- |
| List                    | a status, which you match in step 2. Names such as Done or Doing are suggested by category.     |
| Card                    | a work item. Trello has no types, so you choose one for all the cards.                          |
| Card number and address | the external reference and link. The number is kept as the work item's where it can be.         |
| Description, comments   | the description and comments, from Markdown. Pictures become links.                             |
| Labels                  | labels, by name, or by color where a label has no name                                          |
| Members                 | assignees, for those you match. The others are kept as names.                                   |
| Start date, due date    | start and end date                                                                              |
| Checklists              | the checklist. Where a card has several, each entry starts with its checklist's name.           |
| Attachments             | links become web links. See below for uploaded files.                                           |
| Archived cards          | archived work items, or left out, as you choose. The cards of an archived list are archived too. |

Files uploaded to cards are copied only with a connection, where the server keeps files, with the same limits as from
Jira, and so are the pictures uploaded to Trello that descriptions and comments show. From a file they stay in Trello as
web links, and opening one needs access to the board.

Custom fields are matched by name in step 2 to the project's [custom fields](#custom-fields), or become new text fields,
and those left unmatched aren't imported. A card's place in its list gives its rank. Trello's export holds only the latest
activity of a board, so older comments of a busy board may be missing from a file. The preview step says how many cards this and
the limits of work items affect. Importing the same board again, either way, adds only the cards that are new.


#### Import an Asana project

Copy an Asana project with an [Asana connection](#connections-premium-only). It goes on from step 2 above, needs the
project's owner to be subscribed, and notifies nobody. Choose **Asana connection** as the source, then the connection
and a project. Up to 10,000 tasks, with their subtasks, are imported.

| Asana                       | Becomes                                                                                              |
| --------------------------- | ---------------------------------------------------------------------------------------------------- |
| Task                        | a work item, of the type you choose for **Task**, **Milestone** or **Approval**                       |
| Subtask                     | a child work item where the types allow it, otherwise a related link, as from Jira                    |
| Section                     | a status, which you match in step 2                                                                  |
| Completed                   | the status **Completed**, whatever the section was, so one done status is chosen for them all        |
| Task ID and link            | the external reference and link. A task's ID is its key.                                              |
| Notes                       | the description, sanitized. Pictures and mentions in it are left out.                                  |
| Comments                    | comments with their authors and times. What Asana says happened, such as a task being assigned, isn't one. |
| Assignee                    | the assignee, matched by email in step 3. The task's creator is its reporter.                          |
| Start date, due date        | start and end date                                                                                   |
| Tags                        | labels                                                                                               |
| Dependencies                | blocks and blocked by links                                                                           |
| Attachments                 | files Asana holds are copied where the server keeps files, with the same limits as from Jira. Links to files elsewhere become web links. |
| Custom fields               | matched by name in step 2 to the project's [custom fields](#custom-fields), as for Trello. A **Priority** choice field is the priority, and a number field named Story points, Points or Estimate is the story points. |

A task is imported into the project chosen, and its other Asana projects aren't followed. Asana has no sprints, and
followers aren't imported. Milestones are work items, not releases. Asana limits how many requests are made in a minute,
so a large project is read slowly, waiting and carrying on when Asana asks for it. Asana's pictures stop working after a
while, so they aren't copied. Importing the same project again adds only the tasks that are new.

#### Import an Azure DevOps project

Copy the work items of an Azure DevOps Boards project with an [Azure DevOps connection](#connections-premium-only). It
goes on from step 2 above, needs the project's owner to be subscribed, and notifies nobody. Choose **Azure DevOps
connection** as the source, then the connection and a project, or one area of a project, such as a team's. Up to 10,000
work items are imported.

| Azure DevOps                                               | Becomes                                                                                                                         |
| ---------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| Work item                                                  | a work item, with its ID as its key and its link as the external reference                                                      |
| Work item type                                             | a type, which you match in step 2. **Task** is taken for the lowest level, and **Epic** for the highest.                         |
| State                                                      | a status, which you match in step 2. The state's category, and not its name, says if it is to do, in progress or done.           |
| Removed state                                              | a done status, which isn't counted as delivered                                                                                 |
| Priority (1 to 4)                                          | a priority named **Priority 1** to **Priority 4**, which you match in step 2                                                      |
| Story Points, Effort or Size                               | story points                                                                                                                    |
| Description, Acceptance Criteria, Repro Steps              | the description, sanitized, each under a heading when there is more than one                                                     |
| Assigned To, Created By                                    | the assignee and reporter, matched by email in step 3                                                                            |
| Tags                                                       | labels                                                                                                                          |
| Area path                                                  | a label of the path under the project, as there are no components                                                                |
| Iteration path                                             | a sprint, with the iteration's dates. Iterations that have ended are completed.                                                  |
| Parent                                                     | the parent, where the levels of the types allow it, otherwise a related link                                                      |
| Related, predecessor and successor, duplicate links        | relates to, blocks and duplicates links                                                                                          |
| Hyperlinks                                                 | web links                                                                                                                       |
| Comments                                                   | comments with their authors and times                                                                                           |
| Attachments, and pictures in descriptions and comments     | copied where the server keeps files, with the same limits as from Jira. Pictures held elsewhere become links.                    |
| Custom fields, severity, risk, business value, Original Estimate, Completed Work and Remaining Work | matched by name in step 2 to the project's [custom fields](#custom-fields), as for Trello |

Azure DevOps commonly has four levels (Epic, Feature, User Story or Product Backlog Item, Task) and a project has three
(epic, item, sub-item). Match the types to the levels you want. A work item whose parent is not one level above it keeps
the parent as a related link, and the preview says how many. Work items are only
linked to a parent that is in the import.

Teams have their own iterations in Azure DevOps, but iterations are read from the project, whichever team uses them. Where
iterations that are running overlap, the one that started last stays running. A release field such as Target Version isn't
imported as a release. Test cases, test plans, pull requests, builds and commits aren't imported.

The address of a connection is the one of your organization, such as `https://dev.azure.com/yourorganization`, or of the
collection of an Azure DevOps Server, such as `https://tfs.example.com/tfs/DefaultCollection`, which needs version 2022
or later. The personal access token only needs **Work Items (Read)**. The original estimate and completed work are given
as values for custom fields, as work items don't track time yet. Azure DevOps limits how many requests a person makes, so a
large project is read slowly, waiting and carrying on when it asks for it. If Azure DevOps refuses to list a very large project, it can be
imported one area at a time. Importing the same project again adds only the work items that are new.

### My Work and Search

Both look across every project you can open, and are for registered users.

- **My work** holds everything waiting on you. Open it with **View all** in the dashboard's **My work** section, or
  with `g` then `m`. It holds: onboarding checklists, reviews, review
  results waiting for you to share, open retro action items and your work items. Retro action items need
  Retrospectives, and work items need Projects. The dashboard shows a few of your open action items and assigned
  items.
- The work items on **My work** open on the items **Assigned to me**, with **Reported by me** and **Watching**
  beside them in the view picker. They are views like any other (see the **My work** entry under Query), so done items
  are left out by their query and archived items always are.
  `GET /api/users/{userId}/work-items`, which listed them before My work held views, is deprecated but still works; use
  `item-query` instead.
- Search with the magnifying glass in the top bar, or **Ctrl+K** (**⌘K** on a Mac). It looks through keys, titles,
  external references, descriptions and comments for items holding all your words, matching parts of words and ignoring
  case. Matches of the key, a whole external reference and the title come first, and a snippet shows where else a match
  was found. External links aren't searched. Archived items are included and marked.
- The search box on a project's **Work items** page matches the same text, within that project.
- **Ctrl+K** also opens a command palette: the same box lists commands beside the matching items. Type to narrow them,
  and use the arrow keys and **Enter**. Commands go to **My work**, **Projects**, any project by its name or a page of
  the open project, show the shortcuts, create a work item on a project's pages, and, with an item open, do what its
  keys below do, copy its link or key, or clone it. Before you type, it also lists the items you opened last in this
  browser.
- Tick **Create another** in the create form to keep it open, with the type, status and parent kept, for the next item.

#### Keyboard shortcuts for Projects

Single keys work when you aren't typing in a field and no dialog is open. An item open in a dialog takes its own keys.
**?** lists what the page you are on offers, and viewers aren't offered what they can't do.

| Where | Keys | What they do |
|---|---|---|
| Anywhere | **/**, **?** | Search, list the shortcuts |
| Anywhere | **G** then **M** or **P** | Go to My work (with or without Projects) or Projects |
| In a project | **G** then **I**, **B**, **L**, **R**, **T** or **S** | Go to work items, board, backlog, releases, timeline or settings |
| Work items and board | **C** | Create a work item |
| Work items, board and backlog | **J**, **K**, **↓**, **↑** | Next and previous item. The arrows work once an item has the focus |
| Board | **←**, **→** | Move between columns |
| Work items, board and backlog | **Enter**, **X**, **Esc** | Open the item, tick its box, clear the selection |
| Open item | **E**, **M** | Edit the title, start a comment |
| Open item | **A**, **I** | Change the assignees, assign it to yourself |
| Open item | **S**, **P**, **L** | Change the status or priority, edit the labels |
| Open item | **W**, **F**, **Q** | Watch or stop watching, flag, log work |
| Open item | **J**, **K** | Next and previous item of the list it was opened from |

To turn single keys off, for example when you use speech input, edit your profile and untick **Single key shortcuts**.
This applies to Retrospectives, Planning Poker games, Storyboards, Team Checkins, Team Health Checks and Roadmaps too. **Ctrl+K**, **Enter**, **Esc** and the arrows keep working.
On keyboard layouts that type another alphabet, such as Cyrillic or Persian, use the key in the place it has on a US
keyboard.

### Reports

A project's **Reports** page is open to everyone who can open the project. Show points or items with the switch at
the top. Each chart's figures are also listed under **Show figures**.

![The velocity report of a project](img/project-reports.png)

- **Burndown** follows an active or completed sprint day by day: the work remaining, the total in the sprint, so that
  added work shows, and an ideal line from the work at the start down to zero on the end date. The ideal line is flat
  over weekends. Days are your own local days. It also shows on the sprint's page. Work closed without being delivered
  leaves the total, so it doesn't count as burned down.
- **Velocity** compares committed and completed work over the last 10 completed sprints, with the average completed
  over the last 3. Work dropped from a sprint stays committed but isn't completed.
- **Throughput** shows how much was delivered each week over the last 30, 90 or 180 days, with the average a week.
  Its first and last weeks are usually only partly in the period. In points, an item's own are skipped when delivered
  work under it has some, so nothing counts twice. The period and type chosen apply to cycle and lead time too.
- A project that has never started a sprint shows no burndown or velocity, and counts items to begin
  with.
- **Cycle and lead time** cover the items that were delivered and finished in the last 30, 90 or 180 days. Cycle time
  runs from the first move into **In progress** to **Done**, lead time from creation. Items never in progress only
  have a lead time. An item reopened and finished again counts from its last finish. Times are in calendar days. The
  average, median and 85th percentile are shown.
- **Control chart** shows whether the process is stable: the cycle time of each item by when it finished, the average,
  and the limits a stable process stays within, which are 2.66 times the average change from one item to the next either
  side of the average. Items outside them are marked as outliers. The limits need at least 5 items.
- **Forecast** says when items will be done, or how many will be by a date, at 50, 70, 85 and 95% confidence. See
  [Forecasting](#forecasting).
- Below burndown and velocity, choose a period, a type and a label. They apply to every report after them except release
  burnup. **Export CSV** on cycle and lead time, the control chart and the forecast downloads their figures.
- **Cumulative flow** stacks how many items were to do, in progress and done at the end of each day of the last 30, 90
  or 180 days, from their history. A band that widens over time is work piling up in that status. Archived work and
  work closed without being delivered is not counted. It counts items, whatever the switch says.
- **Created vs. resolved** compares the items created with those moved into a done status that delivers the work, as
  running totals over the same period, with the net change. An item reopened and finished again counts again. It
  counts items too. The period and type chosen apply to it and to cumulative flow.
- **Release burnup** follows one release chosen from the list, from its start date, or creation, until it was released
  or is due, up to 366 days: the work in the release, so that added work shows, and how much of it is done, with the
  target date marked. Work closed without being delivered leaves the scope. It follows the points or items switch.
- **Tech debt** shows how much of the work is debt. See [Tech debt](#tech-debt).
- Items deleted since drop out of the reports, and items finished before history was kept are left out.

#### Forecasting

A forecast plays out 10,000 possible futures. Each day ahead, starting tomorrow, is a past day drawn at random, with as
many items finished as were on that day, so quiet days and weekends are part of it. 85% confidence means that 85% of the
futures did as well or better.

- **When will it be done?** is for all open items, the open items of an upcoming release, or a number of items. A date
  more than 730 days ahead isn't given.
- **How many by a date?** is for a day up to 730 days ahead.
- It goes by the days of the period chosen before today, those since the project's first item, and needs at least 5
  items finished on them. The type and label chosen narrow both the items finished and the open ones.
- It counts items, not points, and expects the team to go on as it did. The same history gives the same forecast.

Through the API it is `GET /api/projects/{projectId}/forecast`, with `days`, `typeId` and `label`, and `date`, `items`
or `releaseId`; with none of those it is for all open items. `cycle-time`, `cumulative-flow` and `created-resolved` take
`label` too.

### Releases

A project's **Releases** page groups work items toward a version or date. Project admins create, edit, release, reopen
and delete releases. Everyone who can open the project can put items in upcoming releases and take them out.

- A release has a name, an optional description, and optional start and target dates. An upcoming release past its
  target date is marked **Overdue**.
- An item is in at most one release. Set it in the item form, or use **Add items** on the release's page. Filter the
  list or board by release, including **No release**.
- Changing the release of an item with sub-items offers to move them too. Any in a different release stay there.
- A new sub-item starts in its parent's release, if that is still upcoming.
- Progress counts the items by status. Where story points are numbers it adds them up, and says how many items have
  none. Archived items aren't counted, nor are items closed
  [without being delivered](#closed-without-being-delivered).
- **Skill gaps.** The page of an upcoming release lists the skills its unfinished items need that are thinly held,
  as a [sprint's page does](#sprints-and-the-backlog), counting every member of the organization who can be assigned.
  Through the API, use `GET /api/projects/{projectId}/releases/{releaseId}/skill-gaps`.
- **Release** marks it released. Choose whether unfinished items move to another upcoming release, leave it, or stay.
- A released release takes no new items until an admin chooses **Reopen**. Only project admins can take items out of it,
  including by moving them to another release.
- Deleting a release keeps its work items, which are then in no release. Its release notes are deleted with it.

#### Release notes

The page of a release has its **Release notes**: a title, which starts as the release's name, and text with headings,
lists, links, images, code and tables. Project admins write them, at any time, and everyone who can open the project can
read them. **Start from work items** adds the titles of the delivered, unarchived work items in the release, grouped by
type, without sub-tasks, requirements or incidents, to what is already written. A save is refused when someone else
saved since you opened the notes. Images count against the project's image allowance, and notes are part of a project
export. Writing notes is free.

Admins **Publish** the notes of a released release on the project's [feedback portal](#feedback-portal), which must be
on. Publishing is paid. **Release** offers to publish a draft at the same time, so that the emails about shipped ideas
can link to it. Changes to published notes are public as soon as they are saved. **Unpublish**, or reopening the
release, returns them to a draft.

The portal then has a **What's new** tab, with its own address and a link for each release, newest first, which search
engines are asked not to index. Each entry lists the public ideas linked to the release or to its work items, and
shipped ideas link back to it. It is hidden while the portal is off or the subscription has lapsed, or **Releases** is
turned off for the project. Notes are kept, and their images are public only while they are published.

### Timeline

A project's **Timeline** page draws its epics, releases and sprints as bars from their start and end dates, with those
that have no dates listed beside each chart.

![The timeline of a project with an epic and its release](img/project-timeline.png)

- **Move and resize:** people who can manage the project can drag a bar to move it, or drag its ends to change the dates. With a bar
  focused, the arrow keys move it by a day, and Shift with an arrow key moves its end. The new dates are saved to the
  epic, release or sprint, and the bar goes back if they can't be saved. Released releases and completed sprints stay
  where they are.
- **Without dates:** an epic, release or sprint with no dates is listed under its chart, with start and end date
  fields for those who can manage the project. Once both are set the bar appears.
- **Dependencies:** an arrow runs from an epic that blocks another (a "blocks" link between the two) to the epic it
  blocks, in red when the blocker ends after the other starts.
- **Progress:** an epic's bar fills with the share of the work directly under it that is done. Work closed without being
  delivered isn't counted.

### Dependency graph

The **Dependencies** page of a project draws the "blocks" links between work items as a graph, with what blocks an item
to its left and what it blocks to its right. It is free.

- **Scope:** draw the whole project, one release or one sprint. On a work item with a Blocks or Blocked by link, choose
  **View dependency graph** to draw the chains of that single item. The chosen scope is kept in the page's address, so
  it can be shared.
- **Whole chains:** the items asked about come with every item chained to them, in any project you can open. Items with
  no blocks link are left out, as are archived items.
- **Colors:** the stripe on a card shows the status category: grey to do, blue in progress, green done. A red outline
  marks an item held up by unfinished work, an amber outline and line the critical path, and a purple dashed line a
  cycle. The red badge on a card is how many unfinished items wait on it, directly or through a chain.
- **Critical path:** the longest chain of unfinished items in which each waits on the one before. The page gives its
  length, the sum of the items' original estimates and how many items on it have none. Equal chains go by the larger
  estimate. Items in a cycle are left out of it.
- **Blocking the most work:** the five items with the most unfinished items waiting on them.
- **Cycles:** items that block each other, directly or around a loop, so none can finish first. Remove one of the links.
- **Filter** by assignee, label and type, and choose **Hide finished work**. Open any item by choosing its card.
- **Other projects:** an item in a project you can't open is drawn as a locked placeholder with only its key. It still
  counts in the chains and can't be opened.
- A chain of more than 500 items is cut off, and the page says so.

Finished work, including work in a status that closes it without delivering it, no longer blocks anything. Links don't
restrict anything: a blocked item can still be moved to **Done**.

### Roadmaps

A **Roadmap** plans work items and releases over time on a timeline. Roadmaps belong to a project, team, department or
organization, and are under **Roadmaps** in their navigation (for a department, on its page). A roadmap of a team,
department or organization brings together work from several projects. Roadmaps are free.

![A roadmap with a health update and a timeline of work items and releases](img/roadmap.png)

- Everyone who can see the project, team, department or organization can read its roadmaps. Its admins create, rename
  and delete them, and add and remove what is on them.
- A roadmap holds work items and releases. It refers to them rather than copying them, so their dates, status and title
  are always those of the project. Dates are changed on the work item or release, and show on the timeline. Items
  without dates are listed under **Without dates**. Taking something off a roadmap, or deleting the roadmap, doesn't
  change the work item or release.
- **Add to roadmap** lists the work items and releases of the owner's projects that you can open, which can be searched
  by key, title or name. A project's roadmap holds that project's work only. A team's holds the projects it owns or takes
  part in, a department's those of the department and its teams, and an organization's everything below it. A roadmap
  holds up to 500 items.
- If you can't open a project, you still see its work on a roadmap, but only as the key, title, dates and status
  colour. There is no link, and the project, description and people aren't shown.
- A roadmap name is unique for its project, team, department or organization, ignoring case.
- Drag a bar to move a work item or release, or drag either end of the bar to change its start or end date. With a bar
  focused, the left and right arrow keys move it a day, and Shift with an arrow key moves its end. This saves the dates on
  the work item or release itself, as editing it there would, so it needs the same permission. If the change isn't
  allowed, the bar goes back and you are told. Bars you may not change have no handles: a release needs project admin,
  a work item any role but viewer. Work in a project you can't open can't be changed.
- Filter a roadmap by text in the key or title, status (or **Not done**, which also drops released releases), work items
  or releases, project, priority, assignee and label, and group the timeline by status, project, type, priority or assignee (a
  work item with several assignees is under the first by name). The filters and grouping are kept in the page's
  address, so a link shares the view.
- **Show as** switches the roadmap between the timeline and a **Calendar** of months. The calendar shows each item over
  the days it covers, week by week, with **Today** and the arrows to move between months. It uses the same filters. Dates
  are changed on the timeline, and items without dates are listed under the calendar. The choice is kept in the page's
  address.
- **Board** is a third choice in **Show as**: **Now**, **Next**, **Later** and **Done** columns. Work is placed by its
  status and dates: done or released is Done; under way, started or past its end is Now; starting within 60 days is
  Next; the rest, undated included, is Later.
- **Table** is a fourth choice in **Show as**: a row for each item with its key, title, type, project, status, priority,
  assignees, labels, dates and progress. It shows what the filters leave, in the roadmap's order.
- **Zoom** sets how wide a day is on the timeline: weeks, months or quarters, or **Fit to width**, which makes the whole
  timeline as wide as the page so nothing needs scrolling sideways.
- **History** lists the latest 50 things done to the roadmap, newest first: who created or edited it, added or removed an
  item, changed the order, posted a status update, or turned the share link on or off. It is under the status and is read
  when opened. What is done to the work items themselves is in their own history.
- **Saved views.** Once a filter, grouping or layout is set, **Save view** names it, and **Saved views** brings it back
  later. A view is yours alone, per roadmap, and you can keep 50. Choosing a view sets the filters, grouping and layout
  in the page's address, and **Delete view** removes the one you are looking at.
- **Print** opens the browser's print dialog with the roadmap alone: the menus, filters and buttons are left out, and
  the timeline is shown at the quarter zoom so that more fits a page. Choose **Save as PDF** in the dialog to keep a
  copy. A shared roadmap can be printed the same way.
- **Reordering.** Admins move an item up or down in the list with the arrows beside it. The order is the order of the
  rows on the timeline, and is the same for everyone. With a filter set, an item moves past the next one that is shown.
- **Create work item** (admins) makes a work item in one of the projects the roadmap covers, with a type, title and
  dates, and puts it on the roadmap in one step. A project's own roadmap makes it in that project. The type starts as
  the epic when the project has one. You need to be able to create work items in that project.
- **Live changes.** A roadmap follows the projects whose work is on it, and reads itself again when someone changes that
  work or the roadmap, so dates, status, progress and health stay current without reloading. A roadmap follows up to 10
  projects, and only those you are a member of, so work in projects you can't open does not update on its own.
- **Progress.** An epic, or any work item with items under it, and a release, show how many of the work under it is done,
  as a fill in its bar and in the list. The top of a roadmap says how many of its work items are done.
- **Dependencies.** Where one work item on the roadmap **blocks** another, an arrow runs from the end of the blocker to
  the start of the blocked item. It is red, with a warning in the list, when the blocker is not done and ends after the
  other starts. Only links between work you can open are drawn. Links themselves are added on the work item.
- **Health.** An admin can post a status update on a roadmap: **On track**, **At risk**, **Off track**, **Completed**,
  **On hold** or **Cancelled**, with a note.
  The latest update is the roadmap's health, shown on the roadmap and in the list of roadmaps. The roadmap shows the
  latest update, and **Show all updates** lists the earlier ones, newest first.
- **Follow updates** (anyone who can see the roadmap) notifies you of every status update posted, in the app and, if you
  chose that on the Notifications tab of your Profile, by email. **Stop following** ends it. Admins of the owner are
  told of each change of health without following. Viewers of a team can't follow its roadmaps, as the team's viewers can only read.
- **Export CSV** downloads what the roadmap shows with its current filters: key, title, type, project, status, dates,
  progress and what blocks each item. Work in a project you can't open has only the key, title, dates and status.
- **Export image** downloads a PNG of the timeline of what the roadmap shows with its current filters and grouping: the
  months, a bar for each item with how far its work is done, and today. Items without dates are counted at the bottom.
  It leaves out the dependency arrows.
- **Share** (admins) creates a link that anyone who has it can open to read the roadmap, without signing in. They see
  the name, description, health and latest update, and each item as its key, title, dates and status, with its progress
  and what blocks it. No names, projects, links or descriptions are shown, and nothing can be changed. **Create a new
  link** replaces the old one, and **Stop sharing** makes the link stop working. Sharing is off until an admin turns it
  on, and is per roadmap.

#### Keyboard shortcuts for Roadmaps

On a roadmap, press **?** or select the keyboard button to list them. They work when you aren't typing in a field and no
dialog is open.

| Keys | What they do |
|---|---|
| **N** | Add existing work items and releases to the roadmap (admins) |
| **C** | Create a work item on the roadmap (admins) |
| **J**, **K**, **↓**, **↑** | Next and previous item of the list. The arrows work once an item has the focus |
| **Enter** | Open the focused item |
| **E** | Go to the focused item's timeline bar, or its date field when it has none, if you may change its dates |
| **←**, **→** | On a timeline bar, move it by a day |
| **Shift** with **←**, **→** | On a timeline bar, change its end by a day |
| **Esc** | Return from the timeline to the item |
| **1**, **2**, **3**, **4** | Show as timeline, calendar, board or table |

Single keys can be turned off in your profile, as described under
[keyboard shortcuts for Projects](#keyboard-shortcuts-for-projects).

### Service catalog

The **Service catalog** lists the services an organization, department or team runs, who owns them, what they depend on
and the work and documents about them. It is under **Services** in the navigation of an organization or team (for a
department, on its page), and each project lists the services linked to it under **Services**. Reading is free.
Creating and changing services needs a subscription, where subscriptions are turned on, as for a team's or
organization's other premium features. Deleting and unlinking are always allowed.

- Everyone in the organization, department or team can read its services. Its admins create, change and delete them,
  and link what they relate to. A service belongs to one of them and is shared by its projects.
- A service has a name, description, lifecycle (**Experimental**, **Production** or **Deprecated**), a tier from 1 (the
  most critical) to 4, or none, labels, an owning team and up to 20 links to its repository, dashboard, on-call,
  documentation or elsewhere. Links must be `http` or `https` addresses. A name is unique within the owner, ignoring
  case. The owning team has to be a team of the owner: a team's own services can only be owned by that team, and a
  department's or organization's by a team below it.
- **Depends on** and **Used by** are set on the service that depends on another, among the owner's services, up to 50
  of them. A service can't depend on itself. The service's page lists both sides and draws a graph, with the services
  that use it on the left and those it depends on on the right. Selecting a service in the graph opens it.
- **Projects**, **Runbooks and wiki pages**, **Work items** and **Releases** link a service to what concerns it. A wiki page that is a [runbook](#wiki) shows its severity and when it was tested. Choose
  **Link**, search, and pick one. The choices are those within the owner that you can open, so a wiki page you can't
  read, or a project you aren't in, isn't offered and isn't shown to others who can't open it either. A service can be
  linked to 200 of each. Unlinking, or deleting the service, doesn't change what was linked.
- Search the list by name or description, and filter by owning team, tier, lifecycle and label. **Without an owner**
  lists the services no team owns.
- A project's **Services** page lists the services linked to it. It only shows those of a team, department or
  organization you are in, so a collaborator from outside doesn't see them.

![Service catalog list with filters](img/service-catalog-list.png)

![A service with its links, dependency graph and linked work](img/service-catalog-detail.png)

### Objectives and key results

**Objectives** say what an organization, department or team is trying to achieve in a period, and **key results** say
how you will know. They are under **Objectives** in the navigation of an organization or team (for a department, on its
page), and a work item lists the objectives that count it under **Objectives**. Reading is free. Creating and changing
objectives, key results and check-ins needs a subscription, where subscriptions are turned on, as for a team's or
organization's other premium features. Deleting and unlinking are always allowed.

- An objective belongs to one organization, department or team. Its admins create, change and delete objectives and
  key results and link the work they count. Members read. The **owner** of an objective, who has to be a member of the
  scope, can also **Check in** on it.
- An objective has a title, description, owner and a period, either a **Quarter** or **Custom dates**. It can **roll up
  to** a parent objective in the same scope or one above it, so a team's objective can feed a department's, and a
  department's an organization's. An objective can't roll up to itself or to one of its own descendants, and the chain
  is at most 6 levels deep.
- An objective has up to 10 key results. A key result is **Updated by hand**, with a start, current and target value and
  a unit, or it is measured by work, as a percentage of what is done:
  - **Work items done** counts the work items you link.
  - **Epics done** counts the child items of the epics you link, or the epic itself when it has none.
  - **Releases done** counts the items in the releases you link.
  - **Initiatives done** counts the work of the [initiatives](#initiatives-and-quarterly-planning) you link, the
    initiatives of the objective's scope and below that you can open. Work in more than one of them counts once. An
    initiative lists the objectives that count it under **Objectives**.

  Archived items and those marked not delivered aren't counted. A key result counts up to 200 links, and changing how it
  is measured removes the links.
- **Progress** of a key result is how far its current value is from the start to the target. The progress of an
  objective is the average of its key results and of the objectives that roll up to it, each counting equally.
- A **Check-in** records the status (**On track**, **At risk** or **Off track**), a note, and new values for the key
  results updated by hand. The objective shows the latest status and note, and the **History** of check-ins.
- The list is a tree, with each objective under the one it rolls up to, and its progress. Filter it by period, owner,
  status, and on an organization or department by team. An objective that you can read and that those listed roll up to
  is shown for context.
- You can read the objectives of your own scope and of those above it, so a team sees the department's and
  organization's objectives it contributes to. A member of an organization reads only the organization's own objectives,
  not those of its departments and teams, unless they are an admin.
- Work you can't open is shown only as a count, such as "2 linked that you can't open", but still counts in the
  progress, so that everyone sees the same number.

![Objectives as a tree with progress](img/objectives-list.png)

![An objective with its key results, linked work and check-ins](img/objectives-detail.png)

### Initiatives and quarterly planning

An **initiative** groups epics and work items from several projects into one effort of an organization, department or
team, with an owner, dates and a status. It is under **Initiatives** in the navigation of an organization or team (for a
department, on its page). Reading is free. Creating and changing initiatives, the work they group and where it is
placed needs a subscription, where subscriptions are turned on, as for a team's or organization's other premium
features. Deleting and removing work are always allowed.

- An initiative belongs to one organization, department or team. Its admins create, change and delete initiatives, add
  the work and place it on the planning board. Members read. The **owner**, who has to be a member of the scope, is the
  person accountable.
- An initiative has a title, description, owner, **Start date** and **End date**, and a **Status** of **Planned**,
  **On track**, **At risk**, **Off track** or **Done**. You set the status yourself.
- **Add work** finds epics and work items by their title or key in the projects of the scope, so an organization's
  initiative can group work from its projects and its teams' projects, whatever project they are in. An initiative groups
  up to 200 epics and work items, and you only find what you can open yourself.
- **Progress** is the share of the grouped work that is done: an epic stands for the work under it, or for itself when it
  has none. Archived items and those marked not delivered aren't counted.
- Work in projects you can't open isn't listed. It is shown as a count, such as "Items in projects you can't open,
  counted in the progress only: 2", but still counts in the progress, so that everyone sees the same number.
- A work item lists the initiatives that group it, or the epic it is under, under **Initiatives** on its page. It only
  lists those you can open.
- The page has three views: the **List**, which can be filtered by quarter, owner and status, the **Planning board**,
  and the **Roadmap**.

**Planning board.** Choose a quarter, or **Custom period** and the dates it runs from and to, to see a column for each
team of the scope that you can open. An initiative is in a team's column when you **Place in a team's column**, from the
list of those **Not placed yet**, or when work of the initiative is placed in that column from the initiative's page,
with the **Column** next to the work. Admins can also drag an initiative to another column, or use **Move to** on its
card, which works from the keyboard. Moving it takes it, and the work placed in it, out of the column it left.

Each column shows how many points are planned in it, which are the story points of the work placed there, against the
team's **capacity**. That is the points entered for the sprints of that team that overlap the period (see
[Sprint capacity](#sprint-capacity)), worked out as each sprint's own capacity is: after each person's allocation, focus
factor, working days, time off and the holidays that apply. A sprint that only partly overlaps the period counts the
share of its working days that fall in it, so a quarter takes the sprints in it whole and a custom period of one week
takes that week of them. A column with more planned than its capacity says so. Teams without capacity entered show only
what is planned. Taking an initiative out of a column also takes its work out of it.

![Planning board for a custom period, with the capacity of the sprint less its holiday](img/initiatives-plan-custom.png)

**Roadmap.** The initiatives of the list, with the filters set there, are drawn as bars by their dates on one timeline,
shaded by progress and colored by status. A bar opens the initiative.

![Initiatives with progress and status](img/initiatives-list.png)

![Planning board with a column and capacity per team](img/initiatives-plan.png)

![Roadmap by initiative](img/initiatives-roadmap.png)

![An initiative with work from several projects, placed in team columns](img/initiatives-detail.png)

### Watching and Notifications

Work item notices appear under the bell at the top of the page. Where the server has email for them on (see
`config.item_email_notifications` in [Configuration](CONFIGURATION.md)), they are also emailed, unless you turned that
off on your profile. You are never told about your own changes.

- You're told when you're assigned an item, when someone mentions you, and when someone replies to your comment.
- Type **@** in a description or comment to mention someone with access to the project, then pick the name.
- Watching an item also tells you about new comments, status changes, and it being archived or restored. Choose
  **Watch** or **Stop watching** on the item's page.
- You start watching an item you create, are the reporter of, are assigned, comment on or are mentioned in. After you
  stop, only being assigned or mentioned again starts it.
- Repeated news of one kind about an item shows as one notice with the latest. Notices expire after 30 days.
- Editing a description or comment only notifies the people newly mentioned.

### Links

Choose **Add link** on a work item's page to link it to another: **Blocked by**, **Blocks**, **Duplicates**,
**Duplicated by** or **Relates to**. The other item shows the matching link. Everyone who can open the project can add
and remove links.

- Search by key, title or external reference across every project you can open. Items of the same project are listed first.
- Two items have one link between them. Remove it to choose a different one.
- Someone who can't open the other item's project sees only its key, in the list of links and in history, and can't
  remove the link.
- An unfinished item is marked **Blocked by** the key of the item holding it up, on the list, the table and the board,
  while an item blocking it is not **Done** or archived, including one you can't open. See the
  [dependency graph](#dependency-graph) for the whole chain.
- Links don't restrict anything: a blocked item can still be moved to **Done**.

### Archive

Archive a work item to put it out of the way while keeping it and its history. Everyone who can open the project can
archive and restore.

- The items under it are archived with it. They leave the list, the board and the parent choices.
- Choose **Archived items** on the list to find them. An archived item can be read but not edited, moved or commented
  on. Project admins and comment authors can still delete comments.
- An archived item keeps its links. They can be removed from the item at the other end, but not from the archived one,
  and no new link can be made to it.
- **Restore** brings back the item and those archived with it. Any archived on their own beforehand stay archived.
- An item under an archived parent can't be restored until the parent is.
- **Delete** is permanent and removes the item's history.

### History

Open the **History** tab of a work item to see who changed what and when, newest first.

- It records creation and changes to the title, type, status, priority, parent, assignees, reporter, labels, story
  points, dates and external reference. Moving an item on the board records its new status.
- A change to the description is noted, but earlier versions are not kept.
- Archiving and restoring are recorded, as are links added and removed, and changes of release or sprint.
- Reordering is not recorded, and comments are not repeated there.
- Items created before history was added only show who created them and when.
- Deleting an item deletes its history.

### Comments

Comment on a work item from its **Comments** tab. Everyone who can open the project can comment and reply.

- Comments and replies are written like descriptions, with formatting, tables, links and images.
- Replies are one level deep: you reply to a comment, not to a reply.
- Only the author can edit a comment. The author and project admins can delete it.
- A deleted comment that has replies stays as a placeholder until the last reply is deleted.
- **Reactions.** Choose the smiley under a comment or reply to react with an emoji, and choose your own reaction again
  to take it back. Each emoji shows how many people reacted, and who when you point at it. You can react once with each
  emoji. Anyone who can comment can react, imported comments included. Viewers, and archived items, only show the
  reactions that are there. Reacting tells nobody and doesn't make you a watcher of the item, and others see it without
  reloading. Deleting a comment that has replies removes its reactions, and a person's reactions go with their account.
- Through the [API](#api-access), reactions are listed on each comment as `reactions`. `POST`
  `/api/projects/{projectId}/items/{itemId}/comments/{commentId}/reactions` with a `reaction` adds the emoji, up to 32
  characters, and `DELETE` `.../reactions/{reactionId}` takes back your own. The [project export](#export-a-project)
  has them in `comment_reactions.jsonl`.

### Attachments

Where the server keeps files in a directory or a bucket, a work item has an **Attachments** section for files such as
screenshots, documents and logs. Choose **Attach file** or drop files onto the section.

- PNG, JPG, GIF, WebP, TXT, MD, JSON, PDF, DOC and DOCX files can be attached, up to 10 MB each unless the server sets
  another limit. The file has to be what its name says. Files are not scanned for viruses, so open `doc` files with care.
- The section shows how much of the project's room is used.
- With subscriptions enabled, attaching needs a subscription of the team or organization that owns the project, see
  [Free and Subscribed Projects](#free-and-subscribed-projects). Without one the section only lists the files already
  attached, which can still be downloaded and removed.
- Files are downloaded, not shown in the page. Everyone who can open the project can download them.
- The person who attached a file and project admins can remove it. Adding and removing show in the item's history.
- An archived item's files can be downloaded, not changed.

### Checklists

A work item has a **Checklist** section for the small steps inside it, such as a definition of done or a release
checklist. Checklists are free. Type an entry and press Enter to add it. Pasting several lines adds an entry for each.

- An item has up to 100 entries of up to 255 characters. Select the box to check an entry, its text to change it, or the
  arrows or the grip to move it. Progress shows as `3/5` on the item, board cards and the work item list and table.
- Everyone who can edit the item can add, check, move and remove entries. Viewers and archived items only read the list.
- **Make sub-item** turns an entry into a sub-item with its text as title, of the first type offered one level below the
  item, and removes the entry. It isn't offered by an item whose type has no level below it.
- Changes are seen at once by others looking at the item. Adding, removing and checking show in the item's history,
  and checking tells nobody.
- Cloning an item copies its checklist, with no entry checked. The [project export](#export-a-project) includes the
  entries.
- Through the API, `GET` and `POST` `/api/projects/{projectId}/items/{itemId}/checklist`, `PUT` and `DELETE`
  `.../checklist/{entryId}` and `POST .../checklist/{entryId}/convert`. `POST` takes `text`, which adds an entry for
  each of its lines, and `PUT` any of `text`, `checked` and `position` (from 0). Items carry `checklistTotal` and
  `checklistDone`.

### Acceptance criteria

A work item has an **Acceptance criteria** section for the tests of what done means for that item. Unlike a
[checklist](#checklists), which tracks steps, each criterion is met or not, and shows who met it and when. They are free.

- A criterion is one line of up to 255 characters. Select **Add Given / When / Then** to give it the optional steps of
  that form, each up to 500 characters. An item has up to 50 criteria.
- Select the box to mark a criterion met, the pencil to change it, or the arrows to move it. A met criterion shows who
  met it and when. Setting it back clears them.
- Progress shows as `2/4` beside the checklist's on the item, board cards and the work item list and table. Filter the
  list to **Unmet criteria only** to find items that still have some, in the filters, saved views and the address
  (`unmetAcceptance=true`).
- Everyone who can edit the item can add, change, meet and remove criteria. Viewers and archived items only read them.
- Adding, changing, removing and meeting show in the item's history. Meeting a criterion tells nobody.
- **Require them before done.** In a [workflow rule](#workflow-rules), **All acceptance criteria met** can be chosen
  under **Needs before entering** for a status, usually a done status. An item with a criterion not met can't enter it.
  An item with no criteria can.
- [Item templates](#item-templates) can list criteria, which new items start with, none met. Cloning an item copies its
  criteria, none met. The [project export](#export-a-project) and the [work item export](#exporting-work-items) include
  them, and a CSV file's **Acceptance Criteria** column [imports](#import-from-a-csv-file) as criteria, one for each line.
- Work items added to a [Planning Poker game](#planning-poker-from-work-items) show their criteria, with whether each is
  met, as the story's acceptance criteria. Like the rest of the story it is a copy.
- Through the API, `GET` and `POST` `/api/projects/{projectId}/items/{itemId}/acceptance-criteria`, and `PUT` and
  `DELETE` `.../acceptance-criteria/{criterionId}`. `POST` takes `text` and the optional `given`, `when` and `then`,
  and `PUT` any of those, `met` and `position` (from 0). Items carry `acceptanceTotal` and `acceptanceMet`, and
  `GET /api/projects/{projectId}/items` takes `unmetAcceptance=true`. An AI agent connected through
  [MCP](#connect-an-ai-agent-mcp) reads them with `get_work_item` and can add and update them.

### Definition of done and ready

A project can keep a **definition of done** and a **definition of ready**: criteria every work item is held to, such as
"Tests pass" or "Acceptance criteria written". They are free, and set by project admins in **Settings**, under **Work
items**.

- Each criterion is for one item type or for all of them. A definition has up to 50 criteria of up to 255 characters.
- Criteria show in each item's **Checklist** as entries that are ticked per item, and the count on the card includes
  them. They can be ticked and moved like other entries, but their text is changed and removed in the project's
  settings, not on the item.
- Changes apply to items not yet done. Adding a criterion adds an unticked entry to them, changing its text changes
  theirs, and removing it removes theirs. A done item keeps the entries it had, as the work was done by them. Each
  change shows in the history of the items it reached. New items start with the criteria of their type.
- A **rule** for each status says what happens when an item with criteria of the definition of done unticked moves to
  it, usually a done status. **Warn** asks the person to confirm. **Block** refuses, unless a project admin confirms
  that they override it. A rule for the definition of ready does the same when an item is planned into a sprint.
  Without a rule, nothing is checked.
- Where the move is automatic, such as closing a parent whose sub-items are done, completing a sprint or a code
  webhook, an item that a rule holds back stays where it is.
- Project templates carry the criteria and rules, and the [project export](#export-a-project) includes them as
  `definition_criteria` and `definition_rules`.
- Through the API, `GET /api/projects/{projectId}/definition`, `POST .../definition/criteria` with `kind` (`done` or
  `ready`), `typeId` and `text`, `PUT` and `DELETE` `.../definition/criteria/{criterionId}`, and `PUT
  .../definition/rules` with `rules`, each a `kind`, a `statusId` (empty for ready) and a `mode`. A move held back by
  a rule answers 409 `ITEM_DEFINITION_UNMET:<kind>:<mode>:<count>`. Repeat it with the header `X-Definition-Override:
  true` to go past a warning, or a block as an admin of the project.

### Prioritization scoring

Planning Poker estimates effort, but nothing says what is worth building. A project can score its work items with a **scoring
model** and rank the backlog by the result. It is free, and set by project admins in **Settings**, under **Work
items**.

![Choosing the RICE model and the fields it reads](img/project-scoring-settings.png)

- A project picks one model:
  - **RICE** scores reach × impact × confidence ÷ effort. Confidence is a percentage, such as 80.
  - **ICE** scores impact × confidence × ease.
  - **WSJF** scores (business value + time criticality + risk reduction) ÷ job size.
  - **MoSCoW** scores a choice field by the order of its choices, the first scoring highest. With the choices Must,
    Should, Could and Won't they score 4, 3, 2 and 1.
  - **Custom** adds up number fields, each times a weight from -1000 to 1000, up to 10 fields. Fields left empty count
    for nothing.
- The inputs are [custom fields](#custom-fields) of the project, so they are set on a work item like any other field,
  in the item's form or its detail page, in bulk, in an import and through the API. Choosing
  a model makes a number field for each input the project doesn't have, or reads the one of the same name that it has.
  Switching between models keeps the fields they share, such as impact. A field a model reads can't be deleted until
  the model stops reading it.
- The score is worked out when an input changes, and when the model or the choices of its field change, so it is never
  out of date. An item has no score until it has every input of the model, or when its divisor, such as the effort
  of RICE, is not above zero. Scores are rounded to two decimals.
- The score shows on cards, in lists and the backlog, on the item's page, and as the **Score** column of the table
  view, which sorts by it. Items can be filtered to those with or without a score, and to those scoring at least a
  number. Saved views keep the column, the sort and the filters.

![The table view sorted by the Score column, an item without every input having no score](img/project-scoring-table.png)

![The backlog after ranking by score, each item showing its score](img/project-scoring-backlog.png)

- **Rank by score** on the backlog page puts the backlog, the unfinished items that are in no running sprint, in the
  order of their scores, the highest first. Items without a score follow in their old order, and the rest of the
  project stays where it was. It is for project admins.
- The **Reports** page lists the ten open items with the highest scores along with their inputs.

![The top scored work report](img/project-scoring-report.png)

- Project templates carry the model and its fields, which are made again in the project made from the template. The
  [project export](#export-a-project) includes the model as `scoring_model` and each item's `score`, and a work item
  export has a **Score** column. The inputs are among the custom fields.
- Through the API, `GET /api/projects/{projectId}/scoring` returns the `model` and its `inputs`, each with a `role`,
  its `fieldId` and a `weight`, and `PUT` sets it from a `model`, optional `inputs` and, for roles left out, the `names`
  of the fields to make (and the `choices` of a MoSCoW field). `DELETE` stops scoring and clears the scores, and `POST
  .../scoring/rank` ranks the backlog. Items have a `score`, `GET .../items` takes `sort=score`, `scored=true` or
  `false`, and `minScore`.

### Requirements and traceability

A **Requirement** is a work item type for a need the work is built to satisfy. It is free, and every project has it
along with the other types. Make one like any work item, choosing the type **Requirement**.

![Creating a requirement, which starts as a draft](img/requirements-create.png)

- A requirement is numbered with its own prefix, `REQ-1`, `REQ-2` and so on, in place of the project's key. The numbers
  are the project's, so they are never reused. A new requirement starts as a **Draft**.
- Requirements have their own statuses: **Draft**, **Approved**, **Implemented** and **Verified**. They are offered to
  every work item like other statuses, so an organization, department or team can hide the ones it doesn't want, or
  limit where each can lead with a workflow. Comments, history, attachments, custom fields, labels and search work as
  they do for other items.
- On a requirement, **Add link** also offers **Satisfied by** and **Verified by** for the work that builds it and the
  work that proves it is met, and **Derived from** and **Parent of** for other requirements. On other work items it
  offers **Satisfies** and **Verifies**. Only work is linked to a requirement this way, and only a requirement derives
  from another requirement. Everything else about [links](#links) applies, including one link between two items.

  ![The links of a requirement](img/requirements-item.png)

- A wiki page is linked to a requirement from the page, as it is to any work item.

**Traceability** is a page of the project, next to **Reports** and shown when reports are on. It finds the gaps:

![The traceability page, with coverage by release](img/requirements-traceability.png)

![Requirements that nothing satisfies](img/requirements-gaps.png)

- **No work**: requirements nothing satisfies.
- **Work not done**: requirements whose work is not all done. Work that was not delivered, such as **Canceled**, and
  archived work are left out.
- **Work without a requirement**: active work of the standard level that neither satisfies nor verifies a requirement. Epics and sub-tasks
  are left out. The first 500 are listed.
- A requirement's **progress** is the share of its work that is done. A requirement that others derive from counts the
  work of those too. It is **verified** when done work verifies it.
- **Coverage** counts the requirements, those with work, those whose work is all done, and those verified. It is also
  given for each release, by the release a requirement is in, and **All releases** can be narrowed to one release or
  to requirements in none.
- **Export CSV** downloads the report for the release chosen: a row for each requirement, then one for each piece of
  work without a requirement.
- Work in a project you can't open counts as work, but only its key is shown, and it is not counted as done.
- Requirements are in the [project export](#export-a-project) with the other work items and their links, and in the
  work item export as items of the type **Requirement**.
- Through the API, `GET /api/projects/{projectId}/traceability` and `GET .../traceability/export`, each with the
  optional `releaseId` (a release ID, or `none`). Links take the relations `satisfies`, `satisfiedBy`, `verifies`,
  `verifiedBy`, `derivedFrom` and `parentOf`.
- **Sign-off** (premium) asks named people to approve a requirement before it is built, in the way a [wiki page](#wiki)
  is signed off. A project admin turns it on under **Settings** > **Work items** > **Requirement sign-off**, which is
  off for a new project. Then a requirement shows **Sign-off** under its details, where anyone who can change it picks
  up to 20 **reviewers**, whether **every reviewer** or **at least** a number of them must approve, and how many
  characters of the title and description an edit may change without taking decisions back. **Ask for review** notifies
  the reviewers, and each approves or requests changes, with a comment which requesting changes needs, on the version
  they read.
- An edit to a requirement's title or description is a new version. Decisions made on an earlier one no longer count,
  unless the edit stayed within the tolerance, the requirement shows **Changed since approval** and the reviewers are
  asked again. Other changes, such as its status or assignee, don't. Each decision is kept in the **Sign-off history**
  with who, when and which version.
- The status (**Draft**, **In review**, **Approved** or **Changes requested**) shows beside the requirement in lists,
  boards, tables and the traceability report, and the work item filters narrow to one of them. A requirement without
  reviewers has none. The reviewers are told when asked, and the requirement's reporter, creator and watchers when a
  decision is made, in the app and by email, and project webhooks can choose `item.approval_requested` and
  `item.approval_decided`. Setting reviewers, asking and deciding need a subscription where the instance requires
  one. Turning the setting off keeps what was decided.
- Through the API, `GET` and `PUT /api/projects/{projectId}/items/{itemId}/approval`, `POST .../approval/request`,
  `POST .../approval/decision`, `PUT /api/projects/{projectId}/requirement-approval`, and the `approval` filter
  (`draft`, `in_review`, `approved` or `changes_requested`) of the work item list. The decisions and reviewers are in
  the [project export](#export-a-project), and the status in the work item export.

  ![Turning on requirement sign-off in the project settings](img/requirement-approval-setting.png)

  ![Choosing the reviewers of a requirement](img/requirement-approval-reviewers.png)

  ![A requirement with changes requested, and its history](img/requirement-approval-decisions.png)

  ![A requirement changed since it was approved](img/requirement-approval-changed.png)

  ![The work items narrowed to requirements in review](img/requirement-approval-filter.png)

### Tech debt

**Tech debt** is a flag on any work item, free like the other reports, for work that makes later work slower or riskier
and is not a feature or a fix.

![The tech debt report](img/tech-debt-report.png)

- **Flag it** with the **Tech debt** checkbox on the item, when creating it, in **Edit selected** on the work item list
  (flag, unflag or keep as it is), from an [intake form](#intake-forms) that asks for it, in an import file (see the CSV
  columns above), or when creating a work item from a retro's action item.
- **Rate it**, if you wish, with an **Impact** and an **Effort** of low, medium or high. The ratings only go with debt:
  unflagging an item clears them. Flagging, unflagging and rating are in the item's history, and the date it was flagged
  is kept to tell how old the debt is.
- **Find it.** Debt shows as a **Tech debt** badge in the list, board and table. The **Tech debt** filter of the work
  item list, saved views and the board narrows them to debt or to everything else, and the CSV, JSON and XML exports
  have its columns and follow the filter. The API takes `techDebt=true` on `GET /api/projects/{projectId}/items`.

![Work items narrowed to tech debt](img/tech-debt-list.png)

![Rating an item's debt](img/tech-debt-item.png)

![Flagging items together](img/tech-debt-bulk.png)

The **Tech debt** report on a project's **Reports** page covers the last 3, 6 or 12 months and shows:

- the share of the work delivered in the period that is debt, and of the open backlog that is debt, with the oldest open
  debt;
- both shares by month, and the share of each of the latest completed sprints that was debt;
- how old the open debt is, in bands of up to 30, 90, 180 and 365 days and more, and the oldest 50 open debt items with
  their ratings.

Work closed without being delivered and archived work are not counted. It is `GET /api/projects/{projectId}/tech-debt`
with `months` (3, 6 or 12) and `offset`, your time zone's offset in minutes.

The report goes by the flag **as it is now**: an item flagged today counts as debt in the past months in which it was
delivered. The exception is the open backlog of a past month, which counts an item as debt only from the day it was
flagged. Age is from that day, or from creation for work flagged when it was made.

### Incidents and postmortems

An **Incident** is a work item type for an outage or a degradation of service, tracked from detection to a blameless
postmortem. Incidents are free. Make one like any work item, choosing the type **Incident**.

![Creating an incident, which starts as Investigating](img/incidents-create.png)

- An incident is numbered with its own prefix, `INC-1`, `INC-2` and so on, in place of the project's key. It has its
  own statuses: **Investigating**, **Mitigated** and **Resolved**, offered like other statuses, so they can be hidden
  or limited with a workflow. A new incident starts as **Investigating**.
- Under its description an incident shows its **severity** (SEV1 Critical to SEV4 Low), when it **started**, was
  **detected** and was **resolved**, its **lead** and the **affected services**. Services are the
  [service catalog](#service-catalog) entries linked to the project that you can see. **Time to detect** is from
  start to detection, and **time to resolve** is from detection to resolution.
- Moving the item to a done status such as **Resolved** sets the resolved time to now, and moving it back clears it.
  The resolved time can also be set by hand.
- The **timeline** is a list of notes with the time each happened, added as the incident unfolds and edited or removed
  by anyone who can change the item. An incident keeps up to 200 notes.
- **Create postmortem** makes a wiki page in the project's wiki from a blameless template, with the incident's
  details and timeline filled in, in your language, and links it to the incident. The page names the incident, so the
  incident also lists it under its wiki pages. Wiki must be on for the project.
- **Runbooks used** lists the runbooks that were followed to respond, chosen from the project's wiki and from the
  wiki of the teams that own the affected services, those for the affected services first, up to 20. Each shows its
  severity, when it was tested and whether it is verified, and the runbook lists the incidents it was used in.

  ![The runbooks used in an incident](img/runbooks-incident.png)

- **Action items** are work items made from the incident, in the same project, for the follow-up the postmortem
  agrees on. They are ordinary work items, so they are planned, assigned and done like any other.

  ![An incident with its timeline, postmortem and action items](img/incidents-item.png)

  ![The postmortem made from the incident](img/incidents-postmortem.png)

**Incidents** is a page of the project, shown when reports are on. Choose the period, 90 days by default, up to two
years:

![The incident report](img/incidents-report.png)

- The number of incidents, how many are still open, and the mean time to detect and to resolve.
- Incidents by severity and by month, each with its mean time to resolve.
- **Repeat incidents per service**: services with more than one incident in the period.
- The incidents themselves, up to 500, with severity, status, when detected, time to resolve and whether a postmortem
  exists.
- Through the API, `GET` and `PUT /api/projects/{projectId}/items/{itemId}/incident`, `GET` and `POST .../incident/events`,
  `PUT` and `DELETE .../incident/events/{eventId}`, `GET` and `POST .../incident/actions`,
  `GET /api/projects/{projectId}/incident-services` and `GET /api/projects/{projectId}/incidents/report` with the
  optional `days`.
- The runbooks of an incident are set with `runbookIds` on the incident, and `GET /api/projects/{projectId}/items/{itemId}/incident/runbooks` lists the ones to choose from. On-call schedules,
  paging and a public status page are not part of this.

### Web links

A work item has a **Web links** section for pages that are useful for it, such as a design, a document or a pull request.
Choose **Add web link**, enter the address and, if you like, a title. Without a title the address's site name is shown.

- Only addresses starting with `http://` or `https://` are accepted, without a user name or password in them.
- A link opens in a new tab. An item has up to 50 web links, and never the same address twice.
- Everyone who can edit the item can add and remove web links. Adding and removing show in the item's history.
- An archived item's web links can be followed, not changed.

### Commits and pull requests

A work item shows the commits and pull requests that mention it, from GitHub, GitLab, Forgejo, Gitea, Bitbucket Cloud
or any other code host. The host tells the project through a webhook, so nothing is installed and no account is linked.

**Set it up.** A project admin opens the project's **Settings** and, under **Commits and pull requests**, chooses
**Create webhook**. The address and secret are shown once, and **Create new secret** replaces the secret, so the old one
stops working. In the host's webhook settings, add the address and send **push** and **pull request** (**merge
request** on GitLab) events:

- **GitHub, Forgejo and Gitea:** use the address as it is, content type `application/json`, and paste the secret into
  the **Secret** field. The host signs each delivery with it.
- **GitLab:** use the address as it is, and paste the secret into **Secret token**.
- **Bitbucket Cloud and any host without a secret field:** use the address with the secret, shown with it, which ends in
  `?token=<the secret>`.
- **Any other host or a script:** `POST` JSON to the address, with the secret as `?token=`, as a bearer token or as an
  `X-Hub-Signature-256` signature. The body is an object, or a list of them, with `kind` (`commit` or `pullRequest`),
  `reference` (the commit hash or pull request number), `url`, and optionally `repository`, `title`, `status` (`open`,
  `merged` or `closed`), `author`, `branch`, `text`, `draft` (a pull request not ready for review) and `itemKeys` (keys of
  the work items to link).

**Linking.** A commit or pull request is linked to the work items of the project whose keys it names, such as `TD-12`, in
its message, title, description or branch name, in any case (`feature/td-12-fix` links TD-12). Keys of other projects
are ignored. A pull request is updated as its title and state change, and shows as open, merged or closed.
An update that doesn't say who the author is keeps the one already shown. GitLab only names a merge request's author
when the author caused the event, so one first linked by someone else's event shows no author until then.

- Everyone who can see the item can see its commits and pull requests. Only the first link shows in the item's history.
- An item keeps up to 200 commits and pull requests, and a push is read up to its first 100 commits.
- Removing the webhook stops new links, those already made stay.

**Moving work with pull requests.** Under the webhook, **Move work items with pull requests** gives each of three
events a status, and a work item a pull request names moves to it when that happens. The rules are free, off until
chosen, and only project admins set them.

- **Opened** moves every work item the pull request names, once it is ready for review. A draft waits, and moves
  them when it is made ready.
- **Merged** moves only the work the pull request says it finishes, with a keyword before the key (`fix`, `fixes`,
  `fixed`, `close`, `closes`, `closed`, `resolve`, `resolves`, `resolved`, as in `Fixes TD-12, TD-13`) in its title or
  description, or that has its key in the pull request's branch name. Work that is only mentioned stays where it is.
- **Closed** (without merging) moves every work item the pull request names, as when it was abandoned.
- A rule fires when the pull request's state changes, not each time the host tells of it, so someone moving the work
  by hand afterwards isn't overruled by a new title or a new commit. Reopening a closed pull request fires **opened**
  again.
- Finished work is not moved back by an opened or closed pull request, and archived work is never moved. A move the
  work item's workflow doesn't allow, or whose required fields aren't filled, is not made, and the item's history says
  so. The webhook's answer lists the keys that were `moved` and those `skipped`.
- Moves show in the item's history as made by the code host, and its watchers are told of the status change.
  Commits link work items but never move them.
- **Copy branch name**, in an item's **Actions** menu and the command palette, copies a name such as
  `td-12-add-votes-to-polls`, which the host links back to the item.

### Outbound webhooks

A project can tell another tool when something happens in it, such as a chat bot, a build system or your own service.
Each event is sent to an address you choose as a signed JSON request. Outbound webhooks need a subscription when
subscriptions are on, and a server admin has to turn them on (see
[Outbound webhooks](CONFIGURATION.md#outbound-webhooks)).

**Set it up.** A project admin opens the project's **Settings** and, under **Outbound webhooks**, chooses **Add webhook**,
enters the address (http or https) and ticks the events to send. The signing secret is shown once, so copy it then.
**New secret** replaces it, which stops the old one signing. A project has up to 10 webhooks. **Send test** sends a
`ping` event to check the address.

| Event | Sent when |
|---|---|
| `item.created` | A work item is created, including a sub-item or a clone |
| `item.updated` | A work item is saved with any change, which lists what changed |
| `item.status_changed` | A work item's status changes. A webhook that chose both gets this one for such a save, and `item.updated` for the rest |
| `item.deleted` | A work item is deleted |
| `item.commented` | A comment or reply is added |
| `sprint.started`, `sprint.completed` | A sprint starts or is completed |
| `release.released` | A release is shipped |
| `release.notes_published` | The [notes of a release](#release-notes) are published for the first time. The `release` has their `title` |
| `test.run_created` | A test run is started |
| `test.run_closed` | A test run is closed |
| `test.result_recorded` | A result is recorded in a test run |
| `wiki.page_created` | A wiki page is created, or copied or moved in from another wiki |
| `wiki.page_updated` | A wiki page's title or body is saved |
| `wiki.page_moved` | A wiki page is moved or reordered in its wiki |
| `wiki.page_deleted` | A wiki page is deleted, or moved out to another wiki |
| `wiki.page_restored` | A deleted wiki page is restored |
| `wiki.approval_requested` | A wiki page's reviewers are asked to sign it off |
| `wiki.approval_decided` | A reviewer approves a wiki page or asks for changes. The event has an `approval` with the `decision`, `comment` and `version`, and the page's `approvalStatus` |

Importing work items sends nothing.

**Wiki events.** Wiki events are sent only to webhooks that chose them, for the wiki the webhook belongs to. They have a
`wiki` (`owner` is `project`, `team`, `department` or `organization`, with the `id` and a `url`) and a `page` (`id`, `title`, `parentId`, `version` and `url`).
The page body is never sent; fetch it with the API if you need it. Drafts and live editing states send nothing.
Saves of the same page that come in a quick run, within 30 seconds, are joined into one `wiki.page_updated` with the
latest values, and it is sent after that wait. Importing a wiki sends nothing. Pages that only some people can read, because the page or one above it is
restricted or private, send nothing.

**Team, department and organization wikis.** An admin of a team, department or organization can add webhooks for its
wiki too: open the wiki and choose **Webhooks**. They are the same webhooks as a project's, with the same signing,
retries, limits (10 for each owner), secret handling and delivery log, and they send the wiki events above. Work
item, sprint and release events are for projects only. The payload has the owner under `team`, `department` (with its
`organizationId`) or `organization` in place of `project`. They need a subscription of the team, department or
organization when subscriptions are on, as a project's do, and `feature.wiki` and `feature.project_outbound_webhooks`
on. The API is under the wiki's path, for example `/api/organizations/{orgId}/wiki/outbound-webhooks`, and the same
routes under a department or a team.

**What is sent.** The body is JSON with the event, when it happened (`createdAt`), the `project`, the `actor` (null when
it isn't known or no one did it) and, for work items, the `item` (its `key`, `title`, `type`, `status`,
`statusCategory` and `priority`). `item.updated` and `item.status_changed` have `changes`, a list of `field`, `from`
and `to`, where people are given by ID and a description change has no values. A custom field has `field` as
`cf.{fieldId}` and a `name`. Sprint and release events have a `sprint`
or `release`. Test events have a `testRun` (`id`, `planId`, `planName`, `build`, `environment` and the `counts` of its
cases by result), and `test.result_recorded` also a `testResult` with its `status` and `testCase` (`id` and `title`).
Notes and steps are never sent. Each request has these headers:

- `X-Thunderdome-Event` is the event, and `X-Thunderdome-Delivery` is a unique ID for the delivery.
- `X-Thunderdome-Timestamp` is when it was sent, in seconds since 1970.
- `X-Thunderdome-Signature` is `sha256=` and the hex HMAC SHA-256 of the timestamp, a `.` and the raw body, made with
  the secret. Check it, and that the timestamp is recent, before trusting a request.

```js
const expected = 'sha256=' + createHmac('sha256', secret).update(`${timestamp}.${rawBody}`).digest('hex');
```

**Delivery.** Answer with any 2xx status within 10 seconds. Anything else, or no answer, is tried again up to 8 times
over about two hours, and redirects aren't followed. Events aren't guaranteed to arrive in order, and one can arrive
more than once, so use the delivery ID to ignore repeats. **Deliveries** lists what was sent for 30 days, how each
ended, and sends one again. An address that answers `410 Gone`, or that fails for 3 days, is turned off, and shows why
until a project admin turns it on again.

### Item templates

A template gives a new work item a start: a title prefix, type, priority, description, labels, story points,
sub-items and a checklist. Item templates need a subscription to create or change; anyone who can open the project can use them.

**Set it up.** A project admin opens the project's **Settings** and, under **Item templates**, chooses **Add
template**. Only the name is required. A project can hold 50 templates, and names are unique ignoring case. If a type or
priority is later deleted, the template keeps working without it.

**Use it.** When a project has templates, **Create** offers a **Template** list. Choosing one fills the form, which you
can still change. The title prefix goes in front of the title, its description replaces the one in the form, and its labels are added
to yours.

**Sub-items.** Write one title to a line, up to 20. Saving the new item also adds each as a child, as the first type
offered one level below the item's type, in the same step. If there is no such type, the item is created without them.
Sub-items copy nothing else from the template.

**Checklist.** Write one entry to a line, up to 100 of up to 255 characters. A new item made from the template, or
sent through its [intake form](#intake-forms), starts with them as its [checklist](#checklists), none checked. They are
part of [saving a project as a template](#project-templates) too.

**Acceptance criteria.** Write one to a line, up to 50, with the optional Given, When and Then after the text, separated
by `|`, such as `Sign in | a registered user | they send the form | they see their dashboard`. A new item made from the
template, or sent through its [intake form](#intake-forms), starts with them as its [acceptance criteria](#acceptance-criteria),
none met.

### Intake forms

An intake form lets anyone on a project ask for a work item without knowing how the project is set up. It is an [item
template](#item-templates) that is offered as a form. Intake forms need a subscription to create, change or send, and
they are for people signed in to Thunderdome: there are no public or anonymous links.

**Set it up.** A project admin opens an item template in **Settings**, chooses **Offer as an intake form**, and picks a
type, which every form needs. Write an introduction to show above the form, and choose which of **Description**,
**Priority**, **Labels**, **Story points** and **Tech debt** it asks for besides the title. The title is always asked for.

**Send it.** Forms are listed under **Intake forms** on the project's overview, and each has its own address, which
the template in **Settings** links to. Anyone who can open the project can send one, viewers and members of
participating teams included, though they can't add work items any other way.

**What it makes.** A work item with the template's type, the title prefix in front of the title, the template's
sub-items and checklist, and the template's own values for every field the form doesn't ask for. Whatever else a request sends is
ignored. The person who sent the form is the reporter. The item takes the first status the project offers.

**Limits.** A person can send 20 forms to a project in an hour, after which they are asked to try again later. Turning
a template back into an ordinary one removes its form, and the work items it made stay.

### Time tracking

A work item records the work people did on it in a **Time tracking** dialog. Open it with **Log work** in the item's
**Actions** menu, or press `Q` while nothing is being typed. It shows the time logged and remaining, the entries, and a
form with:

- **Time spent**, in hours and minutes such as `1h 30m`, `45m`, `1.5h` or `1:30`. A number without a unit is not accepted.
- **Time remaining** (optional), your estimate of what is left on the item after this work. Leave it empty to give no
  estimate.
- **Date and time started**, now unless you change it. Times are shown in your own time zone.
- A **work description** (optional), written in the same editor as item descriptions, with formatting, lists, tables
  and links but without images or mentions. It is sanitized by the server, and one left empty is kept as none.

The section adds up the time logged and shows the time remaining from the most recently logged estimate, whichever day
its work was on. Removing that entry brings back the estimate before it.

- Everyone who can edit the item can log work. Only the person who logged it can edit an entry; they and project admins
  can remove it.
- An item has up to 1000 entries, each up to 1000 hours. Entries go along when an item is moved to another project.
- An archived item's work log can be read, not changed.
- Under the item's **Activity** heading, next to **Comments** and **History**, the **Work log** tab lists the work logged,
  latest first, with the totals. Everyone who can open the item can read it, and those who can edit it can choose
  **Log work** there.
- The work log is also available through the API: `GET`, `POST`, `PUT` and `DELETE` on
  `/api/projects/{projectId}/items/{itemId}/worklog`.

#### Timesheet

The project's **Timesheet** page, in the project's menu, adds up the work logged in a period as a timesheet.

- It shows this week, Monday to Sunday, to begin with. Choose other **From** and **To** days, up to 62 days apart, or
  go to the **Previous period** and **Next period**, which move by as many days as the period has, and **This week**
  comes back.
- Each member who logged work has a table of the tickets they worked on, with a column for each day, a total for each
  ticket and day, and their total. Work counts on the day it started, in your own time zone.
- Choose a **Member** to see only their time. The list has everyone who logged work in the period.
- The days and the member are kept in the page's address, so copying it shares that view. Whoever opens the link needs
  access to the project and to be signed in already.
- Everyone who can open the project can read its timesheet, including the time of the other members.
- **Export CSV** saves what is shown, a line for each member, ticket and day and one for each time entry, with the time
  in hours, for spreadsheets and payroll.
- Through the API, `GET /api/projects/{projectId}/timesheet` takes `from` and `to` days (`YYYY-MM-DD`, up to 366 days
  apart), the viewer's `offset` from UTC in minutes and a `userId` to limit it to one member. Time logged on archived
  items still counts, and moving an item to another project takes its time along.
- [Time that isn't on a work item](#time-that-isnt-on-a-work-item) is listed under **Time not on a work item**, below
  each member's tickets, and adds to their total. Each time entry is a line of its own, named by its category and
  description, such as "Meeting - Kickoff with design", or by its category alone when it has none. **Export CSV** has a
  **Type** column that says `Work item` or `Time category`, with that name in the title column.

#### Time that isn't on a work item

Standups, planning, refinement, reviews, retrospectives and other meetings take time that no work item has. The
project's **Time** page, in the project's menu, logs it against a **category** instead. It needs the project's **Time
tracking** feature, which is on by default, and is free.

![The Time page with ceremonies to confirm, suggested time and the time logged](img/project-time.png)

- **Log time** takes a category, the time spent in hours and minutes such as `1h 30m`, up to 24 hours, when it started
  and an optional plain text description. Only the person who logged an entry edits it. They and project admins delete
  it. Admins can't log time for someone else.
- The page lists the entries of a period, this week to begin with, for only you or all members. Everyone who can open
  the project sees everyone's time on the [Timesheet](#timesheet). An archived project's time can be read, not changed.
- A new project has the categories **Standup**, **Planning**, **Refinement**, **Review**, **Retrospective**, **Meeting**
  and **Other**. Admins add, rename, recolor, reorder and archive categories under **Time categories** on the **Time** tab of the
  project's settings, up to 50. A category in use is archived rather than deleted, and keeps its time but takes no more.
- Through the API: `GET`, `POST`, `PUT` and `DELETE` on `/api/projects/{projectId}/time-entries` (`from`, `to`,
  `userId` and `categoryId` limit the list) and on `/api/projects/{projectId}/time-categories`.

#### Ceremonies

Admins schedule the meetings a project holds again and again, under **Ceremonies** on the **Time** tab of the
project's settings. A ceremony has a **title**, a **category**, a **duration**, a **start time**, a **time zone**, the
**weekdays** it is held on, whether it **repeats** every week or every 2, 3, 4, 6 or 8 weeks counted from the Monday of its
first day, its **first** and optional **last day**, and **who is asked**: everyone in the project, or chosen people.
"Standup every weekday at 9am Eastern" and "retro every other Thursday at 3pm Eastern" are each one ceremony. The time
zone is the ceremony's own, so 9am stays 9am when clocks change. A project has up to 50.

![The ceremonies of a project](img/project-ceremonies.png)

- Nothing is logged on its own. A ceremony only works out when it was held. **Upcoming** lists the next 60 days, and
  **Call off** drops one day, such as a holiday, without ending the series. **Bring back** undoes it. A paused ceremony
  (cleared **Held**) is never held, and deleting one keeps the time already logged from it.
- On the **Time** page, **My ceremonies** lists the ceremonies you were asked about that ended in the last 14 days and
  that you haven't answered, with the length of the ceremony filled in. **Confirm** logs it, after you adjust the time
  if you like, and **Skip** says you weren't there. Each is answered once, and a ceremony over 14 days old is logged by
  hand with **Log time**. There are no reminders.
- Through the API, `GET`, `POST`, `PUT` and `DELETE` on `/api/projects/{projectId}/ceremonies`, `GET
  .../ceremonies/{ceremonyId}/occurrences?from=&to=`, `PUT` and `DELETE` on `.../cancellations/{date}`, `GET
  /api/projects/{projectId}/ceremony-occurrences/pending` and `POST` on `.../ceremonies/{ceremonyId}/occurrences/{date}/confirm` and
  `.../skip`.
- The scheduled time also shows in the [sprint capacity](#sprint-capacity), and a project can take it from what members
  give. Through the API, `GET` and `PUT` `/api/projects/{projectId}/ceremony-settings`.

![The sprint capacity with the time ceremonies take](img/sprint-capacity-ceremonies.png)

#### Suggested time

**Suggested time**, at the top of the **Time** page, lists games, retros and storyboards linked to the project that you
took part in during the last 14 days. Nothing is logged until you **Confirm** it, and **Dismiss** says you spent no time on
it. Each is answered once.

- A **Planning Poker** game you played in (not as a spectator) that ended suggests the time spent voting on its stories,
  or the length of the game when there was none. A **Retrospective** you took part in that was completed suggests the
  time from its start to its completion. A **Story Mapping** storyboard you took part in that was changed suggests
  nothing for the minutes, which you have to enter. Suggested time is at least a minute and at most 8 hours, and you can
  change it, and the category, before you confirm.
- The category named **Planning**, **Retrospective** or **Refinement** is chosen for a game, a retro or a storyboard
  when the project has one. Choose another if it doesn't fit.
- A game or retro held during a scheduled ceremony of the same category is one suggestion that says so. Confirming it
  also answers that ceremony, and logs one entry. If you confirmed the ceremony first, there is nothing left to suggest.
- Through the API, `GET /api/projects/{projectId}/time-suggestions`, and `POST`
  `.../time-suggestions/{poker|retro|storyboard}/{sourceId}/confirm` (a category, minutes and optional description) or
  `.../dismiss`.

### Board

A project's **Board** shows the active sprint's items, with its goal, days left and progress, and **Complete sprint**.
Choose a planned sprint or **All items** at the top. Without an active sprint it shows all items. Items created while a
sprint is shown go into it.

![The sprint board of a project](img/project-board.png)

By default the items are shown in three columns: **To do**, **In progress** and **Done**. Each status
belongs to one of them, and every card shows its exact status.

Choose **By status** in **Columns** for a column for each status instead, ordered by category and then as the statuses
are ordered in it. Each column's heading has a dot in the color of its category. A hidden status only has a column
while a card still has it, and the columns scroll across when they don't all fit. Your choice is kept in the address,
so a shared link shows the same board. Project admins can choose **Use for the whole project** to set the columns for
everyone who has not chosen their own, and through `GET` and `PUT /api/projects/{projectId}/board-settings` with
`columnMode` as `category` or `status`.

- Drag a card within a column to reorder it. The order is the same as on the **Work items** page.
- Drag a card to another column to give it that column's first status (by status, that column's status), or pick any
  status on the card. A column the card's [workflow](#item-types-statuses-and-priorities) doesn't let it move to is
  dimmed while you drag it.
- Choose **Create work item**, or the **+** on a column to start the new item there. It goes to the end of the order.
- Filter by type, assignee, reporter, parent, label, release or flagged. The board shows up to 1000 items.

**Quick filters** above the filters keep one click away what people look for most: **My items**, **Flagged**,
**Unassigned**, **Blocked** and **Show older done**. They combine with the other filters, and are kept in the address, so a shared link
shows the same board.

**Old done items are hidden**, so the **Done** column shows recent work:

- Done items of the active sprint stay until the sprint is completed, and are hidden as soon as it is.
- Other done items are hidden 14 days after they became done. Items with no record of when, such as imported ones,
  count from when they were created.

Choose **Show older done** to see them. Nothing is archived: lists, search and reports still include them, and reopening
a sprint brings its cards back. Project admins change the number of days, from 1 to 365, or turn it off under **Board**
in the project's settings; items of completed sprints are hidden either way. Through the API this is
`hideDoneAfterDays` (`0` for never) of the board settings, and
`GET /api/projects/{projectId}/items` only leaves these items out when asked with `hideOldDone=true`.

**Cards in progress show their age**, the days since work on them first started, such as `6d`. It is counted as cycle
time is, so putting an item back and starting it again doesn't reset it. A card turns amber once it is older than the
cycle time of 85% of the items delivered in the last 90 days, which needs at least 10 of them to have one.

**Backlog statuses** mark the point where work is committed to, for teams that don't plan in sprints. Project admins
check one or more **To do** statuses, such as **Backlog**, under **Board** in the project's settings, leaving at least
one unchecked. Until they do, nothing changes.

- The board hides items in a backlog status, unless they are in the sprint being shown. Dropping a card on **To do**
  gives it a status that isn't one.
- When there is no active or planned sprint, the **Backlog** page splits into **Ready**, the other unstarted work, and
  **Backlog**. Drag an item between them, or use **Move to**, to change its status. Started work isn't listed there.

Through the API they are `backlogStatusIds` of the board settings. `GET /api/projects/{projectId}/items` only
leaves these items out when asked with `hideBacklog=true`, and takes `stage=backlog` or `stage=ready`.

**Swimlanes** split the board into rows, **By assignee** or **By epic**. A card with several assignees is in the row of
the first, and cards with nobody or no parent epic are in the last row. Choose a row's name to hide or show it. A card
can be dragged between columns within its row, not to another row, as that would change who or what it belongs to.
Change the assignee or parent on the card's page.

**WIP limits** are the most cards a column should hold. Project admins set them with **WIP limits**, for one or more
of the columns the board shows, from 1 to 999. A column shows its cards against its limit, such as `3/5`, in amber at the
limit and in red over it. Limits are a warning only unless full columns are blocked. The limit counts the
cards the board shows, so a filter that hides cards also changes the count. A board by category and a board by status
each have their own limits, and changing the columns keeps the other's. The limit of a status goes when the status is
deleted. The limits are of a board, and are available through `GET` and `PUT /api/projects/{projectId}/boards/{boardId}/limits`,
by `todo`, `in_progress` or `done`, or by a status's ID.

**Block moving cards into a full column**, in the same form and off to begin with, refuses a change of status that would
put a card over the limit of its new column, on the board, the item's page, in bulk or through the API.

- The limits held to are those of the columns the project admins set for the board, by category or by status.
- A column counts the cards the board opens with: those its own filters and running sprint show, whatever the viewer
  filters by. Items that aren't on the board are not held back.
- Cards can always leave a column or move within it, also when it is over its limit. New work can always be added to
  **To do**, or without choosing a status.
- [Automation](#automation), pull request rules and dropping work from a sprint are not held back.

Through the API it is `blockFullColumns` of the board settings, and a refused change answers `409` with
`BOARD_COLUMN_FULL:<limit>:<board>`.

**Boards.** A project has one or more named boards, and the first is the one it had before. Each has its own columns,
WIP limits, backlog statuses and how long done cards show, set in the project's **Settings** under **Boards**, where
project admins create, rename and delete boards and choose the default. The default board can't be deleted until
another is the default. A board is for the whole project or for one of its teams, and a team's board shows that team's
running sprint. The board picker is on the board page when there is more than one, and is kept in the address
(`?board=`), so a link opens the same board. The default board is the address without one.

A board can also filter what it shows, by type, priority, assignee, reporter, label, release or flagged, chosen in the
same form. The board page applies them over the viewer's own filters, says so above the filters, and no longer offers
the filters the board has already set.

Through the API, `/api/projects/{projectId}/boards` lists and creates boards, `/boards/{boardId}` gets, updates and
deletes one, `/boards/{boardId}/default` makes it the default, and `/boards/{boardId}/settings` and `/limits` read and
write its settings and limits. A board's `filters` are an object of those filters by their query names (`typeId`, `priorityId`, `assigneeId`,
`reporterId`, `label`, `releaseId`, `flagged`) and `GET .../items` applies them when given its `boardId`. The older
`board-settings` and `board-limits` endpoints keep reading and writing the default board. `GET
/api/projects/{projectId}/items` takes `boardId`, for the board whose settings `hideOldDone`, `hideBacklog` and `stage`
follow.

### Item Types, Statuses and Priorities

Admins can add their own types, statuses and priorities, and hide ones they don't use, in **Settings** › **Work items**
of the organization, department or team. The settings page has a group for each feature, such as Planning Poker, Retro
and Work items, and other members can read them.

- A project offers the defaults plus those of its owner and the owner's parents. Hiding applies to everything below.
- A project can also have its own, for itself alone: project admins add types, statuses and priorities, and hide
  inherited ones the project doesn't use, under **Work item types, statuses and priorities** in the project's
  **Settings**. A project can't show what its owner hides, and nothing is overridden until an admin changes it.
- With subscriptions enabled, these need a team or organization subscription.
- Hidden entries aren't offered for new use, items already using one keep it.
- A custom entry can't be deleted while an item uses it.

#### Closed without being delivered

Some statuses close work without delivering it. Of the default ones these are **Canceled**, **Won't Do** and
**Duplicate**. A custom status in the **Done** category counts as delivered unless you turn **Counts as delivered** off
(`notDelivered` in the API). Imports turn it off for statuses they make whose name includes cancel, won't do,
duplicate, not planned or reject.

Such an item is still closed: it is in the **Done** column, no longer blocks anything and is archived like any done
item. It doesn't count as finished work:

- Progress bars, for sprints, releases, epics, sub-items and roadmaps, leave it out of the total.
- Cycle and lead time leave it out, velocity doesn't count it as completed, and burndown takes it out of the sprint's
  scope.
- A completed sprint keeps what was recorded when it was completed, even if the status or its setting changes later.

### Workflow Rules

Admins can set which statuses a work item can move to, and what it needs filled in before it enters a status, in the
**Workflow** section of **Settings** › **Work items** of the organization, department or team. Rules are set for each
item type. The saved rules are shown as a summary, and **Edit** opens the checkboxes to change them.

![Workflow rules](img/workflow-rules.png)

- **Can move to** lists the statuses an item can move to from a status. A status with nothing chosen can move to any
  status, so nothing changes until rules are set.
- **Needs before entering** lists the fields an item must have to enter a status: assignee, story points, priority,
  description, labels, start date, end date, or all acceptance criteria met. It is checked when an item moves into the
  status, and when one is created with it.
- A project uses its own rules for a type, or those of its team, department or organization. A level with rules for a
  type replaces the rules of the levels above for that type. **Remove rules** goes back to the parent's. Project
  admins set a project's rules in its **Settings**, along with its own types and statuses.
- Rules apply to editing, the board, bulk changes and creating or cloning items. Admins can't bypass them. Importing
  issues from another tool isn't checked, as the issues are already in the statuses they have.
- The item page and the board only offer the statuses an item can move to.
- With subscriptions enabled, this needs a team or organization subscription. Without one the rules are kept but
  aren't applied.

### Automation

A project can take care of three things on its own. Each is off until a project admin turns it on in the project's
**Settings**, under **Automation**, and automation is free. What it changes is shown in a work item's history as
**Automation**, with no person named.

**Close a parent when everything under it is done.** When the last open item under a parent is given a done status,
the parent gets the first done status its [workflow](#workflow-rules) allows, and the parent above it is closed in
turn. The status counts as delivered if anything under the parent was delivered, and otherwise
[doesn't](#closed-without-being-delivered). Archived items under the parent aren't waited for. If the workflow allows no done status for the parent, it stays
as it is and its history says that automation couldn't move it. This happens however the last item was finished: on the
board, in the edit form, in bulk, or by a pull request.

**Archive work that has been done for a while.** Once an item and everything under it are done, and none has changed
status for the number of days you set (1 to 365), the item is archived along with what is under it. It is checked every
hour, and at most 500 items are taken in a project each time, each with what is under it. Archived work can be restored, and it is archived
again only after it has been done for that many days again.

**Default assignee.** A new work item with nobody named is assigned to the person you choose, who has to be someone who
can be assigned to the project's work. It applies to items made in the form, from an [intake form](#intake-forms), or
from a game, retro or storyboard. Copies of a work item and imports are left as they are. If the person later loses
access to the project, new work simply goes unassigned.

### Custom Fields

Organization admins can add their own fields to the work items of every project in the organization, including those of
its departments and teams, in **Settings** › **Work items** of the organization. A team that isn't in an organization
defines its own the same way, in its own **Settings** › **Work items**, for all of its projects. Fields appear in the
details panel of each work item, below the built in ones.

- A field is text (up to 1,000 characters), a number, a date, a choice list (up to 50 choices), a multiple choice
  list (any of up to 50 choices), a checkbox, a person or a web address. Its name is unique within the organization or
  team, which can have up to 50 fields. The type can't be changed once a field is created. Fields are shown by their
  order, then their name.
- A **person** is someone who can be assigned to the project's work, picked from the same list as assignees. It is
  stored by user ID, shown by name, and filtered and sorted by name. A multiple choice field keeps the choices in the
  order the field lists them, filters by one of its choices and can't be sorted or grouped. A **web address** is an http
  or https link of up to 2,048 characters.
- Members who can edit items change the values. Others, and archived items, show them as read only.
- Removing a field hides the values items hold for it. Renaming a choice leaves the items that had the old one showing
  it until they are changed.
- A team of an organization has no fields of its own, it uses the organization's, so there is one set to look at.
  If a team with fields joins an organization, its projects show the organization's and the team's are left unused.
- Deleting a team that isn't in an organization deletes its fields.
- With subscriptions enabled, defining fields needs a subscription of the organization or team. Without one the
  projects offer no fields, and the values items hold are kept.
- A project can also define fields of its own, which only its items have, in the project's **Settings** › **Work
  items**, shown below those it takes from its organization or team. A project field can't take the name of one it
  already has from there. Both can be limited to some **item types**, so that a bug has a Severity and a story doesn't.
  Items of other types don't show the field, refuse values for it, and a bulk edit skips them. If every type a field is
  limited to is deleted, it applies to nothing. Deleting the project deletes its fields.
- A multiple choice field can't be set in a bulk edit, as it would replace each item's own choices. A person field can.
- The API lists them at `/api/projects/{projectId}/custom-fields`, manages a project's own at
  `POST /api/projects/{projectId}/custom-fields` (and `PUT` or `DELETE` on `.../{fieldId}`), and sets an item's values with
  `PUT /api/projects/{projectId}/items/{itemId}/custom-fields`. Items include their `customFields`, by field ID. A team's
  fields are managed at `/api/teams/{teamId}/custom-fields`, as an organization's are at
  `/api/organizations/{orgId}/custom-fields`.

Custom fields also work in the project's work item lists:

- **Filter** by up to 10 fields at once. Text matches part of the value, a choice matches exactly, a checkbox is
  checked or unchecked (unchecked includes items never set), and numbers and dates match one value or a range, entered
  as from and to.
- **Sort** the table by a field's column header. Numbers sort as numbers and choices by the order of the choice list.
- **Group** the table by a choice or checkbox field.
- **Columns**: the table's **Columns** dialog lists the fields, up to 10 at a time.
- Saved views keep these filters, sort, grouping and columns. Fields that were removed, or that the project no longer
  offers, are ignored.
- The API takes `cf.{fieldId}=value` on `GET /api/projects/{projectId}/items`, with ranges as `a..b`, `a..` or `..b`,
  and `sort=cf.{fieldId}` or `groupBy=cf.{fieldId}`. Unknown fields and invalid values are refused with a 400.

Custom fields are part of the rest of a work item too:

- **Creating**: the create form asks for the fields that apply to the chosen type, and the API takes `customFields` by
  field ID when creating an item. A value that doesn't suit its field refuses the whole request.
- **History and webhooks**: changes to a field are in the item's history under the field's name, with a person shown by
  name as they were then and several choices as a list. `item.updated` webhooks list them in `changes` with
  `field` as `cf.{fieldId}` and the field's `name`. Fields hidden because the project isn't subscribed are not filtered from
  the history.
- **Export**: CSV, JSON and XML exports have a column or entry for every field of the project, with a checkbox written
  as true or false, a person as their name and several choices joined by commas.
- **Templates** can preset fields, and an [intake form](#intake-forms) can ask for them (up to 10), except a person,
  which the people filling a form in may not be known to the project. A template stays usable when a field it
  names is deleted, the value is dropped. Clearing a prefilled value in the create form lets the template fill it again.
- **Workflow rules** can require a field to have a value before an item moves to a status, named as `cf.{fieldId}`. A
  requirement for a deleted field, or one that doesn't apply to the item's type, is ignored. Zero is a value, an empty
  text, an unchecked box and an empty list are not.
- **Project templates** don't carry custom fields, so an intake form made from one doesn't ask for any.
- **Board**: choose **Card fields** to show up to 5 fields on every card, and **Swimlanes** can be a choice or checkbox
  field, one row for each choice in the order the field lists them, and one for the cards without a value. Both are
  kept in the address, like the board's other views.

### Diagrams

The **Diagrams** page of a project, team, department or organization holds drawings of its systems, flows and data
models. A change saves by itself, shows at once to others with the diagram open, and you can see where they are and
**follow** one of them.

| Diagrams of                       | Read and change them                           | Delete and move                  |
|-----------------------------------|------------------------------------------------|----------------------------------|
| A project                         | Everyone who can open it; viewers only read    | Project admins                   |
| A team, department or organization | Everyone in it                                 | Whoever made it, and its admins |

An archived project's diagrams are read only. Admins of a team, department or organization can hide **Diagrams** from its
menus under its features. Any member of a team, department or organization can rename and delete its labels. Labels and templates belong to the owner they were made in, and aren't shared with what is
above or below it. Linking shapes to work items and services, and attaching diagrams to work items, is for project
diagrams only.

In the rest of this section, what is said of a project's admins and members holds for the admins and members of whatever
owns the diagram.

Start a diagram with **New diagram**, from a [template](#diagram-templates), or by
[importing](#importing-and-exporting-diagrams) SQL, Mermaid, draw.io or JSON. The list searches names, descriptions and the text
of shapes, filters by label, and keeps your favorites first. **Details** holds a diagram's description and labels. Project
members can create labels, admins rename and delete them.

#### Shapes and connectors

Pick a shape from the panel, or find one with **Search shapes**.

| Group    | Shapes                                                                                                                                       |
|----------|----------------------------------------------------------------------------------------------------------------------------------------------|
| Basic    | Card, rectangle, service, ellipse, decision, text, note, boundary, swimlane (column) and lane (row)                                          |
| Software | User, web client, mobile device, function, container, document and table                                                                     |
| Infra    | Server, database, cache, queue, object storage, API gateway, load balancer, firewall and cloud or external system                            |
| C4       | Person, software system, container, component, database, queue, external system and boundary, with a technology or type and a description     |

**Add image** puts a picture on the diagram, where the instance allows image uploads. It counts towards the project's
image storage.

- Drag a dot of one shape to another to connect them. A connector has a label and technology, runs straight or at right
  angles, can be dashed and bent, and takes arrow, UML and crow's foot ends.
- Select shapes to color, align, space, group, number as steps or **Lock** them. Locked ones stay as they are until
  unlocked. **Tidy up** arranges the drawing.
- Shapes have a fill color, a border color and a text color, and connectors a line color and a text color. The border
  follows the fill color until you choose another.
- Besides the named colors, which adapt to the light and dark themes, you can pick a custom color, type it as
  `#rrggbb`, or reuse one already on the canvas. A custom color looks the same in both themes, and words on a custom
  fill are black or white, whichever reads better, unless you set a text color. Sketchboards offer custom colors too.
- A table has columns with types, keys and defaults, and unique constraints, indexes and checks, edited with **Edit
  columns**.
- A shape can be **Linked to** another diagram of the same owner, and in a project to a work item or a service. Opening a linked diagram keeps
  a trail back, so an overview can lead into its details.

| Keys                                | Does                                          |
|-------------------------------------|-----------------------------------------------|
| Ctrl/Cmd + A, C, V, D               | Select all, copy, paste, duplicate            |
| Ctrl/Cmd + G, Shift + Ctrl/Cmd + G  | Group, ungroup                                |
| Ctrl/Cmd + Z, Ctrl/Cmd + Y          | Undo, redo                                    |
| Arrows, with Shift                  | Move by a grid step, or by one                |
| Page Up, Page Down                  | Select the next or previous shape             |
| Enter, Delete                       | Edit the text, delete                         |
| K                                   | Laser pointer                                 |

#### The diagram canvas

These help when working on or talking through a project's diagram:

- **Full screen** gives the diagram the whole window, with its toolbar, panels and save status. Press the button again to
  leave, or Escape once nothing is selected and no tool or menu is open.
- **Laser pointer** (K) draws a red trail that fades. Others see it in your color, and nothing is saved. Viewers can use
  it too.
- **Canvas background**, the palette button, sets the color under the diagram and the grid's style (none, dots or lines)
  and color. They are saved with the diagram, so everyone sees the same, and changes show at once. They aren't undone
  with Undo. The background is used in exports without a transparent background, and in shared and embedded diagrams. The
  grid is only shown while editing.

#### History, versions and sign-off

**History** records each change with who made it, and lets you view or restore how the diagram was. **Publish version**
keeps the drawing as it is now, with an optional note. A version never changes. From **Versions** you can restore one,
or **Compare** two, or a version with the current drawing.

A published version can be signed off. Anyone who can change the diagram asks people who can open the project, up to 20,
and chooses whether all of them or at least a number must approve. Each **Approves** or **Requests changes**, which needs
a comment, and a request for changes holds the version back. Viewers can be asked too. Only an admin can remove someone
who has decided. Sign-off is free.

Comment on the whole diagram, a shape or a connector, reply, react and resolve threads. Viewers read comments but can't
add them. **Watch** a diagram to be notified of its comments and published versions.

#### Importing and exporting diagrams

- **Import SQL** reads a PostgreSQL, MySQL or SQL Server schema of up to 2 MB into tables and connectors, for the tables
  you choose. **Add from SQL** brings an existing diagram up to date after showing what would change, and removes
  nothing. The script isn't stored.
- **Export to SQL** writes PostgreSQL or MySQL statements from the table shapes, and lists what it left out.
- **Import Mermaid** reads a `flowchart`, `graph`, `erDiagram`, `classDiagram` or `stateDiagram`, and lists the lines it
  left out. Classes become tables of their members, with how many of each end written on the connector. States keep their
  composite states, start (●) and end (◉). Sequence diagrams can't be imported. **Add from Mermaid**
  adds to an existing diagram. The text isn't stored. Diagrams aren't exported as Mermaid.
- **Import draw.io** reads a `.drawio` file (diagrams.net) of up to 5 MB and 50 pages, compressed or not, and the
  XML that draw.io exports. Each page you choose becomes a diagram of its own, keeping where shapes are, their size,
  text, fill, border and text colors, and connectors with their colors, bends and arrowheads. draw.io's usual white and
  black follow the theme. Containers become boundaries or swimlanes,
  tables and classes become tables, C4 shapes stay C4 shapes, and icons such as AWS and Azure ones become the nearest
  shape. Before importing, each page lists what is left out or simplified: pictures, links, hidden layers, rotation,
  connectors without a shape at both ends, other shapes, which become rectangles, and other arrowheads, which
  become plain arrows. Custom data of shapes is not
  kept. It can't add to an existing diagram, read `.drawio.svg` or `.drawio.png`, or export to draw.io. The file isn't
  stored.
- Export a drawing as **PNG**, **SVG** or **PDF**, with or without its background, or as **JSON** to **Import JSON** into
  any project.

#### Sharing diagrams

- **Copy wiki block** gives a line that shows a published version in a wiki page. The page keeps that version as the
  diagram changes.
- Attach a diagram to a work item from the item. A shape linked to a work item shows the diagram there too.
- **Public link** (premium), where the instance has turned it on, lets anyone with the link view a published version
  without signing in: the one you choose, or whichever was published last. Links from shapes aren't shown. Only project
  admins can make, replace or stop a link, and moving the diagram ends it. An app admin can lock a diagram's public sharing.
- **Clone** copies a diagram, for its owner or another you can draw for. A copy made somewhere else has no labels and no
  links on its shapes. **Move** gives one to another owner, with its versions and history, which removes the links on its
  shapes, its public link and its work item attachments.
- A wiki page can show the diagrams of the wiki's owner, and of the teams and projects under it, to readers who can open
  them.

#### Diagram templates

Every owner has templates for a web architecture, a release pipeline, a data model and a C4 system context. An admin can
keep a diagram as the owner's own with **Save as template** (premium). Removing one is free, and leaves the
diagrams made from it.

#### Diagram limits

| What                                      | At most                  |
|-------------------------------------------|--------------------------|
| Diagrams of one owner                     | 200                      |
| Shapes, connectors in a diagram           | 500, 1,000               |
| Bends in a connector                      | 20                       |
| Characters in a name, a label             | 200, 2,000               |
| Published versions of a diagram           | 100                      |
| Size and pages of a draw.io file          | 5 MB, 50                 |
| People asked to approve a version         | 20                       |
| Templates one owner saves                 | 50                       |

## Admin Dashboard

![Admin dashboard with what needs attention above the headline numbers](img/admin-dashboard.png)

The Admin page leads with **Needs attention**, each line linking to the page where it can be dealt with:

- support tickets that aren't resolved
- failed deliveries, one line for each queue (those still pending don't count)
- email waiting to be sent while SMTP is off
- background jobs that are late, or whose latest run failed
- project and wiki owners at 80% or more of a storage limit

A check that fails is named, and the page only says nothing needs attention when every check worked.

Below are what is active now (the games, retros, Sprint Reviews and storyboards with someone connected, and the people in
them) and the numbers of registered users, organizations, teams, projects and active subscriptions, for the features that
are on. The page is read when it opens and when you choose **Refresh**.

### Statistics

![Statistics page with the users and access counts open](img/admin-statistics.png)

The **Statistics** page in the admin navigation holds every current count, in a section for each area: users and access,
organizations and teams, Planning Poker, Retrospectives, Sprint Reviews, Story Mapping, Projects and integrations. Users
and access starts open, and each other section reads its numbers the first time you open it.

- The counts are aggregate only. They hold no work item, wiki or personal content. Work items are counted by built-in
  type (custom types are only counted, never named).
- Totals are cached for a minute. The sessions and users active now are live, and a person is counted once per feature
  however many of its sessions they are in.
- Turned off features are left out.
- The numbers are read from `GET /api/admin/stats/{area}`, and the headline ones from `GET /api/admin/stats/overview`.
  `GET /api/admin/stats` is deprecated and will be removed in the next major version.

### Trends

The **Trends** page in the admin navigation charts the counts recorded each day over the last 30, 90 or 365 days:
sign-ups (registered users and guests), registered users active in the past day, 7 days and 30 days, and the new
organizations, teams, projects, work items, games, retros, Sprint Reviews, storyboards and wiki pages. Turned off
features, and guests when they are not allowed, are left out.

- Counts over time are recorded for each UTC day and kept indefinitely, so they don't shrink when records are deleted.
  They are read from `GET /api/admin/stats/trends`, which takes `from`, `to` and `metrics`. Today's counts are updated
  hourly and a last time at 23:55 UTC. A day's new count is of the records still there when they were counted, and a
  guest who registers the day they joined counts as both. A day the app wasn't running is missing. Days before this was added only have new record counts, marked as
  estimated because what had been deleted isn't in them. Active users are registered users, and are undercounted for
  30 days after upgrading from a version that didn't record activity. Activity is noted at most hourly, so someone
  only active just after midnight may be missed that day. No per user tracking is stored.
- Dashed lines and hollow points are estimates from before recording began (see above).
- A break in a line is a day nothing is known of. It is not zero.
- Each chart's **Show figures** lists the same numbers in a table, and hovering a day shows its numbers.
- Until at least two days in the range have counts, the page says there is not enough data yet.
- It is free, and only for instance admins.

### Maintenance

![Maintenance page showing what each cleanup would delete](img/admin-maintenance.png)

The **Maintenance** page in the admin navigation removes what hasn't been used in a long time. Each row shows what it
removes, the configured age with the date it reaches back to, how many records would be deleted now, and a **Delete**
button. You are asked to confirm, and then told how many were deleted. **Deleted records can't be recovered.**

- **Guest users** not active for `config.cleanup_guests_days_old` days. Everything they own, such as games, retros and
  storyboards, is deleted with them. Guests who own a subscription are kept.
- **Planning Poker games** not active for `config.cleanup_battles_days_old` days.
- **Retrospectives** not updated for `config.cleanup_retros_days_old` days.
- **Storyboards** not updated for `config.cleanup_storyboards_days_old` days.

Turned off features are left out. Nothing is cleaned up on a schedule. The same counts are at
`GET /api/maintenance/preview`, and the ages are described in the [configuration guide](CONFIGURATION.md).

### Public links

Instance admins find **Public links** in the admin menu: every wiki page, storyboard, roadmap, diagram and sketchboard that has a public link,
every [feedback portal](#feedback-portal) that is on, and each of those whose sharing is locked, with the organization,
department, team or user that owns it. Filter by type and by whether it is locked, and search by name. A feedback portal
is listed by its project's name, with its title, its address, whether it requires sign in and is moderated, and how many
posts it has. Opening its public link shows what anyone with the link sees. The page gives admins no other view of
private content.

![A locked feedback portal on the Public links page](img/public-links-feedback-portal.png)

**Lock** stops public sharing of an item without deleting it, and asks for a reason.

- While locked, no public link shows it, its images included, and no new link can be made. A locked wiki page, and the
  pages below it, are also left out of a public link to a page above it that covers subpages.
- Those who manage it see the lock and the reason where they share it, and are told in the app, and by email when the
  instance sends it and their address is verified: the admins of a wiki's or roadmap's owner (and for a Project, its
  own admins too), or a storyboard's owner, facilitators and team admins. They can contest it with a
  [support ticket](#support-tickets).
- The lock stays when the link is removed, and when the item is moved, including a wiki page sent to another wiki with
  **Send to**. A copy is a new item, and needs its own lock.
- **Unlock** allows sharing again. A link that was never removed works again; one that was removed stays gone until the
  owner shares the item again.
- While a feedback portal is locked, its public page is not found: no reading, posting or voting. Followers are sent no
  status emails, though unsubscribe links keep working, and those already waiting to be sent go out after it is
  unlocked. Status changes made while it is locked are not emailed. The project's admins are told, see the reason under
  **Feedback**, and can't turn the portal on until it is unlocked.
- A wiki page reached only through a link to a page above it isn't listed. Lock the listed page to stop the whole link,
  or lock the page alone with the API (`PUT /api/admin/public-links/wiki_page/{pageId}/lock`), its ID being the last part
  of its public address.

### Finding users, organizations and teams

The Users, Organizations and Teams admin pages can each be searched (at least 3 characters, ignoring case): users by
name or email, organizations and teams by name. The search, filters and page are kept in the address, so a view can be
bookmarked or shared.

- Users can be narrowed to disabled, unverified, or inactive for 30, 90, 180 or 365 days. Filtering never disables or
  deletes anyone. Activity is only accurate from when the server was upgraded to record it.
- Teams lists those outside any organization until **Include organization and department teams** is checked.

### Lost authenticator

A user who has lost their authenticator can ask an instance admin to remove their 2FA. **Verify who is asking first**, as
removing it takes away a protection of their account. On the user's admin page choose **Remove 2FA/MFA**, which shows
only when they have it on, and confirm.

- All of their sessions end. Their password and passkeys are kept.
- They are emailed that an admin removed it, with advice to set it up again and to contact support if they weren't
  expecting it.
- Admins can't remove their own this way. They turn it off on their Security tab with their password and a code.
- Through the API this is `DELETE /api/admin/users/{userId}/mfa`.

### Delivery

Some email, the deliveries of [outbound webhooks](#outbound-webhooks) and what is sent to other tools are queued and
tried again when they fail. **Admin → Delivery** shows what hasn't been sent, so that instance admins can see what is
stuck without querying the database. It is free, and has a tab for each queue:

- **Invites**: invites whose email failed to send, and those the upgrade that moved invite links to codes queued to
  have their link emailed again.
- **Other emails**: the emails below, when they failed to send. A sent one is removed, and any still unsent after 30
  days is removed too.
- **Notification emails**: work item and other notifications people chose to get by email, shown when
  `CONFIG_ITEM_EMAIL_NOTIFICATIONS` is on.
- **Feedback updates**: status changes emailed to the followers of a feedback portal post, shown when feedback portals
  are on.
- **Webhooks**: deliveries to the webhooks of projects, wikis and organizations, shown when
  `feature.project_outbound_webhooks` is on.
- **Integrations**: estimates to send to the tools that Planning Poker stories came from, and story images to copy from
  them, shown when Planning Poker is on. Project imports aren't listed.

Each tab counts what is pending and what failed, and lists the failed first with the recipient, type, attempts, last
attempt, error and when it was queued. An email has failed once its attempts are used up: 5, or for invites
`CONFIG_INVITE_RESEND_MAX_ATTEMPTS`. Email addresses, links and secrets are removed from error text, and messages are
never shown.

**Other emails** are written again when they are retried, so they say what is true then. They are removed without
being sent once they are no longer wanted:

| Email | Stops being retried when |
|---|---|
| Invite to a health check | it closes or its deadline passes, or the person leaves the team |
| Check-in reminder | the day ends in the team's time zone, or the person checks in or is no longer reminded |
| Team digest | the next digest is due, or the person is no longer sent it |
| Retrospective overview | the retro is deleted or reopened, or the person turns these emails off or loses access |
| Added to a project | the person is removed from the project |
| Support ticket replies and resolutions, and new tickets and replies to admins | the ticket is deleted, or for admins they are no longer one |
| Subscription active or deactivated | the subscription has changed again |
| Two-factor authentication removed or locked, passkey added or possibly copied, password or email changed, account deleted | the attempts are used up |

Emails of features that are turned off are neither listed nor retried.

Webhooks and Integrations show the project (or what else it belongs to), the host or tool it is sent to, the event or
kind, and the next attempt. Full addresses, payloads and what an endpoint answered with are never shown, only its HTTP
status. A delivery **On hold** is for a webhook that is turned off or an archived project, and waits for that to change.
A job that is **Running** can't be retried or discarded until it ends. A discarded delivery stays in its webhook's
delivery log as failed, and a discarded estimate can be sent again from its game.

- **Retry** starts the attempts over, and the email is sent the next time the sender runs. One tried moments ago first
  waits out its retry delay, which gives a send already under way time to finish.
- **Discard** stops trying to send it, after you confirm. The invite or notification itself is kept. One being sent at
  that moment may still arrive, so an email on its last attempt can show as failed while it is still going out.

No email is sent or queued while SMTP is off, which the page says. Email sent immediately and not listed above, such
as password reset links and magic links, isn't queued: it carries a link that expires, and can be asked for again.

### Storage

![Admin storage page](img/admin-storage.png)

The **Storage** page shows where the space taken by uploaded files goes, wherever the instance keeps their bytes. It
reads the recorded size of each file, never file names or contents.

- **Use by kind of file:** work item images, wiki images, wiki files, work item attachments, story attachments,
  imported game images, logos and avatars.
- **Largest owners:** organizations (with their departments, teams and projects), teams outside any organization, and
  users (their avatar and the files of their games and storyboards that have no team and are linked to no project), each
  broken down by kind and sortable by any column.
- **Use of limits:** images of each project (its work items and wiki together) and of each organization, department and
  team wiki against 100 MB, or 200 MB with a subscription (200 MB for all where the instance has no subscriptions), and
  attachments of each project against `CONFIG_PROJECT_ATTACHMENTS_MAX_MB`. Those at 80% or more are flagged. The same
  setting also caps each storyboard and other wiki, which aren't listed here.

### System

![Admin system page](img/admin-system.png)

The **System** page shows whether the instance is healthy without reading server logs or the database.

- **This instance:** the app version, whether the database answers and its migration version, the WebSocket bus driver,
  where new files are stored, and whether email (SMTP) is on.
- **Send test email:** sends an email to your own address only, at most 5 times in 10 minutes. If it fails, what the mail
  server answered is shown.
- **Background jobs:** each job with whether it is on (and if not, why), when it last started and finished, and its last
  error. The last error stays until another replaces it, so check its time. A job is marked **Late** when it hasn't
  started for three of its intervals, and at least 5 minutes, which also covers a run that is stuck.

If the runs can't be read, the page says so rather than showing every job as never run.

With several instances, a job's times and error are the latest from any of them, while the details above and whether a
job is on are those of the instance that answered. Error text is shortened, and secrets, addresses and email addresses
are removed from it. The same information is at `GET /api/admin/system`.

#### Configuration

![Admin system configuration](img/admin-system-configuration.png)

The **Configuration** section lists, read only, the feature flags, sign in methods and requirements, organization,
subscription and API settings, cleanup ages, storyboard history days and default locale, each by its name in the
[configuration guide](CONFIGURATION.md). Use it to see why something is missing without access to the environment.

A setting marked **Not in effect** is on, but something it depends on is missing or turned off. For example,
`feature.project_attachments` also needs files stored outside the database.

Passwords, keys, client secrets, tokens, addresses and cookie settings are never shown. Settings are changed where the
instance is configured, not here. The same information is at `GET /api/admin/config`.

### Subscriptions

![Admin team page showing a team covered by its organization](img/admin-team-subscription.png)

With subscriptions enabled, the admin pages of a user, organization, department and team list their subscriptions, with
status, type, expiry and a link to each. They are read only.

- A **user** page lists the subscriptions that user bought, not those of their teams or organizations.
- A **team** or **department** covered by its organization's subscription says so.
- The **Subscriptions** page can be filtered by type and by status: active (including those expiring), expiring within
  30 days, expired (turned on but past its expiry) and inactive (turned off). The filters are kept in the address.

## Languages

🌍 Thunderdome has made every effort to be an international tool, and help developers of all nationalities unite
together.

## Contributions

Thunderdome is released as open source software, the code is hosted on Github and licensed Apache 2.0.

_v3.6.3_
