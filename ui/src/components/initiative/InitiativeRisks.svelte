<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, X } from '@lucide/svelte';

  import RiskRefLink from '../risk/RiskRefLink.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { bandClasses } from '../risk/riskLabels';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RiskRef } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the initiative, whose register and those below it offer the risks */
    apiPrefix: string;
    initiativeId: string;
    canManage: boolean;
  }

  let { xfetch, notifications, apiPrefix, initiativeId, canManage }: Props = $props();

  const prefix = $derived(`${apiPrefix}/initiatives/${initiativeId}/risks`);
  let risks = $state.raw<RiskRef[] | null>(null);
  let open = $state.raw<RiskRef[] | null>(null);
  const candidates = $derived(open?.filter(risk => !risks?.some(linked => linked.id === risk.id)) ?? null);

  const failed = () => notifications.danger($LL.linkedRiskError());

  function load() {
    return xfetch(prefix)
      .then(res => res.json())
      .then(result => {
        risks = result.data;
      })
      .catch(failed);
  }

  function openPicker() {
    xfetch(`${apiPrefix}/risks?state=open`)
      .then(res => res.json())
      .then(result => {
        open = result.data.risks;
      })
      .catch(failed);
  }

  function link(risk: RiskRef) {
    xfetch(prefix, { method: 'POST', body: { riskId: risk.id } })
      .then(load)
      .catch(failed);
  }

  function unlink(risk: RiskRef) {
    xfetch(`${prefix}/${risk.id}`, { method: 'DELETE' }).then(load).catch(failed);
  }

  onMount(() => {
    load();
  });
</script>

{#if risks}
  <section aria-labelledby="initiative-risks-heading" data-testid="initiative-risks">
    <div class="mb-2 flex items-center justify-between">
      <h3 id="initiative-risks-heading" class="text-xl font-semibold dark:text-white">{$LL.linkedRisks()}</h3>
      {#if canManage}
        <button
          type="button"
          class="inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
          onclick={openPicker}
          data-testid="initiative-risk-add"
        >
          <Plus class="h-4 w-4" aria-hidden="true" />
          {$LL.linkedRiskAdd()}
        </button>
      {/if}
    </div>

    {#if candidates}
      <div class="mb-3 rounded border border-gray-300 p-3 dark:border-gray-700">
        {#if candidates.length === 0}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.linkedRiskCandidatesNone()}</p>
        {/if}
        <ul class="max-h-48 space-y-1 overflow-y-auto">
          {#each candidates as candidate (candidate.id)}
            <li>
              <button
                type="button"
                class="flex w-full items-center gap-2 rounded px-2 py-1 text-start hover:bg-gray-100 dark:text-gray-200 dark:hover:bg-gray-700"
                onclick={() => link(candidate)}
                data-testid="risk-candidate"
              >
                <span class="rounded px-2 py-0.5 text-sm font-semibold {bandClasses[candidate.band]}">
                  {candidate.score}
                </span>
                <span class="min-w-0 break-words" dir="auto">{candidate.title}</span>
              </button>
            </li>
          {/each}
        </ul>
      </div>
    {/if}

    {#if risks.length === 0}
      <p class="text-gray-600 dark:text-gray-400">{$LL.linkedRisksNone()}</p>
    {/if}
    <ul class="space-y-2">
      {#each risks as risk (risk.id)}
        <li class="flex items-center justify-between gap-2 rounded-lg bg-white p-3 shadow dark:bg-gray-800">
          <RiskRefLink {risk} />
          {#if canManage}
            <button
              type="button"
              class="text-gray-500 hover:text-red-600 dark:text-gray-400 dark:hover:text-red-400"
              aria-label={$LL.linkedRiskRemove({ title: risk.title })}
              onclick={() => unlink(risk)}
            >
              <X class="h-4 w-4" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  </section>
{/if}
