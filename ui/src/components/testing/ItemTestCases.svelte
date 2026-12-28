<script lang="ts">
  import { untrack } from 'svelte';
  import { FlaskConical, X } from '@lucide/svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TestCaseSummary } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    projectId: string;
    itemId: string;
    readOnly?: boolean;
  }

  let { xfetch, notifications, projectPrefix, projectId, itemId, readOnly = false }: Props = $props();

  let linked = $state<TestCaseSummary[]>([]);
  // the cases that could be linked, read when the list is first opened
  let all = $state<TestCaseSummary[] | null>(null);
  let chosen = $state('');
  // only the answer to the latest request is used
  let latest = 0;

  const offered = $derived((all ?? []).filter(testCase => !linked.some(other => other.id === testCase.id)));
  const failed = () => notifications.danger($LL.testLinkError());
  const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

  function load() {
    const request = ++latest;

    data(`/items/${itemId}/test-cases`)
      .then(result => {
        if (request === latest) {
          linked = result.data;
        }
      })
      .catch(failed);
  }

  function readCases() {
    if (!all) {
      data('/test-cases')
        .then(result => (all = result.data))
        .catch(failed);
    }
  }

  function link() {
    const caseId = chosen;
    chosen = '';
    if (!caseId) {
      return;
    }
    xfetch(`${projectPrefix}/test-cases/${caseId}/items`, { method: 'POST', body: { itemId } })
      .then(load)
      .catch(failed);
  }

  function unlink(testCase: TestCaseSummary) {
    xfetch(`${projectPrefix}/test-cases/${testCase.id}/items/${itemId}`, { method: 'DELETE' })
      .then(load)
      .catch(failed);
  }

  $effect(() => {
    itemId;
    untrack(() => {
      linked = [];
      all = null;
      load();
    });
  });
</script>

<!-- nothing is shown to those who can't link a case when there is none -->
{#if linked.length || !readOnly}
  <section class="mt-8" aria-labelledby="item-test-cases-heading" data-testid="item-test-cases">
    <h2 id="item-test-cases-heading" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.testCases()}
    </h2>
    <ul class="space-y-1">
      {#each linked as testCase (testCase.id)}
        <li class="flex items-center gap-2" data-testid="item-test-case">
          <FlaskConical class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
          <a
            class="min-w-0 break-words text-blue-600 hover:underline dark:text-sky-400"
            href="{appRoutes.projects}/{projectId}/tests/{testCase.id}"
          >
            {testCase.title}
          </a>
          {#if testCase.archivedAt}
            <span class="text-sm text-gray-500 dark:text-gray-400">{$LL.testCaseArchived()}</span>
          {/if}
          {#if !readOnly}
            <button
              type="button"
              class="rounded p-1 text-gray-500 hover:text-red-700 dark:hover:text-red-300"
              aria-label={$LL.testUnlink({ name: testCase.title })}
              onclick={() => unlink(testCase)}
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
    {#if !readOnly}
      <div class="mt-2" role="group" onfocusin={readCases} onpointerenter={readCases}>
        <SelectInput bind:value={chosen} onchange={link} aria-label={$LL.testLinkCase()} data-testid="item-test-link">
          <option value="">{$LL.testLinkCase()}</option>
          {#each offered as testCase (testCase.id)}
            <option value={testCase.id}>{testCase.title}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
  </section>
{/if}
