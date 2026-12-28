<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureSprintReview;
  const projectsEnabled = !!AppConfig.FeatureProject;
  const wikiEnabled = !!AppConfig.FeatureWiki;
  const retroEnabled = !!AppConfig.FeatureRetro;
  const portalEnabled = !!AppConfig.FeatureFeedbackPortal;
  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
</script>

<GuideLayout
  slug="sprint-review"
  title="Sprint Review"
  intro="The team and the people it builds for look at what is now real, and decide together what should come next."
  {featureEnabled}
  cta={{
    title: 'Ready for your next review?',
    text: 'Show what was done, and keep what you hear, and what you will do about it.',
    label: 'Run a Sprint Review',
    href: appRoutes.sprintReviews,
  }}
  example={{ title: 'A worked example: feedback that changes the backlog', content: example }}
>
  {#snippet whatItIs()}
    <p>
      The Sprint Review is a working session near the end of a sprint. The team and its stakeholders
      <strong>inspect the increment</strong>, meaning the product as it now is with the finished work in it, and discuss
      what that means for what to do next.
    </p>
    <p>
      A demonstration is usually part of it, but not the point of it. A review that ends without anyone learning
      something, or the backlog changing at all, was only a show.
    </p>
    <h3>How it differs from a retrospective</h3>
    <ul>
      <li>
        <strong>The review is about the product:</strong> what was built, whether it is right, and what to build next.
        Stakeholders are there.
      </li>
      <li>
        <strong>The retrospective is about the team:</strong> how it worked and what to change. It is usually just the
        team, so people can speak freely.
      </li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Hold it at the end of each sprint, before the retrospective. The Scrum Guide allows at most four hours for a one
      month sprint; an hour is common for two weeks. Teams without sprints can hold one on a regular date.
    </p>
    <p>
      Bring the whole team, the product owner and stakeholders who use, pay for, support or depend on the product. A few
      people with real opinions are worth more than a large silent audience.
    </p>
  {/snippet}

  {#snippet process()}
    <p>An agenda that works for an hour:</p>
    <ol>
      <li><strong>Recall the sprint goal</strong> and say whether it was met. (5 minutes)</li>
      <li><strong>Say what was and wasn't finished</strong>, without apology or spin. (5 minutes)</li>
      <li>
        <strong>Use the product.</strong> Show working software, or better, let stakeholders try it. (20 minutes)
      </li>
      <li><strong>Discuss.</strong> Ask what surprised them, what is missing and what has changed. (20 minutes)</li>
      <li><strong>Look ahead</strong> at the backlog, dates and risks, and adjust together. (10 minutes)</li>
    </ol>
    <h3>Gathering feedback into the backlog</h3>
    <p>
      Write feedback down as it is said, with who said it. Turn what deserves it into backlog items there and then, in
      their words, and let the product owner order them afterwards. Say what won't be done too, so people don't wait for
      it.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Wrong turns are caught early</strong>, after one sprint instead of after a release.</li>
      <li><strong>The backlog stays honest</strong>, ordered by what people have now seen and said.</li>
      <li><strong>Stakeholders trust what they can touch</strong> more than a status report.</li>
      <li><strong>The team sees its work land</strong>, and hears why it matters.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Show only work that meets your definition of done.</li>
      <li>Let different team members show their own work.</li>
      <li>Ask specific questions. "Would you use this on your phone?" gets more than "Any feedback?".</li>
      <li>Record a short summary for those who couldn't come.</li>
      <li>Release whenever the work is ready. The review needn't come first.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Slideware.</strong> Slides and screenshots hide what only using the product reveals, and invite polite
        nodding.
      </li>
      <li>
        <strong>Treating it as an approval gate.</strong> If work waits for a sign-off at the review, releases slow down
        and the team presents to pass instead of to learn.
      </li>
      <li>
        <strong>No stakeholders.</strong> A team reviewing its own work to itself learns little. Invite them early, and
        show them what their last feedback changed.
      </li>
      <li><strong>Demonstrating unfinished work as done.</strong> It creates promises nobody planned for.</li>
      <li><strong>Turning it into a retrospective</strong> while the guests sit and wait.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>
      A <strong>Sprint Review</strong> session is a live page for showing what was finished and collecting what people
      make of it. It is free{projectsEnabled ? ', and works with or without a Project' : ''}.
    </p>

    <h3>Set it up</h3>
    <ul>
      <li>
        <strong>Create the review</strong> from the Sprint Reviews page or a team's. Any team member who isn't a viewer
        can, and becomes its facilitator.
      </li>
      <li>
        <strong>Add what was finished</strong> by typing titles, one a line.
        {#if projectsEnabled}
          You can also pick work items from projects you can open, or choose a sprint of a project you can add to, which copies in its finished items:
          those done so far in a running sprint, or done when it was completed. Work closed without being delivered is
          left out.
        {/if}
        Each item is a copy, so the review stays a record of what was shown. A review holds up to 200.
      </li>
      <li>
        <strong>Import</strong> into the review, as a facilitator who isn't a guest, from CSV and Jira XML files where
        the instance allows them, or from Jira, GitHub, GitLab, Linear and Forgejo or Gitea through your connections.
        Items are copied once, not kept in sync, with a link back that everyone in the review can see.
      </li>
    </ul>

    <h3>Invite people</h3>
    <ul>
      <li>
        <strong>Share the link</strong> before the meeting. People can leave feedback from the moment the review is
        created, and stakeholders can join as guests where the instance allows them.
      </li>
      <li>
        <strong>Codes are optional.</strong> A join code keeps out anyone who doesn't have it, and a facilitator code
        lets someone make themselves a facilitator.
      </li>
      <li>
        <strong>Everyone in the review</strong> sees each item's key, title, type and description.
        {#if projectsEnabled}
          Only those with access to the project get a link to the work item, and its comments and attachments are never
          shown.
        {/if}
        Team viewers can leave feedback, and nothing else.
      </li>
    </ul>

    <h3>Run it</h3>
    <ul>
      <li>
        <strong>Facilitators order the items</strong> with their arrows, then present one at a time. Everyone follows
        along, and can still open and comment on the others.
      </li>
      <li>
        <strong>They can give an item</strong> a presenter, someone who joined or a typed name, and a time box. The timer
        never moves on by itself.
      </li>
      <li>
        <strong>When an item is done with,</strong> choose Mark as presented. It is marked shown, and everyone following
        moves to the next item not yet shown, or to the feedback on the whole review when none is left. Choosing Skipped
        moves on the same way, and either stops the item's timer. Presenting an item doesn't mark it shown by itself.
      </li>
      <li>
        <strong>They can also mark</strong> an item shown or skipped without presenting it, and add and remove items as they
        go{projectsEnabled ? ', including those of the sprint finished since it was copied' : ''}.
      </li>
      <li>
        <strong>Collect feedback</strong> on an item, or on the review as a whole, which comes after the items. It shows
        right away with the person's name, takes replies and reactions, and can @mention others. Anyone writing
        a comment isn't moved when the facilitator moves on: they choose the item marked Presenting now when they are
        ready. What is typed stays with its item as long as the page stays open.
      </li>
      <li><strong>Take notes</strong> that everyone can read and facilitators write.</li>
    </ul>

    <h3>Follow up and wrap up</h3>
    <ul>
      <li>
        <strong>Follow up</strong> on a piece of feedback, as a facilitator, with an action item that has people to do it
        and a due date.
        {#if retroEnabled}
          In a team's review it joins the team's action items.
        {/if}
        {#if projectsEnabled}
          It can also become a work item in a project you are a member of.
        {/if}
        Or make a Jira issue of it through your connection.
      </li>
      <li>
        <strong>A facilitator completes the review</strong> to keep a read-only summary: what was shown and skipped, who presented, the
        feedback and what was made of it, who attended and the notes. Anything not marked counts as skipped, including an item
        still being presented. Registered attendees are emailed it unless they turned that off, and a facilitator can reopen the review. Follow-ups can still be made.
      </li>
      <li>
        <strong>A facilitator can publish it</strong>
        {wikiEnabled ? "to the team's wiki, or " : ''}to Confluence or a GitLab wiki through their connection. The page is a
        copy, and names who gave each piece of feedback.
      </li>
    </ul>

    {#if AppConfig.SubscriptionsEnabled}
      <h3>What needs a paid plan</h3>
      <p>
        Importing through a connection, making Jira issues, and publishing to Confluence or a GitLab wiki need a paid
        plan. The rest of a Sprint Review is free, including importing from files.
      </p>
    {/if}

    {#if projectsEnabled}
      <h3>With a Project</h3>
      <p>
        The sprint's page shows its goal, progress and burndown, and completing the sprint on the Backlog page records
        what was committed and completed. The velocity report, releases and a roadmap help to look ahead.
      </p>
      {#if portalEnabled}
        <p>
          To hear from people who aren't in the meeting, a project can have a public feedback portal{planNote}, where
          anyone suggests ideas and votes, and an admin can make a work item from a post.
        </p>
      {/if}
      <p>
        Projects, sprint records, reports, releases, roadmaps and status updates are free. People need access to the
        project to open them, and inviting someone from outside the organization or team that owns it
        {planNote ? `is an extra${planNote}` : 'is possible'}.
      </p>
    {/if}
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    The sprint goal was "a returning customer can pay with a saved card". It was met, except that removing a saved card
    isn't built yet.
  </p>
  <p>
    Avery creates the review
    {projectsEnabled ? 'from Sprint 24, which copies in its four finished items,' : 'and types in the four finished items,'}
    and shares the link. In the meeting each is presented by the person who built it, and Avery marks it as presented to move on. While Sam shows paying with a
    saved card, Riley from customer support tries it on a phone and asks what a customer sees when their card has
    expired. Nobody has an answer.
  </p>
  <GuideShot
    name="sprint_review_guide"
    alt="A Sprint Review presenting one of its items, with the presenter, the time left and the feedback on it"
  >
    An item being presented, with what people say of it.
  </GuideShot>
  <p>
    Avery follows up on the question there and then, with an action item for Sam to agree with support what the customer
    should see{projectsEnabled ? ' and a work item on the backlog' : ''}.
  </p>
  <GuideShot
    name="sprint_review_guide_follow_ups"
    alt="Feedback in a Sprint Review followed up, with the action items it became listed beside it"
  >
    Feedback turned into something to do.
  </GuideShot>
  <p>
    After the last item Riley adds, on the review as a whole, that support expects to be asked for removing a saved card,
    so it goes into the next sprint. Completing the review keeps a record for those who couldn't come.
  </p>
  <GuideShot
    name="sprint_review_guide_summary"
    alt="A completed Sprint Review listing its attendees, its items, the feedback and the action items"
  >
    The summary of the completed review.
  </GuideShot>
{/snippet}
