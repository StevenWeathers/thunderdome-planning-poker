<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="capacity-planning"
  title="Capacity Planning"
  intro="Plan with the time people really have, after holidays, time off and the work that never appears on the board."
  {featureEnabled}
  cta={{
    title: 'Ready to plan with real capacity?',
    text: 'Set what each person can give a sprint, and see who is over.',
    label: 'Plan capacity',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: a holiday fortnight', content: example }}
>
  {#snippet whatItIs()}
    <p>
      <strong>Capacity</strong> is how much a team can take on in a period that is still ahead.
      <strong>Velocity</strong> is how much it finished in periods behind it. Velocity says what a normal sprint holds;
      capacity says how normal the next one is.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Do it before <a href={guidePath('sprint-planning')} class={linkClass}>Sprint Planning</a>, and further ahead around
      holidays and launches. Each person knows their own availability; leads know the commitments across projects.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>List who is on the team</strong> for the period.</li>
      <li><strong>Take out holidays and time off.</strong></li>
      <li><strong>Take out other work:</strong> support, on call, meetings, other projects.</li>
      <li><strong>Compare with velocity.</strong> Scale the usual amount by the share of time available.</li>
      <li><strong>Leave slack</strong> for the unplanned.</li>
      <li><strong>Check per person</strong>, so one isn't overloaded while the total looks fine.</li>
    </ol>
    <h3>Across projects</h3>
    <p>
      Someone split between two projects doesn't give each a full share, and switching costs time too. Add up what every
      project expects of a team before promising any of it.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Plans that survive contact with the calendar.</strong></li>
      <li><strong>Overload shows before it happens.</strong></li>
      <li><strong>Priorities are compared</strong> across projects, not decided by who asked first.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Keep it rough. Half days are precise enough.</li>
      <li>Record time off when it is agreed, not the week before.</li>
      <li>Check afterwards what took the time you didn't plan for.</li>
      <li>Never use capacity figures to judge a person.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Planning to 100 percent.</strong> Any surprise breaks the plan, and nobody has time to help or improve.
      </li>
      <li>
        <strong>Treating people as interchangeable.</strong> Ten free days from someone without the skill don't move the
        work that needs it.
      </li>
      <li><strong>Forgetting the invisible work</strong> of support, reviews and onboarding.</li>
      <li><strong>Using velocity alone</strong> when half the team is away.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        A sprint's page has <strong>Capacity</strong>: each person's points or hours, days off and allocation, with a
        warning for anyone over, beside recent velocity. This is free.
      </li>
      <li>
        A team's <strong>Availability</strong> page holds working days, focus, time off and holidays, which sprint
        capacity takes into account. Changing them {planNote ? `is an extra${planNote}` : 'is included'}.
      </li>
      <li>
        <strong>Workload</strong> shows the work planned across a team's, department's or organization's projects. It
        {planNote ? `is an extra${planNote}` : 'is included'}.
      </li>
    </ul>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team of five usually finishes 30 points. Next sprint has a public holiday, and one person is away for half of it.
    That is 45 working days less 5 and 4.5, about 79% of normal.
  </p>
  <GuideShot name="team_availability" alt="A team's availability with working days, time off and holidays">
    A team's availability in Thunderdome.
  </GuideShot>
  <p>
    They plan about 23 points, and give the absent person's support duty to someone before the sprint starts rather than
    during it.
  </p>
{/snippet}
