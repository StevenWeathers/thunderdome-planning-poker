<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="release-planning"
  title="Release Planning and Forecasting"
  intro="Answer “when will it be done?” honestly: slice releases that are worth having, forecast from what really happened, and say when the answer changes."
  {featureEnabled}
  cta={{
    title: 'Ready to plan a release?',
    text: 'Group work into releases, watch its progress and see it on a roadmap.',
    label: 'Plan a release',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: a date and a confidence', content: example }}
>
  {#snippet whatItIs()}
    <p>
      <strong>Release planning</strong> decides what goes out together and roughly when.
      <strong>Forecasting</strong> estimates, from evidence, how likely that is. A plan says what you intend; a forecast
      says what the numbers suggest, with room for being wrong.
    </p>
    <h3>Slices that are useful on their own</h3>
    <p>
      Cut a release so that someone can do something new with it even if nothing else follows. A thin path through the
      whole journey beats one finished layer. <a href={guidePath('story-mapping')} class={linkClass}>Story Mapping</a>
      is a good way to find those paths.
    </p>
    <h3>Reading a confidence level</h3>
    <p>
      "85% confidence by 14 March" means that in 85 of 100 plausible futures the work is done by then, and in 15 it
      isn't. A higher confidence gives a later date. Quote the level with the date, or the date will be heard as a
      promise.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      Plan when there is a goal more than a sprint or two away, when others have to prepare for a launch, or when someone
      asks for a date. Replan whenever scope or pace changes, and on a regular rhythm even when nothing seems to have.
    </p>
    <p>
      Whoever orders the work, the people doing it and those waiting for it each bring something: value, effort and
      deadlines that are real.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Name the goal</strong> of the release in one sentence.</li>
      <li><strong>Slice the work</strong> into what the goal needs and what would be nice.</li>
      <li>
        <strong>Count and size it</strong> roughly. <a href={guidePath('planning-poker')} class={linkClass}>Estimates</a>
        help, and counts of similar sized items often do as well.
      </li>
      <li><strong>Forecast from past throughput</strong>, the items the team actually finished each week.</li>
      <li><strong>Share a range</strong> and what it assumes.</li>
      <li><strong>Look again every week or two</strong>, and cut scope or move the date while there is time.</li>
    </ol>
    <h3>Roadmaps</h3>
    <p>
      A roadmap shows releases and larger pieces of work over time. Be precise about the near ones and loose about the
      far ones, and treat it as a current view rather than a contract.
    </p>
    <h3>Changing the plan</h3>
    <p>
      Say what changed, what it does to the date or the scope, and what choice is now open. Early news with options is
      far easier to take than late news without them.
    </p>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Others can prepare</strong> without pretending to more certainty than exists.</li>
      <li><strong>Trade-offs happen early</strong>, when cutting scope is still cheap.</li>
      <li><strong>Value arrives sooner</strong> from small releases than from one large one.</li>
      <li><strong>Teams are protected</strong> from dates chosen without them.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>Give a date with its confidence, or a range.</li>
      <li>Keep a list of what you would cut first.</li>
      <li>Forecast from the same team's recent work, not another's.</li>
      <li>Count the unfinished and the newly found work, since scope usually grows.</li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li>
        <strong>Single date promises.</strong> One date with no range hides the risk until the day it is missed.
      </li>
      <li>
        <strong>Treating estimates as commitments.</strong> Do that once and every later estimate is padded.
      </li>
      <li><strong>Never replanning.</strong> A plan made months ago describes a team and a scope that have moved on.</li>
      <li><strong>Releases that only work together</strong>, so nothing is useful until everything is.</li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ol>
      <li>
        <strong>Create releases</strong> on a project's <em>Releases</em> page, with target dates, and put work items in
        them. Progress and overdue releases show there.
      </li>
      <li>
        <strong>Forecast</strong> on the <em>Reports</em> page: when the open items of an upcoming release will be done,
        or how many will be by a date, at 50, 70, 85 and 95% confidence. It needs at least five finished items.
      </li>
      <li><strong>Watch the release burnup</strong>, which shows work added as well as work done.</li>
      <li>
        <strong>Draw a roadmap</strong> of releases and work items for a project, team, department or organization.
      </li>
      <li>
        <strong>Say what shipped</strong> in the release notes on a release's page. Project admins write them, at any
        time; <em>Start from work items</em> adds the titles of what was delivered, ready to rewrite for the people who
        will read them.
      </li>
      <li>
        <strong>Publish them</strong> once the release is released. They appear under <em>What's new</em> on the
        project's public feedback portal, with the ideas linked to the release or its work items, and those ideas link
        back. Publish them as you release, and the emails telling followers their idea shipped link to the notes.
      </li>
    </ol>
    <p>
      Releases, reports, forecasts, roadmaps and writing release notes are free. Publishing them is paid, as the feedback
      portal is.
    </p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team has 30 items left for a release that lets customers reorder in one step. It has finished four to eight items a
    week for two months. Its forecast says five weeks at 50% confidence and seven at 85%.
  </p>
  <GuideShot name="team_roadmap" alt="A roadmap with work and releases drawn as bars over time">
    A roadmap in Thunderdome.
  </GuideShot>
  <p>
    The team tells the business "seven weeks, or five if we drop gift orders", and looks again in a fortnight. Choosing
    is now the business's job, with the facts in front of it.
  </p>
{/snippet}
