<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="team-agreements"
  title="Definition of Ready, Done and Working Agreements"
  intro="Write down what a team expects of its work and of each other, once, so it doesn’t have to be argued every time."
  featureEnabled={true}
  cta={{
    title: 'Ready to agree on a few things?',
    text: 'Keep the working agreement where the team can see and revisit it.',
    label: 'Write your agreement',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: the review that waited', content: example }}
>
  {#snippet whatItIs()}
    <h3>Working agreement</h3>
    <p>
      How people work together. For example: "Reviews get a first response within a working day", "Cameras are optional",
      "We disagree in the meeting and back the decision after it".
    </p>
    <h3>Definition of Done</h3>
    <p>
      What must be true before any work counts as finished, so that "done" means one thing. For example: reviewed, tests
      pass, documented where users need it, released or ready to release.
    </p>
    <h3>Definition of Ready</h3>
    <p>
      What an item needs before the team plans it, such as a clear outcome, acceptance criteria, an estimate and no
      unanswered dependency. It helps
      <a href={guidePath('backlog-refinement')} class={linkClass}>refinement</a> know when to stop.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Write them when a team forms, when it changes a lot, or when the same friction keeps coming back. Everyone the
      agreement binds takes part, since rules handed down are rarely kept.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Collect frictions</strong>: what surprised or annoyed people lately?</li>
      <li><strong>Turn each into a behavior</strong> you could notice. "Communicate better" can't be checked.</li>
      <li><strong>Keep the few that matter</strong>. Ten is plenty.</li>
      <li><strong>Test each for consent:</strong> can everyone live with it?</li>
      <li><strong>Put it where the work happens</strong>, not in a forgotten folder.</li>
      <li>
        <strong>Revisit it</strong>, for example at a
        <a href={guidePath('retrospectives')} class={linkClass}>retrospective</a>: what did we break, and was the rule or
        the habit wrong?
      </li>
    </ol>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Fewer repeat arguments.</strong></li>
      <li><strong>Quality that doesn't depend on who did the work.</strong></li>
      <li><strong>New people learn the unwritten rules</strong> on their first day.</li>
      <li><strong>Raising a problem gets easier</strong>: point at the agreement, not at the person.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Start from today's reality and tighten as the team can meet it.</li>
      <li>Write short sentences in the team's own words.</li>
      <li>Remove what no longer helps.</li>
      <li>Treat a Definition of Ready as a prompt to talk, not a form to pass.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>A Definition of Ready used as a gate.</strong> Work is bounced back instead of clarified together, and
        the team splits into those who write and those who refuse.
      </li>
      <li><strong>Lists nobody reads.</strong> Forty criteria are ticked without looking.</li>
      <li><strong>Aspirations dressed as agreements</strong>, broken from the first day.</li>
      <li><strong>Copied from another team</strong>, with its problems rather than yours.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        Each team has a <strong>Working Agreement</strong>. Start from a starter set or from scratch. Changes are kept as
        versions, members are asked to acknowledge them, and reviews can be scheduled and prompted at retros.
      </li>
      {#if AppConfig.FeatureProject}
        <li>
          A project keeps a <strong>Definition of Done</strong> and a <strong>Definition of Ready</strong>. Their criteria
          appear on work items, and a rule can warn or block when they aren't met.
        </li>
      {/if}
    </ul>
    <p>Working agreements and definitions are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Changes in one team often wait three days for review. At a retrospective the team finds that nobody knows whose turn
    it is.
  </p>
  <GuideShot name="team_agreement" alt="A team's working agreement, grouped by category">
    A working agreement in Thunderdome.
  </GuideShot>
  <p>
    They add "Before starting something new, look for a waiting review", and to the Definition of Done, "Reviewed by
    someone who didn't write it". After two sprints they check the waiting time again and keep both.
  </p>
{/snippet}
