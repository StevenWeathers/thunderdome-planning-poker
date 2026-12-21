<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="prioritization"
  title="Prioritization Techniques"
  intro="There is always more worth doing than time to do it. A method helps a team say why this comes first, and what will wait."
  {featureEnabled}
  cta={{
    title: 'Ready to rank a backlog?',
    text: 'Score work items with a model and put the backlog in that order.',
    label: 'Score a backlog',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: three ideas, one score', content: example }}
>
  {#snippet whatItIs()}
    <p>
      Prioritization orders work by what is worth doing first. Effort is only half of it: the other half is value, and
      how much waiting costs.
    </p>
    <h3>Common methods</h3>
    <ul>
      <li>
        <strong>Value against effort:</strong> place each item on two axes. Take the valuable and cheap first, and
        question the costly and minor.
      </li>
      <li>
        <strong>RICE:</strong> reach × impact × confidence ÷ effort. Confidence discounts hopeful guesses.
      </li>
      <li>
        <strong>WSJF</strong> (weighted shortest job first): cost of delay ÷ job size, where cost of delay adds business
        value, time criticality and risk reduction.
      </li>
      <li>
        <strong>MoSCoW:</strong> sort into Must have, Should have, Could have and Won't have this time.
      </li>
    </ul>
    <h3>Cost of delay</h3>
    <p>
      Ask what it costs to get something a month later. A regulation with a date, a seasonal feature and a slow leak of
      customers cost very differently, even when their total value is the same.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Do it when the backlog holds more than a few weeks of work, when requests compete, and before planning. Revisit
      when the market, a deadline or what you know changes.
    </p>
    <p>
      One person or a small group must have the last word, often the product owner. Others bring evidence: users,
      support, sales and the people who will build it.
    </p>
    <h3>Saying no</h3>
    <p>
      An order means something is last. Say "not now" plainly, with the reason and what would change it. A polite yes
      that never happens costs more trust than a clear no.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Agree the goal</strong> the order should serve.</li>
      <li><strong>Pick one method</strong> and write down what each number means.</li>
      <li><strong>Score together</strong>, quickly, and note the guesses.</li>
      <li><strong>Sort, then look.</strong> Where the order feels wrong, find out which assumption is.</li>
      <li><strong>Decide and say why</strong>, including what will not be done.</li>
      <li>
        <strong>Take the top into <a href={guidePath('backlog-refinement')} class={linkClass}>refinement</a></strong>.
      </li>
    </ol>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Value arrives earlier.</strong></li>
      <li><strong>Arguments move from opinions to assumptions</strong>, which can be checked.</li>
      <li><strong>Requesters see where they stand</strong> and why.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Keep scales coarse, such as 1, 2, 3, 5, 8.</li>
      <li>Compare items against each other, not against a perfect score.</li>
      <li>Keep the top of the list short and certain, and the rest rough.</li>
      <li>Check afterwards whether the value you expected showed up.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Scoring as false precision.</strong> A score of 42.7 built from guesses is still a guess. Use it to start
        the conversation, not to end it.
      </li>
      <li><strong>Everything a top priority.</strong> Then nothing is, and the order is decided by whoever is loudest.</li>
      <li><strong>Tuning inputs until the favorite wins.</strong></li>
      <li><strong>Never removing anything</strong>, so the list grows until nobody reads it.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <p>A project can score its work items with one model, set by its admins under the settings for work items.</p>
    <ul>
      <li>
        The built in models are <strong>RICE</strong>, <strong>ICE</strong> (impact × confidence × ease),
        <strong>WSJF</strong>, <strong>MoSCoW</strong> and <strong>Custom</strong>, which adds up weighted number fields
        and can express value against effort.
      </li>
      <li>Scores show on cards and lists, and can be sorted and filtered on.</li>
      <li><em>Rank by score</em> on the backlog puts it in score order.</li>
      <li>The <em>Reports</em> page lists the highest scoring open items with their inputs.</li>
    </ul>
    <p>Scoring models are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>A team scores three ideas with RICE, with reach in people a month and effort in person weeks:</p>
  <ul>
    <li><strong>Saved cards:</strong> 800 × 2 × 80% ÷ 4 = 320</li>
    <li><strong>Gift wrapping:</strong> 150 × 1 × 50% ÷ 2 = 37.5</li>
    <li><strong>A new home page:</strong> 2000 × 1 × 30% ÷ 10 = 60</li>
  </ul>
  <GuideShot name="prioritization_guide" alt="A project's backlog with a score on each work item">
    A scored backlog in Thunderdome.
  </GuideShot>
  <p>
    Saved cards goes first. The home page reaches the most people, but the team isn't sure it helps, so it tests that
    cheaply before spending ten weeks.
  </p>
{/snippet}
