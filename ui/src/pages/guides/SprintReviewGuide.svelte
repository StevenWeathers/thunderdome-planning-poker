<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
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
    text: 'Show what was done, and put what you hear straight into the backlog.',
    label: 'Track work with Projects',
    href: appRoutes.projects,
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
      make of it. It is free, and works with or without a Project.
    </p>
    <ol>
      <li>
        <strong>Create the review</strong> from the Sprint Reviews page, picking the sprint so its finished items are
        copied in, or typing, picking or importing items.
      </li>
      <li>
        <strong>Share the link</strong> before the meeting. Stakeholders can join, as guests where the instance allows
        them, and leave feedback early.
      </li>
      <li>
        <strong>Run it</strong> by presenting one item at a time, with a presenter and a time box if you like. Everyone
        follows along and comments, with their name shown, and can @mention others. Take notes as you go, and ask for
        feedback on the whole review after the last item.
      </li>
      <li>
        <strong>Follow up</strong> on feedback by turning it into an action item for the team, a work item, or a Jira
        issue.
      </li>
      <li>
        <strong>Complete it</strong> to keep a read-only summary, which registered attendees are emailed. It can also be
        published to a wiki.
      </li>
    </ol>
    <p>
      In a <strong>Project</strong>, the sprint's page shows its goal, progress and burndown, and completing the sprint
      on the Backlog page records what was committed and completed. The velocity report, releases and a roadmap help to
      look ahead.
    </p>
    {#if portalEnabled}
      <p>
        To hear from people who aren't in the meeting, a project can have a public feedback portal{planNote}, where
        anyone suggests ideas and votes, and an admin can make a work item from a post.
      </p>
    {/if}
    <p>
      Projects, sprint records, reports, releases, roadmaps and status updates are free. People need access to the project
      to open them, and inviting someone from outside the organization or team that owns it
      {planNote ? `is an extra${planNote}` : 'is possible'}.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    The sprint goal was "a returning customer can pay with a saved card". It was met, except that removing a saved card
    isn't built yet.
  </p>
  <GuideShot
    name="sprint_review_guide"
    alt="A completed sprint's page listing the work committed at the start and the work completed"
  >
    The completed sprint in Thunderdome.
  </GuideShot>
  <p>
    Trying it on a phone, someone from customer support asks what a customer sees when their saved card has expired. Nobody
    has an answer. It becomes a backlog item on the spot, above the reporting work, and removing a card goes into the next
    sprint because support expects to be asked for it.
  </p>
{/snippet}
