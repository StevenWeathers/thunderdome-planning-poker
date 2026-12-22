<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { AppConfig, appRoutes } from '../../config';

  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
</script>

<GuideLayout
  slug="objectives-and-key-results"
  title="Objectives and Key Results"
  intro="Say what you want to be different, and how you will know. Then look often enough to do something about it."
  featureEnabled={true}
  cta={{
    title: 'Ready to set an objective?',
    text: 'Keep objectives beside the work that moves them.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: faster checkout', content: example }}
>
  {#snippet whatItIs()}
    <p>
      An <strong>objective</strong> is a short, qualitative statement of what you want to achieve in a period, usually a
      quarter. Its <strong>key results</strong> are a few measures that show whether you did.
    </p>
    <h3>Writing them</h3>
    <ul>
      <li><strong>Objective:</strong> "Checkout stops being the reason people give up."</li>
      <li><strong>Key result:</strong> "Abandoned checkouts fall from 38% to 25%."</li>
      <li><strong>Not a key result:</strong> "Ship the new payment form." That is work you hope will move one.</li>
    </ul>
    <p>A good key result has a starting value, a target and a way to measure it that everyone trusts.</p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Use them when several people or teams need to pull the same way and there is more than one way to get there. They
      add little to work that is fully specified.
    </p>
    <p>
      The people who will work towards an objective should help write it. Leaders set the direction; teams propose what
      they can move.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Choose one to three objectives</strong> for the period.</li>
      <li><strong>Give each two to five key results</strong>, with start and target values.</li>
      <li><strong>Name an owner</strong> who keeps it up to date. Owning isn't doing it all.</li>
      <li>
        <strong>Check in</strong> every week or two: the numbers, a status and your <strong>confidence</strong> that you
        will get there. A falling confidence is the useful signal.
      </li>
      <li><strong>Close the period</strong> by scoring what happened and keeping what you learned.</li>
    </ol>
    <h3>Aligning teams</h3>
    <p>
      A team's objective can contribute to a department's, and a department's to the organization's. Link them where the
      link is real. Copying the objective above down the chart leaves nobody with anything of their own.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Focus:</strong> a short list makes it easier to decline the rest.</li>
      <li><strong>Outcomes over output:</strong> shipping is not the finish line.</li>
      <li><strong>Shared direction</strong> without telling each team how to get there.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Set targets that stretch and are still believable.</li>
      <li>Keep a few health measures that must not get worse.</li>
      <li>Change a key result openly if it turns out to measure the wrong thing.</li>
      <li>Review them where planning happens, so they shape what gets picked up.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Key results that are tasks.</strong> All ticked off, and nothing has changed for anyone.
      </li>
      <li><strong>Too many objectives.</strong> Seven priorities are a list, not a focus.</li>
      <li>
        <strong>Tying them to pay.</strong> Targets shrink to what is safe, and bad news stops arriving.
      </li>
      <li><strong>Set and forget</strong>, looked at only at the end of the quarter.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        <strong>Objectives</strong> belong to an organization, department or team, have an owner and a period, and can
        roll up to one above.
      </li>
      <li>
        A key result is updated by hand, or measured by the work done on linked work items, epics, releases or
        initiatives.
      </li>
      <li>A check-in records on track, at risk or off track, a note and the new values, and keeps the history.</li>
    </ul>
    <p>
      Reading objectives is free. Creating and changing them and checking in {planNote
        ? `is an extra${planNote}`
        : 'is included'}.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team sets "Paying again is effortless", with two key results: returning customers who use a saved card from 0 to
    40%, and time to pay from 70 to 30 seconds.
  </p>
  <GuideShot name="team_objective_detail" alt="An objective with its key results, their progress and check-ins">
    An objective and its key results in Thunderdome.
  </GuideShot>
  <p>
    Five weeks in, saved cards are used by only 8%. The team marks it at risk, finds that the option is easy to miss, and
    changes the screen with seven weeks still to go.
  </p>
{/snippet}
