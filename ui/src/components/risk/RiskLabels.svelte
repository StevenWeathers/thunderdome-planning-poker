<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, Trash2 } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import RiskLabelChip from './RiskLabelChip.svelte';
  import { apiErrorCode, itemColorName } from '../workitem/itemLookups';
  import { labelColors } from '../workitem/labelColors';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RiskLabel, RiskLabelList } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    onClose: () => void;
    /** after a label is added, changed or deleted */
    onChanged: () => void;
  }

  let { xfetch, notifications, apiPrefix, onClose, onChanged }: Props = $props();

  let labels = $state.raw<RiskLabel[]>([]);
  // the label being changed, none while one is added
  let editing = $state.raw<RiskLabel | null>(null);
  let removing = $state.raw<RiskLabel | null>(null);
  let name = $state('');
  let color = $state('gray');

  const url = $derived(`${apiPrefix}/risk-labels`);
  const colorName = (value: string) => (value === 'gray' ? $LL.projectLabelColorGray() : itemColorName(value, $LL));
  const kindLabels = $derived({
    organization: $LL.organization(),
    department: $LL.department(),
    team: $LL.team(),
    project: $LL.project(),
  });

  function load() {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        const list: RiskLabelList = result.data;
        labels = list.labels ?? [];
      })
      .catch(() => notifications.danger($LL.riskLabelError()));
  }

  function edit(label: RiskLabel | null) {
    editing = label;
    name = label?.name ?? '';
    color = label?.color ?? 'gray';
  }

  function changed() {
    edit(null);
    load();
    onChanged();
  }

  function save(event: Event) {
    event.preventDefault();

    xfetch(editing ? `${url}/${editing.id}` : url, { method: editing ? 'PUT' : 'POST', body: { name, color } })
      .then(changed)
      .catch(async error => {
        const exists = (await apiErrorCode(error)) === 'RISK_LABEL_EXISTS';
        notifications.danger(exists ? $LL.riskLabelExists() : $LL.riskLabelError());
      });
  }

  function remove() {
    const label = removing;
    removing = null;
    if (!label) {
      return;
    }

    xfetch(`${url}/${label.id}`, { method: 'DELETE' })
      .then(changed)
      .catch(() => notifications.danger($LL.riskLabelError()));
  }

  onMount(load);

  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
  const iconClass = 'text-gray-600 hover:text-blue-600 dark:text-gray-300 dark:hover:text-sky-400';
</script>

<Modal closeModal={onClose} ariaLabel={$LL.riskLabelsManage()} widthClasses="md:w-1/2 lg:w-1/3">
  <div class="space-y-4 text-gray-800 dark:text-gray-200" data-testid="risk-label-manager">
    <h2 class="text-2xl font-semibold font-rajdhani">{$LL.riskLabelsManage()}</h2>
    {#if labels.length === 0}
      <p class="text-gray-600 dark:text-gray-400">{$LL.riskLabelsNone()}</p>
    {:else}
      <ul class="max-h-60 space-y-2 overflow-y-auto">
        {#each labels as label (label.id)}
          <li class="flex items-center justify-between gap-2">
            <RiskLabelChip {label} />
            {#if label.own}
              <span class="flex gap-3">
                <button
                  type="button"
                  class={iconClass}
                  aria-label={$LL.riskLabelRename({ name: label.name })}
                  onclick={() => edit(label)}
                >
                  <Pencil class="h-4 w-4" />
                </button>
                <button
                  type="button"
                  class={iconClass}
                  aria-label={$LL.riskLabelRemove({ name: label.name })}
                  onclick={() => (removing = label)}
                >
                  <Trash2 class="h-4 w-4" />
                </button>
              </span>
            {:else}
              <span class="text-sm text-gray-500 dark:text-gray-400">{kindLabels[label.kind]}</span>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}

    <form onsubmit={save} name="riskLabel" class="flex flex-wrap items-end gap-3">
      <div class="grow">
        <label class={labelClass} for="riskLabelName">{$LL.riskLabelName()}</label>
        <TextInput bind:value={name} id="riskLabelName" name="riskLabelName" maxlength={30} autocomplete="off" required />
      </div>
      <div>
        <label class={labelClass} for="riskLabelColor">{$LL.riskLabelColor()}</label>
        <SelectInput bind:value={color} id="riskLabelColor" name="riskLabelColor">
          {#each labelColors as option (option)}
            <option value={option}>{colorName(option)}</option>
          {/each}
        </SelectInput>
      </div>
      <SolidButton type="submit" disabled={name.trim() === ''}>
        {editing ? $LL.save() : $LL.riskLabelAdd()}
      </SolidButton>
    </form>
  </div>
</Modal>

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = null)}
    handleDelete={remove}
    confirmText={$LL.riskLabelDeleteConfirm()}
    confirmBtnText={$LL.delete()}
  />
{/if}
