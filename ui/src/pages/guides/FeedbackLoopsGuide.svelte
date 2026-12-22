<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject && !!AppConfig.FeatureFeedbackPortal;
  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="customer-feedback-loops"
  title="Customer Feedback Loops"
  intro="Collecting ideas is the easy part. The loop closes when the people who sent them hear what happened."
  {featureEnabled}
  cta={{
    title: 'Ready to hear from your users?',
    text: 'Give them a page to suggest and vote, and tell them when it ships.',
    label: 'Open a portal',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: the export everyone asked for', content: example }}
>
  {#snippet whatItIs()}
    <p>
      A feedback loop takes what users say, turns some of it into work, and reports back. It has five steps:
      <strong>collect</strong>, <strong>vote</strong>, <strong>triage</strong>, <strong>build</strong> and
      <strong>tell</strong>.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Open one when you have users you don't talk to every day, and when someone can commit to answering. That owner is
      often a product manager, with support and the team helping.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Collect in one place</strong>, including what arrives by email and in calls.</li>
      <li><strong>Let people vote</strong>, so duplicates gather instead of multiplying.</li>
      <li><strong>Triage on a rhythm:</strong> merge, ask what problem lies behind the request, set a status.</li>
      <li><strong>Moderate:</strong> remove spam and abuse, and keep private details off public pages.</li>
      <li><strong>Choose what to build</strong> and link it to the requests.</li>
      <li><strong>Tell people</strong> when it is planned, shipped or declined.</li>
    </ol>
    <h3>Saying no</h3>
    <p>
      Decline clearly, thank the person and give the reason. "Not this year, because we are focusing on reliability" is
      better than an open post that ages for three.
    </p>
    <h3>Votes and strategy</h3>
    <p>
      Votes show demand among those who voted. Weigh them with where the product is heading, who is asking and what it
      costs, using the same <a href={guidePath('prioritization')} class={linkClass}>method</a> as other work.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>You learn what hurts</strong> in the users' own words.</li>
      <li><strong>People who are answered keep telling you.</strong></li>
      <li><strong>Fewer repeated requests</strong> reach support.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Answer new posts within days, even with just "we've seen it".</li>
      <li>Ask for the problem, not the solution.</li>
      <li>Keep statuses honest and few.</li>
      <li>Look for those who never post: watch behavior and ask directly.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>A portal nobody answers.</strong> It shows every visitor that feedback goes nowhere. Better none at all.
      </li>
      <li>
        <strong>Building only what is loudest.</strong> A vocal few can pull a product away from most of its users.
      </li>
      <li><strong>Promising in replies</strong> what planning hasn't decided.</li>
      <li><strong>Never closing anything.</strong></li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        A project admin turns on the <strong>feedback portal</strong>: a public page where people post ideas and vote,
        with categories and, if you choose, moderation or sign in.
      </li>
      <li>Admins approve, close, merge and delete posts, and turn them into or link them to work items.</li>
      <li>Someone who leaves an email address is told when the status of their idea changes.</li>
    </ul>
    <p>The feedback portal {planNote ? `is an extra${planNote}` : 'is included'}.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Three customers email asking for a spreadsheet export, and others ask for "reports". The team merges them into one
    idea, which gathers votes.
  </p>
  <GuideShot name="feedback_loop_guide" alt="A public feedback portal with ideas and their votes">
    A feedback portal in Thunderdome.
  </GuideShot>
  <p>
    Asking shows that most want to share figures with their accountant. A monthly email does that better than an export,
    so the team builds it and tells everyone who voted.
  </p>
{/snippet}
