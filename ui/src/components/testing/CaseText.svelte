<script lang="ts">
  import RichText from '../workitem/RichText.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { TestStep } from '../../types/testing';

  interface Props {
    preconditions: string;
    steps: TestStep[];
  }

  let { preconditions, steps }: Props = $props();
</script>

<!-- what a tester follows, of a case as it is now or as a result kept it -->
<div class="space-y-4 dark:text-white">
  {#if preconditions}
    <section>
      <h3 class="mb-1 font-semibold uppercase">{$LL.testPreconditions()}</h3>
      <RichText html={preconditions} testid="test-preconditions-text" />
    </section>
  {/if}
  <section>
    <h3 class="mb-1 font-semibold uppercase">{$LL.testSteps()}</h3>
    {#if !steps.length}
      <p class="text-gray-600 dark:text-gray-400">{$LL.testStepsNone()}</p>
    {/if}
    <ol class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each steps as step, index (index)}
        <li class="grid gap-2 py-2 md:grid-cols-[2rem_1fr_1fr]" data-testid="test-step">
          <span class="font-semibold">{index + 1}.</span>
          <div>
            <h4 class="text-sm text-gray-600 dark:text-gray-400">{$LL.testStepAction()}</h4>
            <RichText html={step.action} />
          </div>
          <div>
            <h4 class="text-sm text-gray-600 dark:text-gray-400">{$LL.testStepExpected()}</h4>
            <RichText html={step.expected} />
          </div>
        </li>
      {/each}
    </ol>
  </section>
</div>
