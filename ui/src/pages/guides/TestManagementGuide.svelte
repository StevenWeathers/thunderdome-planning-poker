<script lang="ts">
  import GuideLayout from '../../components/guides/GuideLayout.svelte';
  import GuideShot from '../../components/guides/GuideShot.svelte';
  import { guidePath } from '../../components/guides/guides';
  import { AppConfig, appRoutes } from '../../config';

  const featureEnabled: boolean = !!AppConfig.FeatureProject;
  const linkClass = 'text-indigo-600 dark:text-indigo-400 hover:underline';
</script>

<GuideLayout
  slug="test-management"
  title="Test Management"
  intro="Write the checks once, run them before each release, and see which requirements are proven."
  {featureEnabled}
  cta={{
    title: 'Ready to check the next release?',
    text: 'Keep test cases, plans and results beside the work they check.',
    label: 'Manage tests',
    href: appRoutes.projects,
  }}
  example={{ title: 'A worked example: shipping passkey sign in', content: example }}
>
  {#snippet whatItIs()}
    <p>
      <strong>Test management</strong> is keeping track of what has to be checked, what was checked and what came of it. A
      <strong>test case</strong> is one check: what must be true beforehand, the steps to take and what should happen. A
      <strong>test plan</strong> is the set of cases to run for something, such as a release, and a
      <strong>test run</strong> is one pass through a plan on a particular build.
    </p>
  {/snippet}

  {#snippet whenAndWho()}
    <p>
      It earns its keep where the same checks have to be repeated, or someone has to show they were made: before a
      release, after a risky change, or for a customer or an auditor.
    </p>
    <p>
      Testing is the whole team's job. Testers often lead, developers know where it is likely to break, and whoever wrote
      the requirement knows what "works" means.
    </p>
  {/snippet}

  {#snippet process()}
    <ol>
      <li><strong>Write cases with the requirement</strong>, before the code. Arguing about expected results is cheap.</li>
      <li><strong>Link each case</strong> to what it checks, so that gaps show.</li>
      <li><strong>Plan the run</strong>: the cases that matter for this change, not every case there is.</li>
      <li><strong>Run it on a named build</strong> and record each result, with a note when it isn't a pass.</li>
      <li><strong>Raise bugs</strong> for failures, fix them and run the failed cases again.</li>
      <li><strong>Decide</strong>: ship, fix or accept the risk, knowing what was and wasn't checked.</li>
      <li><strong>Prune</strong>: update cases that changed and archive those that no longer matter.</li>
    </ol>
  {/snippet}

  {#snippet why()}
    <ul>
      <li><strong>Nothing rests on memory</strong>: a new teammate can run the same checks.</li>
      <li><strong>Release decisions have evidence</strong> behind them.</li>
      <li><strong>Regressions are caught</strong> by checks that once found nothing.</li>
    </ul>
  {/snippet}

  {#snippet bestPractices()}
    <ul>
      <li>One case checks one thing, and its title says what.</li>
      <li>Write expected results that two people would judge the same way.</li>
      <li>Automate the checks a machine can make, and keep people for the ones needing judgement.</li>
      <li>Spend the most where failure would hurt the most.</li>
      <li>
        Make "tests passed" part of your
        <a href={guidePath('team-agreements')} class={linkClass}>definition of done</a>.
      </li>
    </ul>
  {/snippet}

  {#snippet pitfalls()}
    <ul>
      <li><strong>Cases nobody maintains</strong>, which fail for reasons that aren't bugs.</li>
      <li><strong>Counting cases</strong> as if more meant safer.</li>
      <li><strong>Testing at the end</strong>, when there is no time to fix what is found.</li>
      <li><strong>Reading "not run" as "passed".</strong></li>
    </ul>
  {/snippet}

  {#snippet inThunderdome()}
    <ul>
      <li>
        A project admin turns on <strong>Tests</strong> among the features in the project's settings. It is off until then.
      </li>
      <li>
        <strong>Cases</strong> have preconditions, steps with expected results, a priority and labels, and are kept in
        folders. They can be linked to work items.
      </li>
      <li>
        <strong>Plans</strong> can belong to a release or a sprint. Each <strong>run</strong> names its build and
        environment, cases can be assigned, and each result is Passed, Failed, Blocked or Skipped, with the case as it
        read at the time. Closing a run locks it.
      </li>
      <li>On a failed result, <em>Create bug</em> or link an existing one. Nothing is raised on its own.</li>
      <li>
        <em>Traceability</em> shows whether the cases of each requirement passed, and flags those edited since. A
        requirement with cases counts as verified only when all of them passed.
      </li>
      <li>Release and sprint pages sum up the results of their plans.</li>
      <li>Thunderdome records results. It doesn't run tests.</li>
    </ul>
    <p>Tests are free. Attaching files needs a subscription, as do images beyond a project's free allowance.</p>
  {/snippet}
</GuideLayout>

{#snippet example()}
  <p>
    A team adds passkeys. While agreeing the requirement they write three cases: signing in with a registered passkey,
    rejecting an unknown one and removing one. All three go in a plan for the release.
  </p>
  <GuideShot name="test_management_guide" alt="A test run with its build, result counts and the result of each case">
    A test run in Thunderdome.
  </GuideShot>
  <p>
    On the release candidate, rejecting an unknown passkey leaves a blank page. The tester records the failure and raises
    a bug from it. After the fix a second run passes, and the team ships knowing what was checked and on which build.
  </p>
{/snippet}
