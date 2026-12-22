<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
</script>

<GuideLayout
  slug="tech-debt"
  title="Managing Tech Debt"
  intro="Shortcuts can be a fair trade, as long as you know what you borrowed, what it costs and when you will pay it back."
  {featureEnabled}
  cta={{
    title: 'Ready to see your debt?',
    text: 'Flag it on the work you already track, and watch its share over time.',
    label: 'Track tech debt',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: one fragile job', content: example }}
>
  {#snippet whatItIs()}
    <p>
      <strong>Tech debt</strong> is work in the system that makes later work slower or riskier. The term, from Ward
      Cunningham, compares it to borrowing: you gain speed now and pay interest until you repay.
    </p>
    <h3>What it is and isn't</h3>
    <ul>
      <li>
        <strong>It is:</strong> a design that no longer fits, missing tests around risky code, an outdated dependency, a
        manual step that should be automatic.
      </li>
      <li><strong>It isn't:</strong> a bug users see, a missing feature, or code someone would have written otherwise.</li>
    </ul>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Record it when you take a shortcut or trip over one. Review the list when planning. Developers know where the
      interest is paid; whoever orders the work needs to hear it in terms of speed and risk.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Record it</strong> where other work lives, not in a side list.</li>
      <li>
        <strong>Note its cost:</strong> what is slower or riskier, how often you meet it, and roughly what repaying
        takes.
      </li>
      <li><strong>Rank by interest</strong>. Ugly code that nobody touches costs little.</li>
      <li><strong>Make it visible</strong> to stakeholders: "each new payment method takes two weeks longer".</li>
      <li><strong>Choose how to pay.</strong></li>
    </ol>
    <h3>Set aside capacity, or a dedicated effort?</h3>
    <ul>
      <li>
        <strong>A steady share</strong>, often around a fifth of each sprint, keeps debt from building and needs no
        special case.
      </li>
      <li>
        <strong>A dedicated effort</strong> suits a large piece that can't be done in slices. Give it a goal and a way to
        tell it worked.
      </li>
      <li><strong>Repay as you pass:</strong> improve what you are already changing.</li>
    </ul>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Delivery stays predictable</strong> instead of slowly grinding down.</li>
      <li><strong>Fewer surprises</strong> from the parts everyone avoids.</li>
      <li><strong>Trade-offs are made openly</strong>, not by each developer alone.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Write what happens if it is left, in plain words.</li>
      <li>Delete entries that no longer matter.</li>
      <li>Watch the share of delivered work and of the backlog that is debt.</li>
      <li>Add it to the Definition of Done: no new shortcut without a note.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li><strong>A list that only grows.</strong> Recording without repaying is just bookkeeping for complaints.</li>
      <li>
        <strong>Rewriting instead of repaying.</strong> A rewrite runs for months, delivers nothing until the end, and
        often rebuilds old problems.
      </li>
      <li><strong>Calling every dislike debt</strong>, until the word means nothing.</li>
      <li><strong>Hiding the work</strong> inside feature estimates, so its cost is never seen.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>Tick <strong>Tech debt</strong> on any work item, and rate its impact and effort if you wish.</li>
      <li>Filter the list or board to debt, or to everything else.</li>
      <li>
        The <em>Tech debt</em> report shows its share of delivered work and of the open backlog by month, how old the
        open debt is, and the oldest items.
      </li>
    </ul>
    <p>Flagging and reporting tech debt is free.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A nightly job that sends receipts fails about once a week, and someone spends an hour restarting it. The team flags it
    with high impact and low effort.
  </p>
  <GuideShot name="tech_debt_guide" alt="A project's tech debt report with the open debt and its age">
    The tech debt report in Thunderdome.
  </GuideShot>
  <p>
    An hour a week is a working week a year, and the fix takes three days. Put that way, the product owner moves it into
    the next sprint.
  </p>
{/snippet}
