<script lang="ts">
  import { Plus, X } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { catalogRelatedHref } from './catalogScope';
  import WikiVerifyBadge from '../wiki/WikiVerifyBadge.svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CatalogRelated, CatalogRelatedKind, CatalogRunbook } from '../../types/catalog';
  import type { WikiVerificationStatus } from '../../types/wiki';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the service */
    servicePrefix: string;
    kind: CatalogRelatedKind;
    heading: string;
    related: CatalogRelated[];
    /** which of the related wiki pages are runbooks, with what is known of them */
    runbooks?: CatalogRunbook[];
    /** may link and unlink, which the admins of the owner can */
    canManage: boolean;
    /** reloads the service once something is linked or unlinked */
    changed: () => void;
  }

  let { xfetch, notifications, servicePrefix, kind, heading, related, runbooks = [], canManage, changed }: Props =
    $props();

  const day = (date: string) => new Date(`${date}T00:00:00`).toLocaleDateString();

  let adding = $state(false);
  let search = $state('');
  let candidates = $state<CatalogRelated[]>([]);
  let searched = $state(false);

  function find() {
    xfetch(`${servicePrefix}/candidates/${kind}?q=${encodeURIComponent(search.trim())}`)
      .then(res => res.json())
      .then(result => {
        candidates = result.data;
        searched = true;
      })
      .catch(() => notifications.danger($LL.serviceRelatedError()));
  }

  function open() {
    adding = true;
    search = '';
    searched = false;
    find();
  }

  function add(target: CatalogRelated) {
    xfetch(`${servicePrefix}/related/${kind}`, { method: 'POST', body: { id: target.id } })
      .then(() => {
        notifications.success($LL.serviceRelatedAdded());
        candidates = candidates.filter(candidate => candidate.id !== target.id);
        changed();
      })
      .catch(async error => {
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'CATALOG_RELATED_FULL'
            ? $LL.serviceRelatedFull()
            : code.endsWith('_SUBSCRIPTION_REQUIRED')
              ? $LL.serviceSubscription()
              : $LL.serviceRelatedError(),
        );
      });
  }

  function remove(target: CatalogRelated) {
    xfetch(`${servicePrefix}/related/${kind}/${target.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.serviceRelatedRemoved());
        changed();
      })
      .catch(() => notifications.danger($LL.serviceRelatedError()));
  }
</script>

<section data-testid="service-related-{kind}">
  <div class="mb-2 flex items-center justify-between">
    <h3 class="text-lg font-semibold font-rajdhani uppercase dark:text-white">{heading}</h3>
    {#if canManage}
      <button
        type="button"
        class="inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
        onclick={open}
        data-testid="service-related-add-{kind}"
      >
        <Plus class="h-4 w-4" />
        {$LL.serviceRelatedAdd()}
      </button>
    {/if}
  </div>

  {#if related.length === 0}
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.serviceRelatedNone()}</p>
  {:else}
    <ul class="space-y-1">
      {#each related as target (target.id)}
        {@const href = catalogRelatedHref(kind, target)}
        {@const runbook = runbooks.find(entry => entry.id === target.id)}
        <li class="flex items-center justify-between gap-2" data-testid="service-related-row">
          <span class="min-w-0 break-words">
            {#if target.key}<span class="me-1 text-gray-500 dark:text-gray-400">{target.key}</span>{/if}
            {#if href}
              <a class="text-blue-600 hover:underline dark:text-sky-400" {href}>{target.title}</a>
            {:else}
              {target.title}
            {/if}
            {#if target.detail}<span class="ms-1 text-sm text-gray-500 dark:text-gray-400">{target.detail}</span>{/if}
            {#if runbook}
              <span class="ms-1 text-sm text-gray-500 dark:text-gray-400" data-testid="service-runbook-detail">
                {#if runbook.severity}{runbook.severity.toUpperCase()} · {/if}{runbook.lastTestedOn
                  ? $LL.wikiRunbookTestedOn({ date: day(runbook.lastTestedOn) })
                  : $LL.wikiRunbookNeverTested()}
              </span>
              <WikiVerifyBadge status={runbook.verification as WikiVerificationStatus} />
            {/if}
          </span>
          {#if canManage}
            <button
              type="button"
              class="text-gray-500 hover:text-red-600"
              aria-label="{$LL.serviceRelatedRemove()} {target.title}"
              onclick={() => remove(target)}
              data-testid="service-related-remove"
            >
              <X class="h-4 w-4" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  {#if adding}
    <div class="mt-3 rounded border border-gray-300 p-3 dark:border-gray-700" data-testid="service-related-picker">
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
          aria-label={$LL.serviceRelatedSearch()}
          placeholder={$LL.serviceRelatedSearch()}
        />
        <button type="submit" class="rounded bg-gray-200 px-3 dark:bg-gray-700 dark:text-gray-200">{$LL.search()}</button>
        <button type="button" class="text-gray-500" aria-label={$LL.cancel()} onclick={() => (adding = false)}>
          <X class="h-4 w-4" />
        </button>
      </form>
      {#if searched && candidates.length === 0}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.serviceRelatedCandidatesNone()}</p>
      {/if}
      <ul class="max-h-48 space-y-1 overflow-y-auto">
        {#each candidates as candidate (candidate.id)}
          <li>
            <button
              type="button"
              class="w-full rounded px-2 py-1 text-start hover:bg-gray-100 dark:text-gray-200 dark:hover:bg-gray-700"
              onclick={() => add(candidate)}
              data-testid="service-related-candidate"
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
</section>
