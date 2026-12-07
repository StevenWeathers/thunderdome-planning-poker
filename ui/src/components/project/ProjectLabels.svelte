<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { apiErrorCode, itemColorName } from '../workitem/itemLookups';
  import { labelColorClasses, labelColors } from '../workitem/labelColors';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectLabel } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, notifications, projectId }: Props = $props();

  // the longest label, as the server holds it to
  const nameMaxLength = 50;

  let labels = $state<ProjectLabel[]>([]);
  let loaded = $state(false);
  // the label being changed, an empty ID is one being added
  let editing = $state<ProjectLabel | null>(null);
  let name = $state('');
  let color = $state('gray');
  let merging = $state<ProjectLabel | null>(null);
  let chosen = $state<string[]>([]);
  let removing = $state<ProjectLabel | null>(null);

  const url = $derived(`/api/projects/${projectId}/labels`);
  const others = $derived(merging ? labels.filter(label => label.id !== merging?.id) : []);

  const errors: Record<string, () => string> = {
    PROJECT_LABEL_EXISTS: () => $LL.projectLabelExists(),
    PROJECT_LABEL_LIMIT_REACHED: () => $LL.projectLabelLimit(),
  };

  const colorName = (value: string) => (value === 'gray' ? $LL.projectLabelColorGray() : itemColorName(value, $LL));

  function load() {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        labels = Array.isArray(result.data) ? result.data : [];
        loaded = true;
      })
      .catch(() => notifications.danger($LL.projectLabelsLoadError()));
  }

  function startEdit(label: ProjectLabel | null) {
    editing = label ?? { id: '', name: '', color: 'gray', itemCount: 0, createdAt: '' };
    name = editing.name;
    color = editing.color;
  }

  function save(event: Event) {
    event.preventDefault();
    const label = editing;
    if (!label) {
      return;
    }

    xfetch(label.id ? `${url}/${label.id}` : url, {
      method: label.id ? 'PUT' : 'POST',
      body: { name, color },
    })
      .then(() => {
        notifications.success($LL.projectLabelSaved());
        editing = null;
        load();
      })
      .catch(async error => {
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.projectLabelSaveError());
      });
  }

  function startMerge(label: ProjectLabel) {
    merging = label;
    chosen = [];
  }

  function toggleChosen(id: string, checked: boolean) {
    chosen = checked ? [...chosen, id] : chosen.filter(other => other !== id);
  }

  function merge(event: Event) {
    event.preventDefault();
    const target = merging;
    if (!target || chosen.length === 0) {
      return;
    }

    xfetch(`${url}/${target.id}/merge`, { method: 'POST', body: { sourceIds: chosen } })
      .then(() => {
        notifications.success($LL.projectLabelMerged());
        merging = null;
        load();
      })
      .catch(() => notifications.danger($LL.projectLabelMergeError()));
  }

  function remove() {
    const label = removing;
    removing = null;
    if (!label) {
      return;
    }

    xfetch(`${url}/${label.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.projectLabelDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.projectLabelDeleteError()));
  }

  onMount(load);
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-labels">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectLabelsTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectLabelsDescription()}</p>

  {#if loaded}
    {#if labels.length === 0}
      <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectLabelsNone()}</p>
    {/if}

    <ul class="mb-4 divide-y divide-gray-200 dark:divide-gray-700">
      {#each labels as label (label.id)}
        <li class="flex flex-wrap items-center justify-between gap-3 py-3" data-testid="project-label-row">
          <div class="flex min-w-0 items-center gap-3">
            <span
              class="rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[label.color] ??
                labelColorClasses.gray}"
              data-testid="project-label-name">{label.name}</span
            >
            <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="project-label-count">
              {$LL.projectLabelItems({ count: label.itemCount })}
            </span>
          </div>
          <div class="flex gap-2">
            <HollowButton onClick={() => startEdit(label)} testid="project-label-edit">{$LL.edit()}</HollowButton>
            <HollowButton onClick={() => startMerge(label)} testid="project-label-merge">
              {$LL.projectLabelMerge()}
            </HollowButton>
            <HollowButton color="red" onClick={() => (removing = label)} testid="project-label-delete">
              {$LL.delete()}
            </HollowButton>
          </div>
        </li>
      {/each}
    </ul>

    <SolidButton onClick={() => startEdit(null)} testid="project-label-add">{$LL.projectLabelAdd()}</SolidButton>
  {/if}
</div>

{#if editing}
  <Modal
    closeModal={() => (editing = null)}
    ariaLabel={editing.id ? $LL.projectLabelEdit() : $LL.projectLabelAdd()}
  >
    <form onsubmit={save} name="projectLabel" class="space-y-4">
      <div>
        <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="projectLabelName">
          {$LL.projectLabelName()}
        </label>
        <TextInput bind:value={name} id="projectLabelName" maxlength={nameMaxLength} required />
      </div>
      <div>
        <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="projectLabelColor">
          {$LL.workItemColor()}
        </label>
        <SelectInput bind:value={color} id="projectLabelColor">
          {#each labelColors as option (option)}
            <option value={option}>{colorName(option)}</option>
          {/each}
        </SelectInput>
        <p class="mt-2">
          <span class="rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[color] ?? labelColorClasses.gray}">
            {name.trim() || $LL.projectLabelName()}
          </span>
        </p>
      </div>
      <div class="text-right">
        <SolidButton type="submit" disabled={name.trim() === ''} testid="project-label-save">{$LL.save()}</SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if merging}
  <Modal closeModal={() => (merging = null)} ariaLabel={$LL.projectLabelMergeTitle({ name: merging.name })}>
    <form onsubmit={merge} name="projectLabelMerge" class="space-y-4">
      <p class="text-lg font-semibold text-gray-800 dark:text-gray-100">
        {$LL.projectLabelMergeTitle({ name: merging.name })}
      </p>
      <p class="text-gray-700 dark:text-gray-300">{$LL.projectLabelMergeDescription({ name: merging.name })}</p>
      {#if others.length === 0}
        <p class="text-gray-700 dark:text-gray-300">{$LL.projectLabelMergeNone()}</p>
      {:else}
        <ul class="max-h-64 space-y-2 overflow-y-auto">
          {#each others as label (label.id)}
            <li>
              <label class="flex cursor-pointer items-center gap-2 text-gray-800 dark:text-gray-200">
                <input
                  type="checkbox"
                  class="h-4 w-4"
                  checked={chosen.includes(label.id)}
                  onchange={(event: Event) => toggleChosen(label.id, (event.target as HTMLInputElement).checked)}
                />
                <span>{label.name} ({label.itemCount})</span>
              </label>
            </li>
          {/each}
        </ul>
      {/if}
      <div class="text-right">
        <SolidButton type="submit" disabled={chosen.length === 0} testid="project-label-merge-save">
          {$LL.projectLabelMerge()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = null)}
    handleDelete={remove}
    confirmText={$LL.projectLabelDeleteConfirm({ name: removing.name, count: removing.itemCount })}
    confirmBtnText={$LL.delete()}
  />
{/if}
