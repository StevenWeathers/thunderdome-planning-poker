# Thunderdome

An agile collaboration app where teams estimate, reflect and plan together, live: Planning Poker games, retrospectives,
storyboards, check-ins and projects.

## Language

**Planning Poker game**:
A live Planning Poker session in which a team estimates **Stories**.
_Avoid_: Battle

**Storyboard**:
One board of the **Story Mapping** feature, on which a team lays out its stories.
_Avoid_: Story map

**Sprint Review**:
A live session in which a team shows finished items and stakeholders give feedback.
_Avoid_: Performance review, demo session

**Story**:
A piece of work estimated in a **Planning Poker game**.
_Avoid_: Plan

**User**:
A person using Thunderdome, registered or guest.
_Avoid_: Warrior

### Membership

**Disabled member**:
A member of an organization, department or team who keeps their membership and data, but gets no access from it.
Disabling at an organization covers its departments, teams and projects, and at a department its teams and
projects. Not the same as a disabled **User** account.
_Avoid_: Suspended, deactivated

**Active member**:
A member who is not a **Disabled member**.

### Live collaboration

**Claim**:
A **User**'s short-lived, exclusive hold on one thing in a live room, such as a retro card they are dragging, a group
they are renaming, or a storyboard story or project work item they are moving. Others can't change it until the claim
is released or lapses.
_Avoid_: Hold, lock, drag

### Comments

**Comment**:
A rich-text message a **User** writes on a retro item, retro action, storyboard story, check-in or project work item.
_Avoid_: Note, message

**Reply**:
A **Comment** on another top-level **Comment**. Replies are one level deep.
_Avoid_: Sub-comment, child comment

**Reaction**:
An emoji a **User** adds to a **Comment** or a **Shoutout**, at most once per emoji.

**Shoutout**:
Public praise from one **User** to others, shared with a team, department or organization. Distinct from a **Kudo**, a
daily check-in note that stays with its team.
_Avoid_: Praise post, recognition

**Private Feedback**:
A named note from one **User** to another, unprompted or answering a request. Only the two of them see it, unless the
sender also shares it with who the recipient reports to. Distinct
from the **Feedback Portal**, where the public posts about a product.
_Avoid_: Peer review, anonymous message

**Review cycle**:
A periodic review run by an organization, department or team, setting who reviews whom and by when. Its **HR
reviewers** are the people an organization admin names to read what is written in it.
**Project peer review** is one kind, run by a project admin among those on a project, with no HR reviewers.
_Avoid_: Campaign, appraisal round

**Company value**:
Something an organization values, listed by its admins, which a **Shoutout** can carry.

**1:1**:
The regular conversation between two people of an organization, readable only by those two.
_Avoid_: One-on-one meeting room, check-in

**Growth plan**:
The actions a person of an organization means to work on; theirs, and those of the people who lead them.
_Avoid_: Development goal, personal goal

**Competency**:
Something an organization expects of its people, described level by level; an organization role expects a level of it.
_Avoid_: Skill, user skill

**Personal goal**:
A person's own objective in an organization, seen by them, the people they report to and whom they share it with.
_Avoid_: Target, KPI

**Mention**:
A reference to a **User** inside a **Comment**, which notifies them.
_Avoid_: Tag, at

**Comment moderator**:
A **User** who may edit or delete someone else's **Comment**: a facilitator of the retro or storyboard, or an admin
of its team or project.
