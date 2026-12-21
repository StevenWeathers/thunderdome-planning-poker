<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureWiki;
</script>

<GuideLayout
  slug="decision-records"
  title="Decision Records and Team Documentation"
  intro="Keep why you decided, not only what, and keep the pages people rely on current and easy to find."
  {featureEnabled}
  cta={{
    title: 'Ready to write it down?',
    text: 'Every team and project has a wiki, with templates for records and runbooks.',
    label: 'Go to your teams',
    href: appRoutes.teams,
  }}
  example={{ title: 'A worked example: choosing a payment provider', content: example }}
>
  {#snippet whatItIs()}
    <p>
      A <strong>decision record</strong> is a short page about one decision: its context, what was chosen, what else was
      considered and what follows from it.
    </p>
    <h3>Other documents a team needs</h3>
    <ul>
      <li><strong>Runbooks:</strong> the steps for a known problem, written to be followed under stress.</li>
      <li><strong>Working documents:</strong> how to set up, how to release, who to ask.</li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Record a decision that is costly to reverse, that people disagreed about, or that someone will ask about in a year.
      The person driving it writes it, and those affected comment before it is accepted.
    </p>
  {/snippet}

  {#snippet process()}
    <h3>Writing a decision record</h3>
    <ol>
      <li><strong>Context:</strong> the problem and the forces at play.</li>
      <li><strong>Decision:</strong> what you will do, in one or two sentences.</li>
      <li><strong>Options:</strong> what else you weighed, and why not.</li>
      <li><strong>Consequences:</strong> good and bad, including what you now have to do.</li>
      <li><strong>Status and date:</strong> proposed, accepted, rejected, deprecated or superseded.</li>
    </ol>
    <h3>Keeping pages current</h3>
    <ul>
      <li><strong>Give each page an owner.</strong></li>
      <li><strong>Link it from the work</strong> it concerns, so readers arrive when they need it.</li>
      <li><strong>Check it on a schedule</strong>, and test runbooks by using them.</li>
      <li><strong>Delete or archive</strong> what is wrong. A stale page is worse than none.</li>
    </ul>
    <h3>Superseding, not rewriting</h3>
    <p>
      When a decision changes, write a new record that replaces the old one and keep both. The history explains how you
      got here.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Settled questions stay settled</strong>, or are reopened knowing the reasons.</li>
      <li><strong>Newcomers understand</strong> the odd looking choices.</li>
      <li><strong>Knowledge survives</strong> people leaving.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Keep a record to a page.</li>
      <li>Write it while deciding, not months later.</li>
      <li>Put the conclusion first.</li>
      <li>Keep one home for each fact and link to it.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Documents nobody can find.</strong> Spread over drives, chats and inboxes, they might as well not exist.
      </li>
      <li>
        <strong>Rewriting history instead of superseding a record.</strong> The old reasoning vanishes and the same
        mistake is open again.
      </li>
      <li><strong>Documenting everything</strong>, so the important pages drown.</li>
      <li><strong>No owner</strong>, so nobody notices a page has gone wrong.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        Start a page from the <strong>Decision record (ADR)</strong> template. Records are numbered, have a status, can
        supersede one another and are listed in the <em>Decisions</em> log.
      </li>
      <li>
        <strong>Runbooks</strong> have a severity, a tested date and linked services, with steps to tick off.
      </li>
      <li>Writing a work item's key in a page links the two.</li>
      <li>Pages keep their history, and can be verified so readers know whether to trust them.</li>
    </ul>
    <p>The wiki, decision records and runbooks are free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team picks between two payment providers. One is cheaper, the other supports the countries the business plans to
    enter.
  </p>
  <GuideShot name="project_wiki" alt="A project wiki page with a tree of pages and the text of a decision">
    A decision in a project's wiki in Thunderdome.
  </GuideShot>
  <p>
    The record says they chose the second, accepting higher fees for the reach. A year later the plans change, and a new
    record supersedes it. Both stay, and nobody has to guess why.
  </p>
{/snippet}
