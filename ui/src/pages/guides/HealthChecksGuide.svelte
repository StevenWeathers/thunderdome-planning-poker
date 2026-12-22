<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureHealthCheck;
  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="team-health-checks"
  title="Team Health Checks"
  intro="Ask how it is going, make it safe to answer honestly, and then change something."
  {featureEnabled}
  cta={{
    title: 'Ready to ask your team?',
    text: 'Send a short check, see the answers together without names.',
    label: 'Run a health check',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: one red area', content: example }}
>
  {#snippet whatItIs()}
    <p>
      A <strong>health check</strong> is a short, repeated survey of how a team experiences its work: delivery, clarity,
      support, fun. Each area says what good and bad look like, and people rate it and its direction. Spotify's squad
      health check popularized the idea.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Every one to three months, often enough to see movement and rarely enough to act in between. The team answers; a
      facilitator it trusts runs the discussion.
    </p>
    <h3>Choosing questions</h3>
    <p>
      Keep six to twelve areas the team can influence, and keep them stable so that changes mean something. Describe both
      ends in plain words.
    </p>
    <h3>Anonymity and safety</h3>
    <p>
      Promise who sees what and keep the promise. Never work out who gave the red rating. In a tiny team anonymity is
      thin, so say so.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Explain the purpose:</strong> to help the team, not to grade it.</li>
      <li><strong>Answer individually</strong> before any discussion.</li>
      <li><strong>Look at the spread</strong>, not only the average. A split team matters.</li>
      <li><strong>Discuss one or two areas.</strong></li>
      <li>
        <strong>Agree an action</strong> with an owner, perhaps at the
        <a href={guidePath('retrospectives')} class={linkClass}>retrospective</a>.
      </li>
      <li><strong>Compare with last time</strong> and say what was done.</li>
    </ol>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Slow decline shows</strong> before someone leaves.</li>
      <li><strong>Quiet people are heard.</strong></li>
      <li><strong>Problems outside the team</strong> get evidence behind them.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Share results with the team first.</li>
      <li>Celebrate what is green.</li>
      <li>Watch trends over several checks.</li>
      <li>Admit what the team cannot change, and take it to who can.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Comparing teams.</strong> Answers become a scoreboard, and green stops meaning anything.
      </li>
      <li><strong>Surveys with no follow-up.</strong> People answer once, then stop believing.</li>
      <li><strong>Changing the questions every time.</strong></li>
      <li><strong>Debating whether a rating is right.</strong> It is how someone experiences it.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        Create a health check on a team's <em>Health Checks</em> page from a template, with a deadline, and email the team
        a link.
      </li>
      <li>Each person rates every area Good, Some concerns or Needs work, gives a trend and may comment.</li>
      <li>Results appear after the deadline, without names, and only when at least three people responded.</li>
      <li>Organizations and teams can keep their own templates.</li>
    </ul>
    <p>Health checks {planNote ? `are an extra${planNote}` : 'are included'}.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>Six people answer. Most areas are green, but "Support" is mostly red and getting worse.</p>
  <GuideShot name="health_check" alt="Results of a health check with ratings and trends for each area">
    Health check results in Thunderdome.
  </GuideShot>
  <p>
    Comments mention waiting days for another team's answers. The team can't fix that alone, so its lead takes the
    examples to that team, and the next check asks the same question.
  </p>
{/snippet}
