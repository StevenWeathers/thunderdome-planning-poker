<script lang="ts">
  // adds, renames, recolors and deletes an owner's labels. Those from above are changed where they belong
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { itemColorName } from '../workitem/itemLookups';
  import { labelColorClasses, labelColors } from '../workitem/labelColors';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SketchboardLabel } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner */
    apiPrefix: string;
    onChanged: () => void;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, onChanged, onClose }: Props = $props();

  let labels = $state.raw<SketchboardLabel[] | null>(null);
  let deleting = $state<SketchboardLabel | null>(null);
  let name = $state('');
  let color = $state('gray');

  const path = $derived(`${apiPrefix}/sketchboard-labels`);
  const own = $derived((labels ?? []).filter(label => !label.inherited));
  const colorName = (value: string) => (value === 'gray' ? $LL.projectLabelColorGray() : itemColorName(value, $LL));

  const load = () =>
    xfetch(path)
      .then(res => res.json())
      .then(result => (labels = result.data))
      .catch(() => notifications.danger($LL.sketchLabelError()));

  onMount(() => void load());

  function change(url: string, config: Parameters<ApiClient>[1]) {
    return (
      xfetch(url, config)
        .then(() => {
          onChanged();
          return true;
        })
        .catch(error => {
          notifications.danger(error?.[1]?.status === 409 ? $LL.sketchLabelExists() : $LL.sketchLabelError());
          return false;
        })
        // what is shown is what the owner has, whether or not the change was taken
        .finally(() => {
          deleting = null;
          void load();
        })
    );
  }

  function create(event: Event) {
    event.preventDefault();
    if (!name.trim()) return;
    void change(path, { method: 'POST', body: { name, color } }).then(made => made && (name = ''));
  }

  const update = (label: SketchboardLabel, name: string, color: string) => {
    if (name.trim() && (name.trim() !== label.name || color !== label.color)) {
      void change(`${path}/${label.id}`, { method: 'PUT', body: { name, color } });
    }
  };

  const field =
    'rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100';
</script>

<Modal closeModal={onClose} ariaLabel={$LL.sketchLabels()} widthClasses="md:w-1/2">
  <div class="space-y-3 pt-8 text-gray-800 dark:text-gray-200">
    <h2 class="text-xl font-semibold">{$LL.sketchLabels()}</h2>
    <form class="flex flex-wrap items-center gap-2" onsubmit={create}>
      <input class="{field} min-w-0 flex-1" maxlength="50" aria-label={$LL.sketchLabelAdd()} bind:value={name} />
      <select class={field} aria-label={$LL.sketchLabelColor()} bind:value={color}>
        {#each labelColors as choice (choice)}
          <option value={choice}>{colorName(choice)}</option>
        {/each}
      </select>
      <SolidButton type="submit" disabled={!name.trim()} testid="sketchboard-label-add">{$LL.sketchLabelAdd()}</SolidButton
      >
    </form>
    {#if labels && !own.length}
      <p>{$LL.sketchLabelsNone()}</p>
    {/if}
    <ul class="max-h-96 space-y-2 overflow-y-auto">
      {#each own as label (label.id)}
        <li class="flex flex-wrap items-center gap-2" data-testid="sketchboard-label-row">
          <span class="h-4 w-4 shrink-0 rounded-full {labelColorClasses[label.color]}" aria-hidden="true"></span>
          <input
            class="{field} min-w-0 flex-1"
            maxlength="50"
            aria-label={$LL.sketchLabelName()}
            value={label.name}
            onchange={event => update(label, event.currentTarget.value, label.color)}
          />
          <select
            class={field}
            aria-label={$LL.sketchLabelColor()}
            value={label.color}
            onchange={event => update(label, label.name, event.currentTarget.value)}
          >
            {#each labelColors as choice (choice)}
              <option value={choice}>{colorName(choice)}</option>
            {/each}
          </select>
          <HollowButton color="red" onClick={() => (deleting = label)} testid="sketchboard-label-delete">
            {$LL.delete()}
          </HollowButton>
        </li>
      {/each}
    </ul>
  </div>
</Modal>

{#if deleting}
  <DeleteConfirmation
    confirmText={$LL.sketchLabelDeleteConfirm({ name: deleting.name })}
    confirmBtnText={$LL.delete()}
    toggleDelete={() => (deleting = null)}
    handleDelete={() => void change(`${path}/${deleting!.id}`, { method: 'DELETE' })}
  />
{/if}
