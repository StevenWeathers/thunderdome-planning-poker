<script lang="ts">
  import { Plus, X } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { objectiveRelatedHref } from './objectiveScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { KeyResultDetail, ObjectiveRelated } from '../../types/objective';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the objective */
    objectivePrefix: string;
    keyResult: KeyResultDetail;
    /** may link and unlink, which the admins of the owner can */
    canManage: boolean;
    /** reloads the objective once something is linked or unlinked */
    changed: () => void;
  }

  let { xfetch, notifications, objectivePrefix, keyResult, canManage, changed }: Props = $props();

  const prefix = $derived(`${objectivePrefix}/key-results/${keyResult.id}`);
  let adding = $state(false);
  let search = $state('');
  let candidates = $state<ObjectiveRelated[]>([]);
  let searched = $state(false);

  function find() {
    xfetch(`${prefix}/candidates?q=${encodeURIComponent(search.trim())}`)
      .then(res => res.json())
      .then(result => {
        candidates = result.data;
        searched = true;
      })
      .catch(() => notifications.danger($LL.keyResultLinkError()));
  }

  function open() {
    adding = true;
    search = '';
    searched = false;
    find();
  }

  function add(target: ObjectiveRelated) {
    xfetch(`${prefix}/related`, { method: 'POST', body: { id: target.id } })
      .then(() => {
        notifications.success($LL.keyResultLinked());
        candidates = candidates.filter(candidate => candidate.id !== target.id);
        changed();
      })
      .catch(async error => {
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'OBJECTIVE_RELATED_FULL'
            ? $LL.keyResultLinkFull()
            : code.endsWith('_SUBSCRIPTION_REQUIRED')
              ? $LL.objectiveSubscription()
              : $LL.keyResultLinkError(),
        );
      });
  }

  function remove(target: ObjectiveRelated) {
    xfetch(`${prefix}/related/${target.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.keyResultUnlinked());
        changed();
      })
      .catch(() => notifications.danger($LL.keyResultLinkError()));
  }
</script>

<div class="mt-3" data-testid="key-result-work">
  {#if keyResult.linked.length === 0 && keyResult.hiddenCount === 0}
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.keyResultWorkNone()}</p>
  {/if}
  <ul class="space-y-1">
    {#each keyResult.linked as target (target.id)}
      {@const href = objectiveRelatedHref(keyResult.source, target)}
      <li class="flex items-center justify-between gap-2 text-sm" data-testid="key-result-work-row">
        <span class="min-w-0 break-words">
          {#if target.key}<span class="me-1 text-gray-500 dark:text-gray-400">{target.key}</span>{/if}
          {#if href}
            <a class="text-blue-600 hover:underline dark:text-sky-400" {href}>{target.title}</a>
          {:else}
            {target.title}
          {/if}
          {#if target.detail}<span class="ms-1 text-gray-500 dark:text-gray-400">{target.detail}</span>{/if}
        </span>
        <span class="flex shrink-0 items-center gap-2 text-gray-600 dark:text-gray-400">
          {$LL.keyResultWorkDone({ done: target.done, total: target.total })}
          {#if canManage}
            <button
              type="button"
              class="hover:text-red-600"
              aria-label="{$LL.keyResultUnlink()} {target.title}"
              onclick={() => remove(target)}
              data-testid="key-result-unlink"
            >
              <X class="h-4 w-4" />
            </button>
          {/if}
        </span>
      </li>
    {/each}
  </ul>
  {#if keyResult.hiddenCount > 0}
    <p class="mt-1 text-sm italic text-gray-600 dark:text-gray-400" data-testid="key-result-hidden">
      {$LL.keyResultHidden({ count: keyResult.hiddenCount })}
    </p>
  {/if}

  {#if canManage && keyResult.source !== 'manual'}
    <button
      type="button"
      class="mt-2 inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
      onclick={open}
      data-testid="key-result-link"
    >
      <Plus class="h-4 w-4" />
      {$LL.keyResultLink()}
    </button>
  {/if}

  {#if adding}
    <div class="mt-3 rounded border border-gray-300 p-3 dark:border-gray-700" data-testid="key-result-picker">
      <form
        class="mb-2 flex gap-2"
        onsubmit={event => {
          event.preventDefault();
          find();
        }}
      >
        <input
          class="w-full rounded border border-gray-300 bg-white px-3 py-1 text-gray-700 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
          bind:value={search}
          aria-label={$LL.keyResultLinkSearch()}
          placeholder={$LL.keyResultLinkSearch()}
        />
        <button type="submit" class="rounded bg-gray-200 px-3 dark:bg-gray-700 dark:text-gray-200">{$LL.search()}</button>
        <button type="button" class="text-gray-500" aria-label={$LL.cancel()} onclick={() => (adding = false)}>
          <X class="h-4 w-4" />
        </button>
      </form>
      {#if searched && candidates.length === 0}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.keyResultCandidatesNone()}</p>
      {/if}
      <ul class="max-h-48 space-y-1 overflow-y-auto">
        {#each candidates as candidate (candidate.id)}
          <li>
            <button
              type="button"
              class="w-full rounded px-2 py-1 text-start hover:bg-gray-100 dark:text-gray-200 dark:hover:bg-gray-700"
              onclick={() => add(candidate)}
              data-testid="key-result-candidate"
            >
              {#if candidate.key}<span class="me-1 text-gray-500 dark:text-gray-400">{candidate.key}</span>{/if}
              {candidate.title}
              {#if candidate.detail}<span class="ms-1 text-sm text-gray-500">{candidate.detail}</span>{/if}
            </button>
          </li>
        {/each}
      </ul>
    </div>
  {/if}
</div>
