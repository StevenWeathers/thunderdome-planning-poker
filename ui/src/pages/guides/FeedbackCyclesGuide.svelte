<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="feedback-loops"
  title="Feedback Loops in Agile"
  intro="From a day to a quarter, each loop answers a different question. Keep them short, and close them."
  featureEnabled={true}
  cta={{
    title: 'Ready to close some loops?',
    text: 'Standups, retros, health checks and 1:1s in one place.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: an action that stuck', content: example }}
>
  {#snippet whatItIs()}
    <p>
      A <strong>feedback loop</strong> is doing something, seeing the result and adjusting. Agile work is several loops of
      different lengths, one inside another.
    </p>
    <ul>
      <li>
        <strong>Daily:</strong> the <a href={guidePath('daily-standup')} class={linkClass}>standup</a>. Are we on course?
      </li>
      <li>
        <strong>Each sprint:</strong> the <a href={guidePath('sprint-review')} class={linkClass}>review</a>. Is this the
        right thing?
      </li>
      <li>
        <strong>Each sprint:</strong> the <a href={guidePath('retrospectives')} class={linkClass}>retrospective</a>. Are
        we working well?
      </li>
      <li>
        <strong>Every few weeks:</strong> the
        <a href={guidePath('team-health-checks')} class={linkClass}>health check</a> and the
        <a href={guidePath('one-on-ones')} class={linkClass}>one-on-one</a>. Are people all right?
      </li>
      <li>
        <strong>Continuous:</strong>
        <a href={guidePath('customer-feedback-loops')} class={linkClass}>customer feedback</a>. Does it help anyone?
      </li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Look at your loops together when the same problems return, or when meetings feel like ritual. Each loop needs the
      people who can act on what it shows.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>List the loops you have</strong>, and the question each answers.</li>
      <li><strong>Find the gaps and overlaps.</strong></li>
      <li><strong>For each, say who acts</strong> and where the action is recorded.</li>
      <li><strong>Check that results come back</strong> to those who spoke.</li>
    </ol>
    <h3>Shortening a loop</h3>
    <ul>
      <li>Smaller pieces of work reach users sooner.</li>
      <li>Show work before it is finished.</li>
      <li>Automate checks so they answer in minutes.</li>
      <li>Raise it when you see it, not at the next meeting.</li>
    </ul>
    <h3>Signs a loop is broken</h3>
    <ul>
      <li>The same action returns again and again.</li>
      <li>People have stopped speaking up.</li>
      <li>Nobody can name a change that came from it.</li>
      <li>The answer arrives after the decision was made.</li>
    </ul>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Mistakes are cheaper</strong> when found sooner.</li>
      <li><strong>Plans follow what is learned.</strong></li>
      <li><strong>People engage</strong> when speaking changes something.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Few actions, each with an owner.</li>
      <li>Start a meeting with what happened to last time's.</li>
      <li>Drop or merge loops that teach nothing.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li><strong>Collecting and never answering.</strong></li>
      <li><strong>Only long loops</strong>, so lessons arrive too late.</li>
      <li><strong>Only short loops</strong>, so nobody asks whether the direction is right.</li>
      <li><strong>Using one as a status meeting</strong> for managers.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li><strong>Check-ins</strong> for the daily loop, and <strong>retrospectives</strong> with action items.</li>
      <li><strong>Health checks</strong>, <strong>1:1s</strong> and <strong>private feedback</strong> for people.</li>
      {#if AppConfig.FeatureProject}
        <li>Sprint reports, and a feedback portal for customers.</li>
      {/if}
    </ul>
    <p>Each detailed guide above says what is free and what needs a paid plan.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team hears at every retro that reviews are slow. This time the action gets an owner and a number: first response
    within a day.
  </p>
  <GuideShot name="retro_actions" alt="The action items of a retrospective with who owns each">
    Retrospective action items in Thunderdome.
  </GuideShot>
  <p>
    The standup shows waiting reviews daily, and the next retro opens with that action. The loop is closed because
    someone looked.
  </p>
{/snippet}
