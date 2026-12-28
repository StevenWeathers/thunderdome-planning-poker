<script lang="ts">
  import { onMount } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Risk, RiskSource } from '../../types/risk';

  interface Props {
    risk: Risk;
    apiPrefix: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    onClose: () => void;
    onMoved: () => void;
  }

  let { risk, apiPrefix, xfetch, notifications, onClose, onMoved }: Props = $props();

  let targets = $state.raw<RiskSource[] | null>(null);
  let choice = $state('');
  let saving = $state(false);

  const kindLabels = $derived({
    organization: $LL.organization(),
    department: $LL.department(),
    team: $LL.team(),
    project: $LL.project(),
  });
  const value = (target: RiskSource) => `${target.kind}:${target.id}`;
  const linksRemoved = $derived(targets?.find(t => value(t) === choice)?.linksRemoved ?? 0);
  const labelsRemoved = $derived(targets?.find(t => value(t) === choice)?.labelsRemoved ?? 0);

  const initiativesRemoved = $derived(targets?.find(t => value(t) === choice)?.initiativesRemoved ?? 0);

  function onSubmit(event: Event) {
    event.preventDefault();
    const [kind, id] = choice.split(':');
    saving = true;

    xfetch(`${apiPrefix}/risks/${risk.id}/move`, { method: 'POST', body: { kind, id } })
      .then(() => {
        notifications.success($LL.riskMoved());
        onMoved();
      })
      .catch(() => {
        saving = false;
        notifications.danger($LL.riskMoveError());
      });
  }

  onMount(() => {
    xfetch(`${apiPrefix}/risks/${risk.id}/move-targets`)
      .then(res => res.json())
      .then(result => {
        targets = result.data ?? [];
      })
      .catch(() => notifications.danger($LL.riskMoveError()));
  });
</script>

<Modal closeModal={onClose} ariaLabel={$LL.riskMove()} widthClasses="md:w-1/2 lg:w-1/3">
  <form onsubmit={onSubmit} name="riskMove" class="space-y-4 text-gray-800 dark:text-gray-200">
    {#if targets && targets.length === 0}
      <p>{$LL.riskMoveNone()}</p>
    {:else if targets}
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="riskMoveTo">{$LL.riskMoveTo()}</label>
        <SelectInput bind:value={choice} id="riskMoveTo" name="riskMoveTo">
          <option value="" disabled></option>
          {#each targets as target (target.id)}
            <option value={value(target)}>{kindLabels[target.kind]}: {target.name}</option>
          {/each}
        </SelectInput>
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">{$LL.riskMoveHint()}</p>
        {#if linksRemoved > 0}
          <p class="mt-2 text-sm font-semibold text-red-700 dark:text-red-400" role="alert">
            {$LL.riskMoveRemovesLinks({ count: linksRemoved })}
          </p>
        {/if}
        {#if initiativesRemoved > 0}
          <p class="mt-2 text-sm font-semibold text-red-700 dark:text-red-400" role="alert">
            {$LL.riskMoveRemovesInitiatives({ count: initiativesRemoved })}
          </p>
        {/if}
        {#if labelsRemoved > 0}
          <p class="mt-2 text-sm font-semibold text-red-700 dark:text-red-400" role="alert">
            {$LL.riskMoveRemovesLabels({ count: labelsRemoved })}
          </p>
        {/if}
      </div>
      <div class="text-end">
        <SolidButton type="submit" disabled={saving || choice === ''} testid="risk-move-confirm">
          {$LL.riskMove()}
        </SolidButton>
      </div>
    {/if}
  </form>
</Modal>
