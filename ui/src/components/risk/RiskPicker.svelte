<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus } from '@lucide/svelte';

  import RiskForm from './RiskForm.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { bandClasses } from './riskLabels';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Risk } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner, whose register and those below it offer the risks */
    apiPrefix: string;
    /** told of the IDs of the risks picked */
    onChange: (riskIds: string[]) => void;
  }

  let { xfetch, notifications, apiPrefix, onChange }: Props = $props();

  let risks = $state.raw<Risk[] | null>(null);
  let chosen = $state.raw<string[]>([]);
  let canAdd = $state(false);
  let adding = $state(false);

  function choose(ids: string[]) {
    chosen = ids;
    onChange(ids);
  }

  function added(risk: Risk) {
    adding = false;
    risks = [risk, ...(risks ?? [])];
    choose([...chosen, risk.id]);
  }

  onMount(() => {
    // nothing is checked yet, whatever was picked while it was open before
    onChange([]);
    xfetch(`${apiPrefix}/risks?state=open`)
      .then(res => res.json())
      .then(result => {
        risks = result.data.risks;
        canAdd = result.data.canAdd;
      })
      .catch(() => notifications.danger($LL.linkedRiskError()));
  });
</script>

{#if risks}
  <fieldset data-testid="risk-picker">
    <legend class="mb-2 font-bold text-gray-700 dark:text-gray-400">{$LL.riskPicker()}</legend>
    {#if risks.length === 0}
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.riskPickerNone()}</p>
    {/if}
    <ul class="max-h-40 space-y-1 overflow-y-auto">
      {#each risks as risk (risk.id)}
        <li>
          <label class="flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
            <input
              type="checkbox"
              checked={chosen.includes(risk.id)}
              onchange={event =>
                choose(event.currentTarget.checked ? [...chosen, risk.id] : chosen.filter(id => id !== risk.id))}
            />
            <span class="rounded px-2 py-0.5 text-sm font-semibold {bandClasses[risk.band]}">{risk.score}</span>
            <span class="min-w-0 break-words" dir="auto">{risk.title}</span>
          </label>
        </li>
      {/each}
    </ul>
    {#if canAdd}
      <button
        type="button"
        class="mt-2 inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
        onclick={() => (adding = true)}
      >
        <Plus class="h-4 w-4" aria-hidden="true" />
        {$LL.riskAdd()}
      </button>
    {/if}
  </fieldset>
{/if}

{#if adding}
  <!-- the form of the new risk is within the one picking it, which its submit must not reach -->
  <div onsubmit={event => event.stopPropagation()}>
    <RiskForm {apiPrefix} {xfetch} {notifications} onClose={() => (adding = false)} onSaved={added} />
  </div>
{/if}
