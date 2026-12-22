<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  // self-hosted instances without subscriptions include everything
  const planNote = AppConfig.SubscriptionsEnabled ? ' (Team and Organization plans)' : '';
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="service-ownership"
  title="Service Ownership"
  intro="Every running service needs a team that answers for it, and a place where others can find out which."
  featureEnabled={true}
  cta={{
    title: 'Ready to name the owners?',
    text: 'List your services with who owns them and what they depend on.',
    label: 'List your services',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: the service nobody owned', content: example }}
>
  {#snippet whatItIs()}
    <p>
      To <strong>own a service</strong> is to answer for it over its whole life: that it works, is secure and up to date,
      can be understood, and is retired when it should be.
    </p>
    <p>A <strong>service catalog</strong> lists the services, their owners, dependencies and documents.</p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Start when you run more services than one team can keep in its head, or when an outage begins with asking whose it
      is. Each service gets one owning team, not one person.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>List what runs</strong>, including the small jobs.</li>
      <li><strong>Assign one team</strong> to each.</li>
      <li><strong>Note its importance</strong>, so effort follows risk.</li>
      <li><strong>Map dependencies:</strong> what it needs and who needs it.</li>
      <li>
        <strong>Link its documents</strong>, above all
        <a href={guidePath('decision-records')} class={linkClass}>runbooks</a>.
      </li>
      <li><strong>Review the list</strong> a few times a year.</li>
    </ol>
    <h3>Handing over</h3>
    <p>
      Moving ownership takes more than changing a name. Walk through the runbooks, known problems and open work, let the
      new team handle it with help, and agree the date when they answer alone.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li>
        <strong>Faster <a href={guidePath('blameless-postmortems')} class={linkClass}>incident</a> response.</strong>
      </li>
      <li><strong>Changes reach the people they affect</strong>, through known dependencies.</li>
      <li><strong>Upkeep gets planned</strong> because someone is responsible for it.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Give owners the time and access to do the job.</li>
      <li>Keep each entry short enough to stay true.</li>
      <li>Make "who owns this?" a question with one place to look.</li>
      <li>Retire services nobody needs.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Shared ownership that is nobody's.</strong> "Everyone maintains it" means everyone waits for someone else.
      </li>
      <li>
        <strong>A catalog that goes stale.</strong> Once one entry is wrong, people stop looking. Update it as part of the
        work that changes a service.
      </li>
      <li><strong>Ownership without authority</strong> to change or schedule anything.</li>
      <li><strong>Forgetting handovers</strong> when teams are reorganized.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        The <strong>Service catalog</strong> of an organization, department or team records each service's owning team,
        tier, lifecycle and links.
      </li>
      <li>
        <em>Depends on</em> and <em>Used by</em> are drawn as a graph, and projects, runbooks, work items and releases
        can be linked.
      </li>
      <li><em>Without an owner</em> lists the services no team owns.</li>
    </ul>
    <p>
      Reading the catalog is free. Creating and changing services {planNote ? `is an extra${planNote}` : 'is included'}.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    The service that resizes product pictures fails on a Saturday. Its author left a year ago, and three teams assume it
    belongs to another.
  </p>
  <GuideShot name="team_services" alt="A list of services with their owning teams and tiers">
    A service catalog in Thunderdome.
  </GuideShot>
  <p>
    On Monday it gets an owner, the catalog team, which depends on it most. They write a runbook and list the two teams
    that use it, so the next change reaches them first.
  </p>
{/snippet}
