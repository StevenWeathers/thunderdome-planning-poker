<script lang="ts">
  import { onMount } from 'svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import { categoryLabel } from './agreement';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { AgreementChange, AgreementVersion } from '../../types/agreement';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the agreement */
    api: string;
  }

  let { xfetch, notifications, api }: Props = $props();

  const pageSize = 10;

  let versions = $state<AgreementVersion[]>([]);
  let total = $state(0);

  function loadMore() {
    xfetch(`${api}/versions?limit=${pageSize}&offset=${versions.length}`)
      .then(res => res.json())
      .then(result => {
        // a version made since the first page moves the others down, which are not shown twice
        const shown = new Set(versions.map(version => version.version));
        versions = [...versions, ...result.data.filter((version: AgreementVersion) => !shown.has(version.version))];
        total = result.meta.count;
      })
      .catch(() => notifications.danger($LL.agreementHistoryError()));
  }

  onMount(loadMore);

  const formatTime = (value: string) =>
    new Date(value).toLocaleString($locale, { dateStyle: 'medium', timeStyle: 'short' });

  const kindLabel = (kind: AgreementChange['kind']) =>
    ({
      added: $LL.agreementAdded(),
      changed: $LL.agreementChangedLabel(),
      removed: $LL.agreementRemoved(),
    })[kind];
  const kindClasses = {
    added: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    changed: 'bg-yellow-100 text-yellow-900 dark:bg-yellow-900 dark:text-yellow-100',
    removed: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
  };
</script>

{#snippet value(before: string | undefined, after: string)}
  {#if before !== undefined && before !== after}
    {#if before}<del class="text-red-700 dark:text-red-400">{before}</del>{/if}
    {#if after}<ins class="text-green-700 no-underline dark:text-green-400">{after}</ins>{/if}
  {:else}
    {after}
  {/if}
{/snippet}

<ol class="mt-4 space-y-5" data-testid="agreement-versions">
  {#each versions as version (version.version)}
    <li class="border-s-4 border-indigo-400 ps-4 dark:border-indigo-600" data-testid="agreement-version-{version.version}">
      <p class="font-semibold dark:text-white">
        {$LL.agreementVersionBy({
          version: version.version,
          name: version.createdBy?.name ?? $LL.commentDeletedUser(),
          date: formatTime(version.createdAt),
        })}
      </p>
      {#if version.note}
        <p class="break-words italic text-gray-700 dark:text-gray-300">{version.note}</p>
      {/if}
      <ul class="mt-2 space-y-2">
        {#each version.changes as change (change.kind + change.item.id)}
          <li class="text-gray-700 dark:text-gray-300" data-testid="agreement-change">
            <span class="me-2 rounded px-2 py-0.5 text-xs font-semibold {kindClasses[change.kind]}">
              {kindLabel(change.kind)}
            </span>
            <span class="break-words font-semibold">{@render value(change.before?.title, change.item.title)}</span>
            <span class="text-sm">
              · {@render value(
                change.before && categoryLabel($LL, change.before.category),
                categoryLabel($LL, change.item.category),
              )}
            </span>
            {#if change.item.text || change.before?.text}
              <p class="mt-1 whitespace-pre-wrap break-words text-sm">{@render value(change.before?.text, change.item.text)}</p>
            {/if}
          </li>
        {:else}
          <li class="text-gray-600 dark:text-gray-400">{$LL.agreementReordered()}</li>
        {/each}
      </ul>
    </li>
  {/each}
</ol>
{#if versions.length < total}
  <div class="mt-4">
    <HollowButton onClick={loadMore} testid="agreement-history-more">{$LL.agreementHistoryMore()}</HollowButton>
  </div>
{/if}
