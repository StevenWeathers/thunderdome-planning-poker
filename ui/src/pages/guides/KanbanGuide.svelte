<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="kanban"
  title="Kanban"
  intro="Make the work visible, limit how much of it is underway, and improve how steadily it flows to done."
  {featureEnabled}
  cta={{
    title: 'Ready to see your work flow?',
    text: 'A board with limits, card ages and the reports to go with them.',
    label: 'Start a Kanban project',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: a full column', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Kanban is a way of managing work as a <strong>flow</strong>. It starts with how you work today: draw it as a board,
      then change it a step at a time. It has no required roles, meetings or sprints.
    </p>
    <h3>Visualize, then pull</h3>
    <p>
      Each column is a step the work really goes through, and each card a piece of it. People
      <strong>pull</strong> the next card when they have room, instead of having work <strong>pushed</strong> at them as
      soon as someone asks for it.
    </p>
    <h3>Limit work in progress</h3>
    <p>
      A <strong>WIP limit</strong> is the most cards a column should hold. When a column is full, nothing new enters it,
      so people help finish what is there. Less underway at once means each piece waits less: for a steady flow, average
      cycle time is about the work in progress divided by the throughput (Little's Law).
    </p>
    <h3>Measure the flow</h3>
    <ul>
      <li><strong>Cycle time:</strong> how long a card takes from being started to being done.</li>
      <li><strong>Throughput:</strong> how many cards are finished in a week or other period.</li>
      <li><strong>Card age:</strong> how long an unfinished card has been underway.</li>
      <li>
        <strong>Cumulative flow:</strong> a chart of how many items were to do, in progress and done each day. A band that
        keeps widening is work piling up.
      </li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Kanban suits work that arrives at any time and varies in size, such as support, operations or maintenance, and
      teams that want to improve without reorganizing first.
    </p>
    <p>
      Everyone who does or orders the work shares the board. Someone needs to keep the queue of what comes next in order,
      and someone to notice when flow stalls, but neither has to be a new job.
    </p>
    <h3>Kanban or Scrum?</h3>
    <p>
      <a href={guidePath('scrum')} class={linkClass}>Scrum</a> gives a regular rhythm and a goal for each sprint, which
      helps when a team is building towards something. Kanban lets priorities change as soon as there is room, which helps
      when requests can't wait. See
      <a href={guidePath('choosing-a-way-of-working')} class={linkClass}>choosing a way of working</a>.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Map your steps</strong> as columns, including the waiting ones, such as "ready for review".</li>
      <li><strong>Agree what "done" means</strong> for leaving each column, and write it down.</li>
      <li><strong>Set WIP limits.</strong> Start near what you have now, then lower them bit by bit.</li>
      <li><strong>Pull from the right.</strong> Finish or unblock what is nearly done before starting anything.</li>
      <li><strong>Walk the board often</strong>, oldest cards first, and ask what each needs to move.</li>
      <li><strong>Review the flow</strong> every few weeks and change one thing.</li>
    </ol>
    <h3>Forecasting</h3>
    <p>
      Past throughput answers "when will these twenty items be done?" without estimating each one. A
      <strong>Monte Carlo</strong> forecast replays past days at random many times over, and gives a date with a
      confidence, such as 85 in 100. It holds only while the team and its work stay much the same.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Work finishes sooner</strong> when less of it is started.</li>
      <li><strong>Bottlenecks are visible</strong>, as the column that fills up.</li>
      <li><strong>Priorities stay flexible</strong>, since nothing is committed until it is pulled.</li>
      <li><strong>Forecasts rest on what happened</strong>, not on what was hoped.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Treat a full column as a reason to help, not a reason to raise the limit.</li>
      <li>Split large work, so cards move in days.</li>
      <li>Mark blocked cards and say what they wait for.</li>
      <li>Watch the age of cards underway: it warns while there is still time to act.</li>
      <li>Keep improvement regular with a <a href={guidePath('retrospectives')} class={linkClass}>retrospective</a>.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>A board with no limits.</strong> It shows the pile and does nothing about it. Everything gets started and
        little gets finished.
      </li>
      <li>
        <strong>Ignoring aging cards.</strong> The card that has sat for three weeks is the one most likely to surprise
        someone, and new work hides it.
      </li>
      <li><strong>Columns that don't match the work</strong>, so waiting is hidden inside "in progress".</li>
      <li><strong>Expedite everything.</strong> If every request jumps the queue, there is no queue.</li>
      <li><strong>Judging people by cycle time.</strong> Measures of flow are for improving the system.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ol>
      <li>
        <strong>Create a project</strong> and pick <em>Kanban</em>, which starts with every feature on except sprints.
      </li>
      <li>
        <strong>Choose the columns</strong> of the board, by category or one for each status, and add swimlanes by assignee
        or epic if they help.
      </li>
      <li>
        <strong>Set WIP limits</strong> (project admins). A column turns amber at its limit and red over it, and you can
        choose to block moves into a full column.
      </li>
      <li>
        <strong>Mark the commitment point</strong> with backlog statuses, which keep uncommitted work off the board.
      </li>
      <li>
        <strong>Watch card ages.</strong> A card in progress shows its age, and turns amber once it is older than 85% of
        recently delivered work took.
      </li>
      <li>
        <strong>Open Reports</strong> for throughput, cycle and lead time, a control chart, cumulative flow and a forecast
        of when work will be done.
      </li>
    </ol>
    <p>Projects, boards, WIP limits and reports are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team of five allows three cards in progress. The column is full when Riley finishes the work that was in review and
    has nothing underway.
  </p>
  <GuideShot name="kanban_guide" alt="A Kanban board with its in progress column at its work in progress limit">
    A board with a WIP limit in Thunderdome.
  </GuideShot>
  <p>
    Riley doesn't start a fourth card. Riley pairs with Sam, whose card is waiting on an awkward problem, and it moves
    that afternoon. Only then is there room to pull the next one.
  </p>
{/snippet}
