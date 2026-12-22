<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.OrganizationsEnabled;
  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="reviews-and-growth"
  title="Performance Reviews and Growth"
  intro="A review should hold no surprises and end with something to do next."
  {featureEnabled}
  cta={{
    title: 'Ready for a fairer review?',
    text: 'Run self, lead, peer and upward reviews, and turn results into a plan.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: a quarter’s review', content: example }}
>
  {#snippet whatItIs()}
    <p>A review looks back over a period and forward to the next. It can gather several views:</p>
    <ul>
      <li><strong>Self:</strong> your own account of the period.</li>
      <li><strong>Lead:</strong> from the person you report to.</li>
      <li><strong>Peer:</strong> from colleagues who worked with you.</li>
      <li><strong>Upward:</strong> from reports about their lead.</li>
    </ul>
    <h3>Competencies and goals</h3>
    <p>
      <strong>Competencies</strong> describe what is expected at each role, so people know the yardstick.
      <strong>Personal goals</strong> say what this person set out to do. Review against both.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Once or twice a year, with lighter looks each quarter. Those who run the cycle set dates and questions; everyone
      should know beforehand who reads what.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Announce the cycle</strong>: period, questions, dates and who sees results.</li>
      <li><strong>Self review first.</strong></li>
      <li><strong>Gather other views</strong>, with examples.</li>
      <li><strong>Write from evidence</strong> across the whole period.</li>
      <li><strong>Talk it through</strong>, not only send it.</li>
      <li><strong>Make a growth plan:</strong> a few actions, each with help and a date.</li>
      <li>
        <strong>Revisit it in <a href={guidePath('one-on-ones')} class={linkClass}>1:1s</a></strong>.
      </li>
    </ol>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>People know where they stand</strong> and what would take them further.</li>
      <li><strong>Several views</strong> are fairer than one memory.</li>
      <li><strong>Decisions rest on a record.</strong></li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Keep notes through the year.</li>
      <li>Ask few questions and ask for examples.</li>
      <li>Keep the development talk apart from pay where you can.</li>
      <li>Calibrate what ratings mean before anyone uses them.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Surprises.</strong> Anything serious should have been said when it happened.
      </li>
      <li><strong>Recency bias:</strong> judging a year by its last month.</li>
      <li><strong>Ratings with no next step</strong>, which label people and help nobody.</li>
      <li><strong>Forms so long</strong> that everyone writes the minimum.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        <strong>Review cycles</strong> run self, reporting line, peer and upward reviews in an organization, following its
        reporting lines. Nothing written is readable by its subject until released.
      </li>
      <li>Start from templates such as SOIA, SBI or Start, Stop, Continue.</li>
      <li>
        <em>My Growth</em> gathers results, goals, competencies and a growth plan whose actions you can tick off.
      </li>
    </ul>
    <p>
      Review cycles, goals, competencies and growth plans are free. Saving review templates of your own {planNote
        ? `is an extra${planNote}`
        : 'is included'}.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Sam's self review names the payments migration. Jordan's notes from the year add the mentoring Sam left out, and both
    rate design against the Staff Engineer expectations.
  </p>
  <GuideShot name="org_growth" alt="Ratings against competencies, from the person and their lead, and a growth plan">
    Ratings and a growth plan in Thunderdome.
  </GuideShot>
  <p>
    The talk ends with two actions: lead the design review for the migration, and write up the approach. Their next 1:1
    picks them up.
  </p>
{/snippet}
