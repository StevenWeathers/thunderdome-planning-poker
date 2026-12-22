<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { appRoutes } from '../../config';

  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="peer-feedback"
  title="Peer Feedback and Recognition"
  intro="Colleagues see the work a manager doesn’t. Say what you saw while it is still fresh."
  featureEnabled={true}
  cta={{
    title: 'Ready to thank someone?',
    text: 'Give a shoutout your team can see, or a private note only they can.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: the help nobody saw', content: example }}
>
  {#snippet whatItIs()}
    <p>
      <strong>Recognition</strong> is saying out loud what someone did well. <strong>Peer feedback</strong> is telling a
      colleague what helps and what would help more, whether in passing, in a note or in a review.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>Everyone, all the time, not only leads and not only at review time.</p>
    <h3>Public or private</h3>
    <p>
      Praise is usually welcome in public, though not by everyone, so ask. Feedback meant to change something belongs in
      private.
    </p>
    <h3>Anonymous or named</h3>
    <p>
      Named feedback can be followed up and tends to be more careful. Anonymity helps people say what they otherwise
      wouldn't, and needs enough responses that the author can't be guessed. Say which it is before anyone writes.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Notice</strong> something specific.</li>
      <li><strong>Say it soon</strong>, within days.</li>
      <li>
        <strong>Be concrete:</strong> what they did and what it made possible, as
        <a href={guidePath('soia-feedback')} class={linkClass}>SOIA</a> lays out.
      </li>
      <li><strong>Choose public or private.</strong></li>
    </ol>
    <h3>Peer reviews</h3>
    <p>
      For a written peer review, pick reviewers who worked closely with the person, give examples from the whole period,
      and keep to work and behavior.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Quiet work gets seen:</strong> reviews, mentoring, the fix at night.</li>
      <li><strong>People learn what to repeat.</strong></li>
      <li><strong>Small corrections stay small.</strong></li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Thank people outside your own team too.</li>
      <li>Look for those who rarely get mentioned.</li>
      <li>Make it a habit, for example at the end of a standup or retro.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Popularity contests.</strong> Counting or ranking recognition rewards the visible and the well liked.
      </li>
      <li><strong>Saving feedback for review time</strong>, when it is too late to act on.</li>
      <li><strong>Generic praise</strong> spread evenly, which means nothing.</li>
      <li><strong>Public criticism</strong> dressed up as feedback.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        <strong>Shoutouts</strong> praise people in a team, department or organization, with reactions. Anyone praised can
        hide their name.
      </li>
      <li><strong>Private feedback</strong> is a named note that only the two of you see, unless shared further.</li>
      <li>
        In <a href={guidePath('reviews-and-growth')} class={linkClass}>review cycles</a> and project peer reviews,
        colleagues review each other. Results can reach the person without names.
      </li>
    </ul>
    <p>Shoutouts, private feedback and review cycles are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Sam spends two afternoons helping another team read the payment ledger. Their own lead never hears of it.
  </p>
  <GuideShot name="org_shoutouts" alt="A list of shoutouts praising colleagues for what they did">
    Shoutouts in Thunderdome.
  </GuideShot>
  <p>
    Avery writes "Made time to walk me through the ledger, twice." It takes a minute, others see what is valued, and it
    is there to remember at review time.
  </p>
{/snippet}
