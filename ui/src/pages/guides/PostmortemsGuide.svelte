<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="blameless-postmortems"
  title="Incidents and Blameless Postmortems"
  intro="Restore service first, then learn from what happened without looking for someone to blame."
  {featureEnabled}
  cta={{
    title: 'Ready for the next one?',
    text: 'Track incidents, their timelines and the actions that follow.',
    label: 'Track incidents',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: checkout goes down', content: example }}
>
  {#snippet whatItIs()}
    <p>
      An <strong>incident</strong> is an outage or a degradation that needs a response now. A
      <strong>postmortem</strong> is the written review afterwards: what happened, why it made sense at the time, and
      what will change.
    </p>
    <p>
      <strong>Blameless</strong> means assuming people acted reasonably with what they knew. The question is what let a
      reasonable action cause harm.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Agree beforehand what counts as an incident and how severe. Review those that hurt users, and near misses worth
      learning from. Invite the responders, the owners of the affected services and someone who felt the impact.
    </p>
    <h3>Roles during an incident</h3>
    <ul>
      <li><strong>Lead:</strong> coordinates and decides, and ideally isn't the one typing the fix.</li>
      <li><strong>Responders:</strong> investigate and mitigate.</li>
      <li><strong>Communicator:</strong> tells stakeholders what is known, and when the next update comes.</li>
    </ul>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Declare it</strong> early. Standing down is cheap.</li>
      <li><strong>Mitigate</strong> before diagnosing: roll back, switch off, add capacity.</li>
      <li><strong>Keep notes with times</strong> as you go.</li>
      <li><strong>Update on a rhythm</strong>, even when there is nothing new.</li>
      <li><strong>Within a few days, build the timeline</strong> while memories are fresh.</li>
      <li>
        <strong>Find the contributing factors</strong>: in the code, the tools, the process and the pressures of the day.
      </li>
      <li><strong>Agree a few actions</strong>, each with an owner and a date, and follow them up.</li>
    </ol>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>People report what really happened</strong> when it is safe to.</li>
      <li><strong>Fixes reach the system</strong>, not just the last person to touch it.</li>
      <li><strong>The next response is calmer</strong>, with roles and runbooks already known.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Ask "how" and "what" more than "why did you".</li>
      <li>Note what went well, to keep it.</li>
      <li>Prefer actions that make the mistake hard over reminders to be careful.</li>
      <li>Keep <a href={guidePath('decision-records')} class={linkClass}>runbooks</a> current as part of the actions.</li>
      <li>Share the write up widely.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Hunting a single root cause or culprit.</strong> Failures usually need several things to line up, and
        fixing one person or one line leaves the rest.
      </li>
      <li>
        <strong>Actions that are never done.</strong> A review with no follow through teaches that reviews don't matter.
      </li>
      <li><strong>Hindsight</strong>: "it was obvious" describes what you know now.</li>
      <li><strong>Reviewing only the big ones</strong>, and missing the warnings.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        Create a work item of type <strong>Incident</strong>, with its severity, times, lead, affected services and a
        timeline of notes.
      </li>
      {#if AppConfig.FeatureWiki}
        <li>
          <em>Create postmortem</em> makes a wiki page from a blameless template with the incident filled in, in projects
          with the wiki on.
        </li>
      {/if}
      <li><strong>Action items</strong> are work items made from the incident, planned and done like any other.</li>
      <li>
        The <em>Incidents</em> page, shown with reports on, gives the mean time to detect and resolve and which services
        keep failing.
      </li>
    </ul>
    <p>Incidents are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    Payments fail for 40 minutes after a release. The lead has the release rolled back while a colleague posts updates
    every 15 minutes.
  </p>
  <GuideShot name="postmortem_guide" alt="A project's incidents page with their number, severity and time to resolve">
    Incidents over a period in Thunderdome.
  </GuideShot>
  <p>
    The review finds that a setting differed in production, that no check compared them, and that the alert went to a
    muted channel. The actions are a startup check and a moved alert, each with an owner. Nobody is named as the cause.
  </p>
{/snippet}
