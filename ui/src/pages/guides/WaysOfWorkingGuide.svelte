<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';

  const ways = ['Scrum', 'Kanban', 'Shape Up'];
  // one row for each thing that differs, with what each way does in the order above
  const differences = [
    ['Cadence', 'Sprints of one month or less', 'Continuous flow', 'Six week cycles, then a short cooldown'],
    ['Commitment', 'A Sprint Goal', 'Limits on work in progress', 'A fixed time for a shaped bet, with flexible scope'],
    [
      'Roles',
      'Product Owner, Scrum Master, developers',
      'None required',
      'People who shape, people who bet, small teams who build',
    ],
    ['Planning', 'At the start of each sprint', 'Whenever there is room to pull', 'At a betting table between cycles'],
    ['Unfinished work', 'Returns to the backlog to be reordered', 'Stays on the board', 'Is not extended by default'],
  ];
</script>

<GuideLayout
  slug="choosing-a-way-of-working"
  title="Choosing a Way of Working"
  intro="Scrum, Kanban and Shape Up answer the same questions differently. Pick from the problems you have, then adjust."
  {featureEnabled}
  cta={{
    title: 'Ready to try one?',
    text: 'Start from Scrum, Kanban or Shape Up, and change what a project uses at any time.',
    label: 'Set up a project',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: a team that does both', content: example }}
>
  {#snippet whatItIs()}
    <p>
      A way of working is how a team decides what to do, how much to take on and when to look back.
      <a href={guidePath('scrum')} class={linkClass}>Scrum</a> works in sprints with a goal.
      <a href={guidePath('kanban')} class={linkClass}>Kanban</a> limits work in progress and lets it flow. <a href={guidePath('shape-up')} class={linkClass}>Shape Up</a>,
      described by Ryan Singer of Basecamp, shapes a problem first and then bets a fixed amount of time on it.
    </p>
    <div class="overflow-x-auto">
      <table class="w-full min-w-[36rem] text-start text-base">
        <thead>
          <tr class="border-b border-gray-300 dark:border-gray-600">
            <td></td>
            {#each ways as way (way)}
              <th scope="col" class="p-2 text-start text-gray-900 dark:text-white">{way}</th>
            {/each}
          </tr>
        </thead>
        <tbody>
          {#each differences as [what, ...cells] (what)}
            <tr class="border-b border-gray-200 dark:border-gray-700 align-top">
              <th scope="row" class="p-2 text-start text-gray-900 dark:text-white">{what}</th>
              {#each cells as cell, index (ways[index])}
                <td class="p-2">{cell}</td>
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Choose when a new team forms, when the kind of work changes, or when the same complaint keeps coming up in
      retrospectives. Include everyone who will work this way and those who ask the team for work.
    </p>
    <h3>Which suits what</h3>
    <ul>
      <li>
        <strong>Scrum:</strong> one product, built by a whole team, where feedback every few weeks changes what comes next.
      </li>
      <li>
        <strong>Kanban:</strong> a steady stream of requests that can't wait, or a team that wants to improve what it
        already does without new roles.
      </li>
      <li>
        <strong>Shape Up:</strong> product work in larger pieces, where senior people can frame the problem and small
        teams can be left alone to solve it.
      </li>
    </ul>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Name the problem.</strong> Interruptions, late surprises and work that never finishes differ.</li>
      <li><strong>Describe the work:</strong> how it arrives, how big it is and how urgent.</li>
      <li><strong>Look at the team:</strong> its size, its skills and who else it depends on.</li>
      <li><strong>Pick a starting point</strong>, and agree what would show it is helping.</li>
      <li><strong>Try it for a couple of months</strong>, long enough to get past the awkward start.</li>
      <li><strong>Look again</strong>, and keep, change or drop a practice at a time.</li>
    </ol>
    <h3>Mixing them</h3>
    <p>
      The three aren't exclusive. <strong>Scrumban</strong> keeps a sprint's rhythm, reviews and retrospectives, and adds
      WIP limits and pull. A Kanban team can hold retrospectives on a schedule. A Scrum team can give larger ideas a fixed
      time budget before breaking them down.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>The method fits the work</strong>, not the other way round.</li>
      <li><strong>People know why</strong> they are doing each practice, so they keep the useful ones.</li>
      <li><strong>Friction drops</strong> when urgent work and planned work each have a place.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Change one or two things at a time, so you can tell what helped.</li>
      <li>Let the team that does the work have the final say on how it works.</li>
      <li>Write the agreements down, and revisit them.</li>
      <li>Keep a retrospective whatever else you choose. It is how the rest gets better.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Copying another company.</strong> Its practices answer its problems, its size and its culture, and you see
        only the visible half.
      </li>
      <li>
        <strong>Changing everything at once.</strong> Output dips, nobody can tell why, and the old habits come back.
      </li>
      <li><strong>Switching to escape a problem</strong> such as unclear priorities, which follows you.</li>
      <li><strong>Keeping the names and not the purpose.</strong> A standup on a board with no limits isn't Kanban.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        A new <strong>Project</strong> can start as <em>Scrum</em>, with sprints, as <em>Kanban</em>, without them, or
        as <em>Shape Up</em>, with cycles, pitches and betting, hill charts and a cooldown, but no backlog or roadmaps.
      </li>
      <li>
        The choice only suggests where to start. Project admins can turn features, sprints included, on or off later.
      </li>
      <li>For Scrumban, keep sprints on and set WIP limits on the board.</li>
    </ul>
    <p>Projects, sprints, boards and reports are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team builds a product and also answers support requests. Planned work goes in two week sprints, and support kept
    breaking them.
  </p>
  <GuideShot name="ways_of_working_guide" alt="The form for a new project, with the patterns to start from">
    Choosing where a new project starts in Thunderdome.
  </GuideShot>
  <p>
    It keeps its sprints for the product, and puts support in a Kanban project of its own with a limit of two cards. One
    person takes support each week. After two months the sprint goals are mostly met, and requests are answered sooner.
  </p>
{/snippet}
