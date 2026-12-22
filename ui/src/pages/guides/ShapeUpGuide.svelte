<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  // self-hosted instances without subscriptions include everything
  const paidNote = AppConfig.SubscriptionsEnabled ? ' (paid plans)' : '';
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="shape-up"
  title="Shape Up"
  intro="Work out the shape of a problem first, decide how much time it is worth, then give a small team that long to solve it."
  {featureEnabled}
  cta={{
    title: 'Ready to place a bet?',
    text: 'Pitches, a betting table, cycles, hill charts and a cooldown, ready in a new project.',
    label: 'Start a Shape Up project',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: one bet', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Shape Up is a way of building products that came out of Basecamp. It works differently from Scrum: there is
      no backlog to groom, no estimating of each item and no required standup. It is described fully in
      <a href="https://basecamp.com/shapeup" class={linkClass} target="_blank" rel="noopener noreferrer"
        >Basecamp’s free book, Shape Up</a
      > by Ryan Singer, which goes much further than this guide.
    </p>
    <h3>Appetite, not estimate</h3>
    <p>
      An estimate asks how long an idea will take. An <strong>appetite</strong> says how long it is worth, and the idea is
      then designed to fit. A <em>big batch</em> takes a whole cycle of about six weeks. A <em>small batch</em> takes a
      week or two, and several share a cycle.
    </p>
    <h3>Shaping and pitches</h3>
    <p>
      Before anyone commits, one or two experienced people <strong>shape</strong> the work: rough enough to leave the
      builders room, solid enough that the main questions are answered. They write it up as a <strong>pitch</strong> with
      the problem, the appetite, an outline of a solution, the <em>rabbit holes</em> that could swallow time and the
      <em>no-gos</em> left out on purpose.
    </p>
    <h3>The betting table</h3>
    <p>
      Between cycles, a few people who can commit the team read the pitches and <strong>bet</strong> on some. A pitch that
      isn’t bet on is not queued. If it still matters, someone brings it back.
    </p>
    <h3>Cycles and cooldown</h3>
    <p>
      Building happens in <strong>six week cycles</strong>. A <strong>cooldown</strong> of about two weeks follows, for
      fixing bugs, trying things and preparing the next bets.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>Shape Up suits a team that:</p>
    <ul>
      <li>builds its own product and chooses what goes into it,</li>
      <li>has people able to frame a problem and sketch an approach before building starts,</li>
      <li>can leave small teams alone for weeks, and</li>
      <li>is tired of work that drags on from sprint to sprint.</li>
    </ul>
    <p>
      It takes <strong>shapers</strong>, who prepare pitches, a small <strong>betting table</strong> of people with the
      authority to commit, and <strong>building teams</strong> of a few people with all the skills the work needs, often
      a designer and one or two developers.
    </p>
    <h3>Instead of Scrum or Kanban?</h3>
    <p>
      <a href={guidePath('scrum')} class={linkClass}>Scrum</a> is the better fit when feedback every couple of weeks
      should steer what comes next. <a href={guidePath('kanban')} class={linkClass}>Kanban</a> is the better fit when
      requests arrive all the time and can’t wait six weeks. Shape Up fits larger pieces of product work, where the risk
      is that they never end. See
      <a href={guidePath('choosing-a-way-of-working')} class={linkClass}>choosing a way of working</a>.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li>
        <strong>Set the appetite.</strong> Decide what the problem is worth before thinking about the solution.
      </li>
      <li>
        <strong>Shape it.</strong> Sketch the main parts and how they connect, without drawing final screens. Settle or
        rule out anything that could turn a week into a month.
      </li>
      <li><strong>Write the pitch</strong> and share it early, so the bettors can read it in their own time.</li>
      <li>
        <strong>Bet.</strong> At the betting table, choose what each team takes into the next cycle. Leave the rest.
      </li>
      <li>
        <strong>Hand over the whole bet.</strong> The team works out its own tasks and splits the pitch into
        <strong>scopes</strong>: slices that can each be finished and tried out on their own.
      </li>
      <li>
        <strong>Show progress on a hill.</strong> Going up, a scope still has unknowns. Over the top, what is left is
        known work. A scope stuck on the way up is where to help.
      </li>
      <li>
        <strong>Cut to fit.</strong> The time is fixed and the scope flexes. Mark the <em>nice to haves</em> and drop them
        first.
      </li>
      <li>
        <strong>Ship, or stop.</strong> A bet that isn’t finished is not extended by default. This circuit breaker caps
        what one mistake can cost.
      </li>
      <li><strong>Cool down,</strong> and bet again.</li>
    </ol>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Time spent is capped</strong> by the appetite, not by how the work turns out.</li>
      <li><strong>Risks are met early</strong>, while the work is being shaped.</li>
      <li><strong>Teams decide how to build</strong>, and get long stretches without interruption.</li>
      <li><strong>No backlog to tend.</strong> Each betting table starts from what matters now.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Shape during the cycle before, so there are pitches ready when the bets are placed.</li>
      <li>Start with the riskiest scope, while there is still time to change course.</li>
      <li>Name scopes after the parts of the product, not after roles such as “frontend” and “backend”.</li>
      <li>Compare the result with how things are today, not with everything you could imagine.</li>
      <li>Keep each cycle’s <a href={guidePath('retrospectives')} class={linkClass}>retrospective</a>.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Unshaped work.</strong> Betting on a one line idea hands the team the hard questions, with the clock
        already running.
      </li>
      <li>
        <strong>Carrying unfinished work over by default.</strong> Then the appetite means nothing. Ask why it didn’t fit,
        and shape it again if it is still worth it.
      </li>
      <li>
        <strong>Filling the cooldown.</strong> A cooldown planned to the last hour is just another cycle, without the
        betting.
      </li>
      <li><strong>Shaping too finely</strong>, which leaves the builders nothing to decide and no room to cut.</li>
      <li><strong>Pulling people off a bet</strong> for something that could have waited for the cooldown.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ol>
      <li>
        <strong>Create a project</strong> and pick <em>Shape Up</em>. It starts with cycles, pitches and betting, hill
        charts and a cooldown, and without a backlog or roadmaps. A cycle is 6 weeks and a cooldown 2 unless project
        admins change them in <strong>Settings</strong>.
      </li>
      <li>
        <strong>Shape a pitch.</strong> Choose <em>New pitch</em> on <strong>Pitches</strong>, fill in the problem,
        solution, rabbit holes, no-gos and appetite, and <em>Mark ready</em>. Sketches drawn elsewhere can be added as
        images.
      </li>
      <li>
        <strong>Bet.</strong> On the <strong>Betting table</strong>, bet each ready pitch into a team’s cycle. It shows
        how many big and small batches each has taken on.
      </li>
      <li>
        <strong>Break the bet into scopes</strong> on the pitch’s page, and mark the ones that are
        <em>Nice to have</em>. The pitch shows the time left against its appetite.
      </li>
      <li>
        <strong>Move the dots</strong> on the pitch’s <strong>Hill chart</strong> as scopes get over the top.
      </li>
      <li>
        <strong>Complete the cycle.</strong> Each pitch that isn’t done is set to <em>Drop</em>, which returns it to
        shaping, unless you choose <em>Extend</em>.
      </li>
      <li>
        <strong>Use the cooldown.</strong> For a bug or small task, choose <em>Cooldown after</em> the cycle as its cycle. It
        is listed under that cycle on <strong>Cycles</strong>, and counts in none of the cycle’s numbers.
      </li>
    </ol>
    <p>
      Projects, cycles, pitches, hill charts, cooldowns and images up to the free allowance are free. Project
      templates{paidNote} are an extra.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Customers of a small shop keep retyping their card. The shapers give it one big batch: let a returning customer pay
    with a saved card, and leave managing several cards as a no-go.
  </p>
  <GuideShot name="shape_up_guide" alt="A bet pitch with its scopes placed on a hill chart">
    The hill chart of a bet in Thunderdome.
  </GuideShot>
  <p>
    Two weeks in, saving a card is over the hill, but paying with it is still climbing: the payment provider’s way of
    storing cards is new to the team. They start there, and drop the nice to have, showing the card’s brand, to keep the
    six weeks.
  </p>
{/snippet}
