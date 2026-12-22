<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.OrganizationsEnabled;
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="one-on-ones"
  title="One-on-Ones"
  intro="A regular, protected conversation between two people, about the things a standup has no room for."
  {featureEnabled}
  cta={{
    title: 'Ready for the next one?',
    text: 'Share an agenda, carry actions over and keep the history.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: a quiet fortnight', content: example }}
>
  {#snippet whatItIs()}
    <p>
      A <strong>one-on-one</strong> (1:1) is a recurring meeting between two people, usually a lead and someone who
      reports to them, sometimes a mentor and a colleague. It is the report's time.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Weekly or every two weeks, for 30 to 45 minutes. Meet weekly with someone new or going through change. Just the two
      of them: it is where things can be said that a group would not hear.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Share an agenda</strong> that both add to during the week, mostly the report.</li>
      <li><strong>Start with their topics.</strong></li>
      <li><strong>Talk about the person</strong>: work, obstacles, growth, how they are.</li>
      <li><strong>Note actions</strong>, with who does each.</li>
      <li>
        <strong>Follow through</strong>, and link actions to goals and a
        <a href={guidePath('reviews-and-growth')} class={linkClass}>growth plan</a>.
      </li>
    </ol>
    <h3>Questions that open a conversation</h3>
    <ul>
      <li>What has been on your mind?</li>
      <li>Where are you stuck or waiting?</li>
      <li>What did you enjoy lately, and what drained you?</li>
      <li>What would you like to get better at?</li>
      <li>What should I be doing differently?</li>
    </ul>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Problems surface early.</strong></li>
      <li><strong>Trust builds</strong> before it is needed.</li>
      <li><strong>Feedback flows both ways</strong> in small pieces.</li>
      <li><strong>Growth gets attention</strong> between reviews.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Move it rather than cancel it.</li>
      <li>Listen more than you talk.</li>
      <li>Leave silences; the real topic often comes late.</li>
      <li>Agree what stays between you.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li><strong>Status reporting.</strong> That belongs on the board or in the standup.</li>
      <li><strong>Cancelling often</strong>, which says the person isn't a priority.</li>
      <li><strong>Nothing written down</strong>, so the same things are raised again and nothing moves.</li>
      <li><strong>Saving bad news</strong> for the review instead of raising it here.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        <strong>1:1s</strong>, on <em>My Growth</em>, repeat weekly, every two weeks or monthly, or happen once, between
        two members of an organization.
      </li>
      <li>Both add topics and actions. Unfinished actions carry over, and each has a private note.</li>
      <li>Goals, growth actions, shoutouts and feedback you can both read can be brought as talking points.</li>
      <li>Only the two people can read a 1:1.</li>
    </ul>
    <p>1:1s are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Sam has been quiet in standups. Their 1:1 with Jordan has a topic Sam added on Monday: "Migration work is lonely".
  </p>
  <GuideShot name="one_on_one_guide" alt="A one-on-one meeting with its talking points and action items">
    A 1:1 in Thunderdome.
  </GuideShot>
  <p>
    They agree that Taylor pairs on the migration twice a week, and Jordan notes to ask again in two weeks. A status
    update would never have found it.
  </p>
{/snippet}
