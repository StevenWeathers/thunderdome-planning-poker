<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
</script>

<GuideLayout
  slug="sprint-planning"
  title="Sprint Planning"
  intro="A sprint starts with three answers: why it is worth doing, what the team will take on, and how it means to get it done."
  {featureEnabled}
  cta={{
    title: 'Ready to plan a sprint?',
    text: 'Keep the backlog, the sprint and the team’s capacity in one place.',
    label: 'Plan with Projects',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: a short week for two people', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Sprint Planning is the meeting that opens a sprint. The team agrees on a <strong>sprint goal</strong>, selects the
      work from the top of the backlog that serves it, and makes a first plan for doing it.
    </p>
    <h3>Why, what and how</h3>
    <ul>
      <li>
        <strong>Why:</strong> one sentence a user or stakeholder would understand, such as "returning customers can pay
        with a saved card". It tells the team what to protect when something has to give.
      </li>
      <li><strong>What:</strong> the items that will meet the goal, plus whatever else truly has to be done.</li>
      <li>
        <strong>How:</strong> enough of a plan to start, often by breaking the first items into tasks of a day or less.
        The rest can be worked out later.
      </li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Hold it on the first day of each sprint. The Scrum Guide allows at most eight hours for a one month sprint, and
      shorter sprints usually need less. A couple of hours is common for two weeks.
    </p>
    <p>
      The whole team attends. The product owner brings the priorities and explains the value, the developers decide how
      much they can take on, and a facilitator keeps time. Invite someone else when the team needs what they know.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li>
        <strong>Look at capacity.</strong> Who is here, and for how much of the sprint? Take out holidays, time off,
        meetings and support duty.
      </li>
      <li><strong>Look at velocity</strong>, what the team finished in recent sprints, as a guide to what fits.</li>
      <li><strong>Draft the sprint goal</strong> from what the product owner says matters most.</li>
      <li><strong>Pull work from the top of the backlog</strong> until the team is comfortably full.</li>
      <li><strong>Plan the first few days</strong>, and note dependencies and risks.</li>
      <li><strong>Confirm the goal.</strong> Ask whether the team believes it can meet it. If not, take something out.</li>
    </ol>
    <h3>Capacity and velocity</h3>
    <p>
      <strong>Velocity</strong> looks backwards: the points finished per sprint, best averaged over several.
      <strong>Capacity</strong> looks forwards: the time people actually have this time. A team that usually finishes 30
      points and has a fifth of its people away should plan nearer 24.
    </p>
    <h3>Definition of Ready</h3>
    <p>
      A <strong>Definition of Ready</strong> is a team's short list of what an item needs before it is planned, such as a
      clear outcome, acceptance criteria, an estimate and no unanswered dependency. It isn't part of Scrum itself. Use it
      to start conversations, not to turn work away at the door. Getting items there is the job of
      <a href={guidePath('backlog-refinement')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
        backlog refinement</a
      >.
    </p>
    <h3>How Kanban teams differ</h3>
    <p>
      Kanban has no sprints, so there is no batch to plan. Work is pulled when someone is free, and
      <strong>work in progress limits</strong> do what capacity planning does: stop more starting than can finish. Teams
      still meet to order what comes next, often when the queue runs low, and forecast from throughput and cycle time.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>A shared goal</strong> lets people choose well on their own for the rest of the sprint.</li>
      <li><strong>A realistic load</strong> means commitments are usually kept, and trust follows.</li>
      <li><strong>Risks appear early</strong>, while there is still time to reorder or ask for help.</li>
      <li><strong>Everyone knows where to start</strong> the next morning.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Refine before planning, so the meeting is about choosing and not about discovering.</li>
      <li>Leave room for the unexpected. Plan below the best sprint you have had.</li>
      <li>Let the people doing the work say how much they can take.</li>
      <li>Carry one or two improvements from the last retrospective into the sprint.</li>
      <li>Write the goal where the team will see it every day.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Filling to 100 percent.</strong> With no slack, the first surprise breaks the plan, and reviews and helping
        each other stop happening.
      </li>
      <li>
        <strong>No sprint goal.</strong> A list of unrelated tickets gives no way to decide what to drop.
      </li>
      <li>
        <strong>Unrefined items.</strong> Work nobody understands takes the meeting over and then grows during the sprint.
      </li>
      <li><strong>Treating velocity as a target.</strong> Points rise, and the work doesn't.</li>
      <li><strong>Someone else deciding the load.</strong> A plan handed to the team isn't a commitment by it.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>Sprints belong to a <strong>Project</strong>, and are planned on its <strong>Backlog</strong> page.</p>
    <ol>
      <li>
        <strong>Create the sprint</strong> and give it a goal. Drag items from the backlog into it, or use
        <em>Move to</em>.
      </li>
      <li>
        <strong>Set capacity</strong> on the sprint's page: each person's points or hours, days off and allocation. It
        shows who is planned over, and the average points finished by the project's latest completed sprints.
      </li>
      {#if AppConfig.FeaturePoker}
        <li>
          <strong>Estimate what needs it.</strong> <em>Create Planning Poker game</em> takes items into a game, and the
          final points are saved back on them.
        </li>
      {/if}
      <li>
        <strong>Check readiness.</strong> Project admins can write a definition of ready, and have it warn or block when
        an item that doesn't meet it is planned into a sprint.
      </li>
      <li><strong>Start the sprint.</strong> Its items appear on the board, with the goal and days left.</li>
    </ol>
    <p>
      Kanban teams can create a project with sprints turned off and set work in progress limits on its board.
    </p>
    <p>
      Projects, sprints, capacity and definitions of ready are free. Recording time off and holidays, which capacity then
      takes into account, {planNote ? `is an extra${planNote}` : 'is included'}.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team wants returning customers to pay with a saved card. It has finished about 30 points in each recent sprint, but
    two of its five developers are away for part of the next one.
  </p>
  <GuideShot
    name="sprint_planning_guide"
    alt="A sprint's page with its goal and the capacity of each person against the work planned for them"
  >
    The sprint's goal and capacity in Thunderdome.
  </GuideShot>
  <p>
    The goal is "a returning customer can pay with a saved card". The team takes the items that goal needs, and leaves a
    reporting tidy-up in the backlog. One person has more than they can do, so someone with room takes an item over
    before the sprint starts.
  </p>
{/snippet}
