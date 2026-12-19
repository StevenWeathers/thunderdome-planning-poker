<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';

  import type { ReviewCompletion } from '../../types/reviewCycle';

  interface Props {
    completion: ReviewCompletion;
  }

  let { completion }: Props = $props();

  const cell = 'py-1 pe-3 text-start';
</script>

<section class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" aria-labelledby="cycle-completion">
  <h3 id="cycle-completion" class="mb-2 text-xl font-semibold text-gray-900 dark:text-white">
    {$LL.reviewCompletion()}
  </h3>
  <div class="overflow-x-auto">
    <table class="w-full text-gray-800 dark:text-gray-200">
      <thead>
        <tr class="border-b border-gray-200 dark:border-gray-700">
          <th class={cell} scope="col">{$LL.reviewExportType()}</th>
          <th class={cell} scope="col">{$LL.reviewCompletionSubmitted()}</th>
          <th class={cell} scope="col">{$LL.reviewCompletionDraft()}</th>
          <th class={cell} scope="col">{$LL.reviewCompletionNotStarted()}</th>
          <th class={cell} scope="col">{$LL.reviewOverdueLabel()}</th>
        </tr>
      </thead>
      <tbody>
        {#each completion.types as row (row.type)}
          {@const told = row.type !== 'upward'}
          <tr data-testid="review-completion">
            <th class={cell} scope="row">{reviewTypeName($LL, row.type)}</th>
            <td class={cell}>{row.submitted} / {row.total}</td>
            <td class={cell}>{told ? row.inProgress : '–'}</td>
            <td class={cell}>{told ? row.notStarted : '–'}</td>
            <td class={cell}>{told ? row.overdue : '–'}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
  {#if completion.waiting.length}
    <details class="mt-3 text-gray-800 dark:text-gray-200">
      <summary class="cursor-pointer font-semibold">
        {$LL.reviewCompletionWaiting()} ({completion.waiting.length})
      </summary>
      <ul class="mt-1 space-y-1">
        {#each completion.waiting as person (person.id)}
          <li data-testid="review-waiting">
            {person.name}: {person.count}
            {#if person.overdue}
              <span class="text-sm font-semibold text-red-600 dark:text-red-400">
                · {$LL.reviewOverdueLabel()}
                {person.overdue}
              </span>
            {/if}
          </li>
        {/each}
      </ul>
    </details>
  {/if}
</section>
