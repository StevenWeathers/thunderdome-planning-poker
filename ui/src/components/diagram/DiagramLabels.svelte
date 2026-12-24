<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { itemColorName } from '../workitem/itemLookups';
  import { labelColorClasses, labelColors } from '../workitem/labelColors';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramLabel } from '../../types/diagram';

  // Renames, recolors and deletes the labels of a project's diagrams, which its admins do
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    onChanged: () => void;
    onClose: () => void;
  }

  let { xfetch, notifications, projectPrefix, onChanged, onClose }: Props = $props();

  let labels = $state.raw<DiagramLabel[] | null>(null);
  let deleting = $state<DiagramLabel | null>(null);

  const path = $derived(`${projectPrefix}/diagram-labels`);
  const colorName = (value: string) => (value === 'gray' ? $LL.projectLabelColorGray() : itemColorName(value, $LL));

  const load = () =>
    xfetch(path)
      .then(res => res.json())
      .then(result => (labels = result.data))
      .catch(() => notifications.danger($LL.diagramLabelError()));

  onMount(() => void load());

  function change(label: DiagramLabel, config: Parameters<ApiClient>[1]) {
    xfetch(`${path}/${label.id}`, config)
      .then(onChanged)
      .catch(error =>
        notifications.danger(error?.[1]?.status === 409 ? $LL.diagramLabelExists() : $LL.diagramLabelError()),
      )
      // what is shown is what the project has, whether or not the change was taken
      .finally(() => {
        deleting = null;
        void load();
      });
  }

  const update = (label: DiagramLabel, name: string, color: string) => {
    if (name.trim() && (name.trim() !== label.name || color !== label.color)) {
      change(label, { method: 'PUT', body: { name, color } });
    }
  };

  const field =
    'rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100';
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramLabels()} widthClasses="md:w-1/2">
  <div class="space-y-3 pt-8 text-gray-800 dark:text-gray-200" data-testid="diagram-labels-panel">
    <h2 class="text-xl font-semibold">{$LL.diagramLabels()}</h2>
    {#if labels && !labels.length}
      <p>{$LL.diagramLabelsNone()}</p>
    {/if}
    <ul class="max-h-96 space-y-2 overflow-y-auto">
      {#each labels ?? [] as label (label.id)}
        <li class="flex flex-wrap items-center gap-2" data-testid="diagram-label-row">
          <span class="h-4 w-4 shrink-0 rounded-full {labelColorClasses[label.color]}" aria-hidden="true"></span>
          <input
            class="{field} min-w-0 flex-1"
            maxlength="50"
            aria-label={$LL.diagramLabelName()}
            value={label.name}
            onchange={event => update(label, event.currentTarget.value, label.color)}
          />
          <select
            class={field}
            aria-label={$LL.diagramLabelColor()}
            value={label.color}
            onchange={event => update(label, label.name, event.currentTarget.value)}
          >
            {#each labelColors as color (color)}
              <option value={color}>{colorName(color)}</option>
            {/each}
          </select>
          <HollowButton color="red" onClick={() => (deleting = label)} testid="diagram-label-delete">
            {$LL.delete()}
          </HollowButton>
        </li>
      {/each}
    </ul>
  </div>
</Modal>

{#if deleting}
  <DeleteConfirmation
    confirmText={$LL.diagramLabelDeleteConfirm({ name: deleting.name })}
    confirmBtnText={$LL.delete()}
    toggleDelete={() => (deleting = null)}
    handleDelete={() => change(deleting!, { method: 'DELETE' })}
  />
{/if}
