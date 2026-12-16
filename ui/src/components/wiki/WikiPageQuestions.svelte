<script lang="ts">
  import { onMount } from 'svelte';
  import { Check } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { WikiQuestionSummary } from '../../types/wiki';

  // The questions asked about a page, shown on it, which are left out when there are none and the person can't ask.
  interface Props {
    /** the API of the wiki, such as /api/teams/{id}/wiki */
    wikiPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    pageId: string;
    canWrite: boolean;
    xfetch: ApiClient;
  }

  let { wikiPath, basePath, pageId, canWrite, xfetch }: Props = $props();

  let questions = $state.raw<WikiQuestionSummary[]>([]);

  onMount(() => {
    xfetch(`${wikiPath}/questions?pageId=${pageId}&limit=10`)
      .then(res => res.json())
      .then(result => (questions = result.data ?? []))
      // a page is shown without them
      .catch(() => {});
  });
</script>

{#if questions.length || canWrite}
  <section class="mt-6 space-y-2" aria-label={$LL.wikiPageQuestions()} data-testid="wiki-page-questions">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-xl font-semibold dark:text-white">{$LL.wikiPageQuestions()}</h2>
      {#if canWrite}
        <a
          class="text-blue-600 hover:underline dark:text-sky-400"
          href="{basePath}/questions?ask=1&page={pageId}"
          data-testid="wiki-page-question-ask"
        >
          {$LL.wikiPageQuestionAsk()}
        </a>
      {/if}
    </div>
    {#if questions.length}
      <ul class="divide-y divide-gray-200 rounded-lg bg-white shadow dark:divide-gray-700 dark:bg-gray-800">
        {#each questions as question (question.id)}
          <li data-testid="wiki-page-question">
            <a
              class="flex flex-wrap items-center gap-2 p-3 hover:bg-gray-100 dark:hover:bg-gray-700"
              href="{basePath}/questions?question={question.id}"
            >
              <span class="break-words font-semibold text-blue-700 dark:text-sky-400">{question.title}</span>
              {#if question.accepted}
                <Check class="h-4 w-4 text-green-600 dark:text-green-400" aria-label={$LL.wikiQuestionAccepted()} />
              {/if}
              <span class="text-sm text-gray-600 dark:text-gray-400">
                {$LL.wikiQuestionAnswerCount({ count: question.answerCount })}
              </span>
            </a>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}
