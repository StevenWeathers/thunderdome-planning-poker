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
  import type { TimeCategory } from '../../types/timeentry';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, notifications, projectId }: Props = $props();

  // the longest name and the most categories, as the server holds them to
  const nameMaxLength = 50;
  const maxCategories = 50;

  let categories = $state<TimeCategory[]>([]);
  let loaded = $state(false);
  // the category being changed, an empty ID is one being added
  let editing = $state<TimeCategory | null>(null);
  let name = $state('');
  let color = $state('gray');
  let archived = $state(false);
  let removing = $state<TimeCategory | null>(null);

  const url = $derived(`/api/projects/${projectId}/time-categories`);

  const errors: Record<string, () => string> = {
    TIME_CATEGORY_DUPLICATE: () => $LL.projectTimeCategoryExists(),
    TIME_CATEGORY_LIMIT_REACHED: () => $LL.projectTimeCategoryLimit({ max: maxCategories }),
    TIME_CATEGORY_IN_USE: () => $LL.projectTimeCategoryInUse(),
  };

  const colorName = (value: string) => (value === 'gray' ? $LL.projectLabelColorGray() : itemColorName(value, $LL));

  function load() {
    xfetch(`${url}?archived=true`)
      .then(res => res.json())
      .then(result => {
        categories = Array.isArray(result.data) ? result.data : [];
        loaded = true;
      })
      .catch(() => notifications.danger($LL.projectTimeCategoriesLoadError()));
  }

  function startEdit(category: TimeCategory | null) {
    editing = category ?? { id: '', name: '', color: 'gray', sortOrder: 0, archived: false, entryCount: 0 };
    name = editing.name;
    color = editing.color;
    archived = editing.archived;
  }

  function save(event: Event) {
    event.preventDefault();
    const category = editing;
    if (!category) {
      return;
    }

    xfetch(category.id ? `${url}/${category.id}` : url, {
      method: category.id ? 'PUT' : 'POST',
      body: { name, color, sortOrder: category.sortOrder, archived },
    })
      .then(() => {
        notifications.success($LL.projectTimeCategorySaved());
        editing = null;
        load();
      })
      .catch(async error => {
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.projectTimeCategorySaveError());
      });
  }

  function remove() {
    const category = removing;
    removing = null;
    if (!category) {
      return;
    }

    xfetch(`${url}/${category.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.projectTimeCategoryDeleted());
        load();
      })
      .catch(async error => {
        const message = errors[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.projectTimeCategoryDeleteError());
      });
  }

  onMount(load);
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-time-categories">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">
    {$LL.projectTimeCategoriesTitle()}
  </h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectTimeCategoriesDescription()}</p>

  {#if loaded}
    {#if categories.length === 0}
      <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectTimeCategoriesNone()}</p>
    {/if}

    <ul class="mb-4 divide-y divide-gray-200 dark:divide-gray-700">
      {#each categories as category (category.id)}
        <li class="flex flex-wrap items-center justify-between gap-3 py-3" data-testid="project-time-category-row">
          <div class="flex min-w-0 items-center gap-3">
            <span
              class="rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[category.color] ??
                labelColorClasses.gray}"
              data-testid="project-time-category-name">{category.name}</span
            >
            {#if category.archived}
              <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="project-time-category-archived">
                {$LL.projectTimeCategoryArchivedBadge()}
              </span>
            {/if}
            <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="project-time-category-count">
              {$LL.projectTimeCategoryEntries({ count: category.entryCount })}
            </span>
          </div>
          <div class="flex gap-2">
            <HollowButton onClick={() => startEdit(category)} testid="project-time-category-edit">
              {$LL.edit()}
            </HollowButton>
            <HollowButton color="red" onClick={() => (removing = category)} testid="project-time-category-delete">
              {$LL.delete()}
            </HollowButton>
          </div>
        </li>
      {/each}
    </ul>

    <SolidButton onClick={() => startEdit(null)} testid="project-time-category-add">
      {$LL.projectTimeCategoryAdd()}
    </SolidButton>
  {/if}
</div>

{#if editing}
  <Modal
    closeModal={() => (editing = null)}
    ariaLabel={editing.id ? $LL.projectTimeCategoryEdit() : $LL.projectTimeCategoryAdd()}
  >
    <form onsubmit={save} name="projectTimeCategory" class="space-y-4">
      <div>
        <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="projectTimeCategoryName">
          {$LL.projectTimeCategoryName()}
        </label>
        <TextInput bind:value={name} id="projectTimeCategoryName" maxlength={nameMaxLength} required />
      </div>
      <div>
        <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="projectTimeCategoryColor">
          {$LL.workItemColor()}
        </label>
        <SelectInput bind:value={color} id="projectTimeCategoryColor">
          {#each labelColors as option (option)}
            <option value={option}>{colorName(option)}</option>
          {/each}
        </SelectInput>
        <p class="mt-2">
          <span class="rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[color] ?? labelColorClasses.gray}">
            {name.trim() || $LL.projectTimeCategoryName()}
          </span>
        </p>
      </div>
      <label class="flex cursor-pointer items-center gap-2 text-gray-800 dark:text-gray-200">
        <input type="checkbox" class="h-4 w-4" bind:checked={archived} data-testid="project-time-category-archive" />
        <span>{$LL.projectTimeCategoryArchive()}</span>
      </label>
      <div class="text-right">
        <SolidButton type="submit" disabled={name.trim() === ''} testid="project-time-category-save">
          {$LL.save()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = null)}
    handleDelete={remove}
    confirmText={removing.entryCount > 0
      ? $LL.projectTimeCategoryDeleteUsed({ name: removing.name })
      : $LL.projectTimeCategoryDeleteConfirm({ name: removing.name })}
    confirmBtnText={$LL.delete()}
  />
{/if}
