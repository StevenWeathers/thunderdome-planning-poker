<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import PlanningPokerExample from '../../components/guides/PlanningPokerExample.svelte';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeaturePoker;
  // self-hosted instances without subscriptions include everything
  const paidNote = AppConfig.SubscriptionsEnabled ? ' (paid plans)' : '';
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
</script>

<GuideLayout
  slug="planning-poker"
  title="Planning Poker"
  intro="Ask a team how big something is and the first number spoken tends to stick. Planning Poker has everyone decide on their own first, then talk about where they differ."
  {featureEnabled}
  cta={{
    title: 'Ready to estimate together?',
    text: 'Bring a few stories and the people who will build them.',
    label: 'Start a Planning Poker game',
    href: appRoutes.games,
  }}
  example={{ title: 'A worked example: one story, two rounds', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Planning Poker is a way for a team to estimate work together. James Grenning described it in 2002, and Mike Cohn
      made it widely known. Each person picks a card for a story without showing it, everyone reveals at once, and the
      team discusses the differences until it can agree on a number.
    </p>
    <h3>Story points and relative sizing</h3>
    <p>
      Most teams estimate in <strong>story points</strong>. A point is not an hour or a day. It is a rough measure of
      size that takes in how much there is to do, how complex it is and how much is unknown.
    </p>
    <p>
      Points work by <strong>comparison</strong>. People are poor at saying how long something will take, and much better
      at saying it is about twice the size of something they already know. Pick a small, well understood story as a
      reference, give it a value, and size the rest against it.
    </p>
    <h3>Estimation scales</h3>
    <ul>
      <li>
        <strong>Fibonacci</strong> (1, 2, 3, 5, 8, 13, 21). The gaps widen as the numbers grow, because nobody can tell a
        20 from a 21. Many teams use a modified version with 20, 40 and 100 at the top.
      </li>
      <li>
        <strong>T-shirt sizes</strong> (XS, S, M, L, XL). Good for rough sizing of large items early on, when a number
        would suggest more precision than there is.
      </li>
      <li><strong>Powers of two</strong> (1, 2, 4, 8, 16). Each step doubles the one before it.</li>
      <li>
        <strong>Special cards.</strong> "?" means "I don't know enough to estimate this", and a coffee cup asks for a
        break.
      </li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>Planning Poker is worth the time when:</p>
    <ul>
      <li>the team is about to plan an iteration or a release and needs to know roughly what fits,</li>
      <li>stories are being refined and nobody is sure they mean the same thing by them, or</li>
      <li>one or two voices usually settle every estimate.</li>
    </ul>
    <p>
      Skip it for work that is already tiny and well understood, or where no decision depends on the answer. Splitting a
      story and counting stories can be enough.
    </p>
    <p>
      The people who will do the work estimate it: developers, testers, designers. The product owner explains each story
      and answers questions but usually doesn't vote. A facilitator keeps the pace and makes sure quieter people are
      heard. Managers who aren't doing the work are better as listeners.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Agree on a reference story</strong> and the scale before the first vote.</li>
      <li>
        <strong>Read the story.</strong> The product owner says what is wanted and why. Take clarifying questions, and
        don't let anyone suggest a number yet.
      </li>
      <li>
        <strong>Vote privately.</strong> Everyone chooses a card without showing it.
      </li>
      <li><strong>Reveal together</strong>, only once everyone has voted.</li>
      <li>
        <strong>Discuss the outliers.</strong> Ask the lowest and the highest voters to explain first. One usually knows
        about a shortcut, and the other about a problem.
      </li>
      <li>
        <strong>Vote again</strong> with what was learned. Stop after two or three rounds: if the team still differs, the
        story needs splitting, research or a better description.
      </li>
      <li><strong>Record the estimate</strong>, and the assumption behind it if there is one.</li>
    </ol>
    <h3>Live, asynchronous or by comparison</h3>
    <p>
      <strong>Live</strong> voting happens together, in a room or on a call, and the discussion follows each reveal.
    </p>
    <p>
      <strong>Asynchronous</strong> voting lets people work through the stories in their own time, still without seeing
      each other's votes. The team then meets only about the stories where the votes disagree. It suits teams spread
      across time zones, and needs stories written well enough to be understood without someone reading them out.
    </p>
    <p>
      <strong>Affinity Estimation</strong> sizes a large batch by comparing stories with each other instead of voting on
      them one at a time: the team sorts cards into size columns. It suits a new backlog, release planning and early
      roadmap sizing.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li>
        <strong>It limits anchoring bias.</strong> A number heard first pulls every later guess towards it. Private votes
        and a simultaneous reveal stop that.
      </li>
      <li>
        <strong>It builds shared understanding.</strong> A wide spread means people picture different work, which is far
        cheaper to find out now than halfway through building it.
      </li>
      <li><strong>Everyone is counted.</strong> The newest person's doubt is on the table with the rest.</li>
      <li>
        <strong>It informs planning.</strong> The points a team finishes per iteration, its velocity, helps it judge how
        much to take on next.
      </li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Have stories ready: a clear goal and acceptance criteria, small enough to discuss in a few minutes.</li>
      <li>Time-box each story, and park the ones that need more than talk.</li>
      <li>Compare with past stories often, so the scale doesn't drift.</li>
      <li>Split anything at the top of the scale before committing to it.</li>
      <li>Treat "?" as information. Find out what is missing before voting again.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Converting points to hours.</strong> Once "a point is half a day" takes hold, estimates turn into
        promises, and people pad them.
      </li>
      <li>
        <strong>Comparing velocity between teams.</strong> Each team's points are its own. A team that scores higher may
        only be using bigger numbers, and ranking teams by velocity inflates them.
      </li>
      <li>
        <strong>Averaging away disagreement.</strong> The average of a 3 and a 13 is a number nobody believes. The spread
        is the point: talk about it.
      </li>
      <li><strong>Voting after the loudest person speaks.</strong> Discuss the story, but not its size, before the reveal.</li>
      <li><strong>Estimating work nobody understands</strong> instead of going to find out.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>
      In Thunderdome a Planning Poker session is a <strong>game</strong>, and whoever creates it is its facilitator.
    </p>
    <ol>
      <li>
        <strong>Create a game.</strong> Give it a name, pick the estimation scale and the values allowed, and choose
        <em>Live</em> or <em>Asynchronous</em> as the voting mode. <em>Hide Voter Identity</em> keeps who cast each vote
        secret, from facilitators too.
      </li>
      <li>
        <strong>Add stories</strong> by hand, from a CSV or Jira XML file, or from another game or a storyboard{AppConfig.FeatureProject
          ? ', or from the work items of a project'
          : ''}.
      </li>
      <li><strong>Invite the team</strong> with the game's link. Anyone only watching can become a spectator.</li>
      <li>
        <strong>Vote.</strong> Players choose a card and can add a short reason, which stays private until the reveal.
        With <em>Auto Finish Voting</em> the votes are revealed once everyone has voted, or the facilitator chooses
        <em>Finish Voting</em>. A vote timer is optional.
      </li>
      <li>
        <strong>Discuss.</strong> The results show the spread, consensus, agreement and the average, or the median for scales that aren't numbers. When agreement is under
        60%, they also name the lowest and highest votes so those people can explain first. Choose
        <em>Restart Voting</em> for another round, or mark a story as needing more information.
      </li>
      <li>
        <strong>Save the points.</strong> The facilitator records the final points and can say why. A finished game has a
        summary, and exports as CSV or markdown.
      </li>
    </ol>
    <p>
      In an asynchronous game the facilitator opens voting, with a deadline if wanted, and closes it for a review where
      stories without agreement are marked. No reminders are sent, so share the link yourself.
    </p>
    <p>
      In an Affinity Estimation game the facilitator adds the stories and starts sorting, where everyone moves cards into
      columns, by dragging or with each card's list. In review only the facilitator moves cards, then confirms to point
      every story at once. The facilitator can also send the board back to sorting, keeping the cards where they are. Stories left unsized or in <em>?</em> get no points. A story the team kept moving is marked as
      contested, and a confirmed game can be reopened to review.
    </p>
    <p>
      The facilitator can switch between free sorting and turn taking at any time while sorting. On your turn, place an
      unsized card, move one that is already placed, or pass. People take turns in a random order, anyone who joins later
      goes to the end, and the facilitator can skip a turn. There is no timer.
    </p>
    <p>
      In review, the facilitator can put a single card to a normal vote. The board is frozen, votes stay hidden until
      revealed, and the facilitator then picks the card's column, starting from the most common vote. The game's
      auto-finish and vote timer settings apply.
    </p>
    <p>
      Organization, department and team settings can make Affinity Estimation the default voting mode, with a default
      sorting style.
    </p>
    <p>
      Games, live and asynchronous voting, Affinity Estimation and the built-in scales are free. Your team's or organization's own estimation
      scales{planNote} and default game settings{planNote}, importing from Jira, GitHub, GitLab, Linear or
      Forgejo{paidNote} and sending points back to the tools that accept them{paidNote} are extras.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team is refining the story "As a returning customer I want my card remembered". Their reference story, adding a
    delivery address form, is a 3. Six people vote.
  </p>
  <PlanningPokerExample />
  <p>
    The average works out to 6.5, which rounds up to 7, a value that isn't even on the scale. Instead of
    taking it, the facilitator asks the two ends to explain. Sam chose 13 because the payment provider's way of storing
    cards is new to the team. Taylor chose 3 because the form already exists and only one call is missing.
  </p>
  <p>
    Both were right about something. The team agrees to use the provider's hosted card storage, which removes most of
    the unknown, and votes again. This time everyone lands on <strong>5</strong>, and the facilitator records that the
    estimate assumes the hosted option.
  </p>
{/snippet}
