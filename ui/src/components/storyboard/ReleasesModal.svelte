<script lang="ts">
  import { ArrowDown, ArrowUp, Pencil, Trash2 } from '@lucide/svelte';
  import { onMount } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { formatReleaseDate } from './releases';
  import type { StoryboardRelease } from '../../types/storyboard';

  interface Props {
    releases: StoryboardRelease[];
    sendSocketEvent: (event: string, data: string) => void;
    closeModal: () => void;
  }

  let { releases, sendSocketEvent, closeModal }: Props = $props();

  // the release being edited, empty while adding a new one
  let editingId = $state('');
  let name = $state('');
  let description = $state('');
  let targetDate = $state('');
  let deleteRelease: StoryboardRelease | null = $state(null);
  let nameInput: any = $state();

  const inputClasses =
    'bg-white dark:bg-gray-900 dark:focus:bg-gray-800 border-gray-200 dark:border-gray-600 border-2 appearance-none rounded w-full py-2 px-3 text-gray-700 dark:text-gray-400 leading-tight focus:outline-none focus:border-indigo-500 focus:caret-indigo-500 dark:focus:border-yellow-400 dark:focus:caret-yellow-400';

  function resetForm() {
    editingId = '';
    name = '';
    description = '';
    targetDate = '';
  }

  function startEdit(release: StoryboardRelease) {
    editingId = release.id;
    name = release.name;
    description = release.description;
    targetDate = release.targetDate;
    nameInput?.focus();
  }

  function handleSubmit(event: Event) {
    event.preventDefault();
    if (name.trim() === '') {
      return;
    }

    if (editingId === '') {
      sendSocketEvent('add_release', JSON.stringify({ name, description, targetDate }));
    } else {
      sendSocketEvent('revise_release', JSON.stringify({ releaseId: editingId, name, description, targetDate }));
    }
    resetForm();
    nameInput?.focus();
  }

  // a release that is revised or deleted by someone else while being edited here
  $effect(() => {
    if (editingId !== '' && !releases.some(release => release.id === editingId)) {
      resetForm();
    }
  });

  function move(index: number, direction: -1 | 1) {
    const release = releases[index];
    // moving up goes before the previous release, moving down before the one after the next
    const placeBefore = direction === -1 ? releases[index - 1].id : (releases[index + 2]?.id ?? '');
    sendSocketEvent('move_release', JSON.stringify({ releaseId: release.id, placeBefore }));
  }

  function confirmDelete() {
    if (deleteRelease) {
      sendSocketEvent('delete_release', deleteRelease.id);
    }
    deleteRelease = null;
  }

  onMount(() => {
    nameInput?.focus();
  });
</script>

<Modal {closeModal} widthClasses="w-full md:w-2/3 max-w-3xl" ariaLabel={$LL.storyboardManageReleases()}>
  <div class="flex flex-col gap-6 pt-6">
    {#if releases.length === 0}
      <p class="text-gray-600 dark:text-gray-400" data-testid="releases-empty">{$LL.storyboardReleaseNone()}</p>
    {:else}
      <ul class="flex flex-col gap-2" data-testid="releases-list">
        {#each releases as release, index (release.id)}
          <li
            class="flex items-start gap-3 rounded-lg border border-gray-200 dark:border-gray-600 p-3 bg-gray-50 dark:bg-gray-700/30"
            data-testid="release-item"
          >
            <div class="grow min-w-0">
              <div class="font-bold text-gray-900 dark:text-gray-100" data-testid="release-item-name">
                {release.name}
              </div>
              {#if release.targetDate}
                <div class="text-sm text-gray-600 dark:text-gray-400">
                  {$LL.releaseTargetDate()}: {formatReleaseDate(release.targetDate)}
                </div>
              {/if}
              {#if release.description}
                <p class="text-sm text-gray-700 dark:text-gray-300 whitespace-pre-wrap break-words">
                  {release.description}
                </p>
              {/if}
            </div>
            <div class="flex shrink-0 gap-1 text-gray-700 dark:text-gray-300">
              <button
                type="button"
                class="p-1.5 rounded hover:bg-gray-200 dark:hover:bg-gray-600 disabled:opacity-40 disabled:hover:bg-transparent"
                onclick={() => move(index, -1)}
                disabled={index === 0}
                aria-label={$LL.storyboardReleaseMoveUp()}
                title={$LL.storyboardReleaseMoveUp()}
                data-testid="release-move-up"
              >
                <ArrowUp class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="p-1.5 rounded hover:bg-gray-200 dark:hover:bg-gray-600 disabled:opacity-40 disabled:hover:bg-transparent"
                onclick={() => move(index, 1)}
                disabled={index === releases.length - 1}
                aria-label={$LL.storyboardReleaseMoveDown()}
                title={$LL.storyboardReleaseMoveDown()}
                data-testid="release-move-down"
              >
                <ArrowDown class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="p-1.5 rounded hover:bg-gray-200 dark:hover:bg-gray-600"
                onclick={() => startEdit(release)}
                aria-label={$LL.storyboardReleaseEdit()}
                title={$LL.storyboardReleaseEdit()}
                data-testid="release-edit"
              >
                <Pencil class="w-4 h-4" />
              </button>
              <button
                type="button"
                class="p-1.5 rounded text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-gray-600"
                onclick={() => (deleteRelease = release)}
                aria-label={$LL.storyboardReleaseDelete()}
                title={$LL.storyboardReleaseDelete()}
                data-testid="release-delete"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}

    <form onsubmit={handleSubmit} name="release" class="flex flex-col gap-4">
      <h2 class="text-lg font-bold text-gray-900 dark:text-gray-100">
        {editingId === '' ? $LL.storyboardReleaseAdd() : $LL.storyboardReleaseEdit()}
      </h2>
      <div>
        <label class="block text-gray-700 dark:text-gray-300 font-bold mb-2" for="releaseName">
          {$LL.releaseName()}
        </label>
        <TextInput
          id="releaseName"
          name="releaseName"
          bind:value={name}
          bind:this={nameInput}
          maxlength={128}
          required
          placeholder={$LL.storyboardReleaseNamePlaceholder()}
        />
      </div>
      <div>
        <label class="block text-gray-700 dark:text-gray-300 font-bold mb-2" for="releaseDescription">
          {$LL.description()}
        </label>
        <textarea
          id="releaseDescription"
          name="releaseDescription"
          class={inputClasses}
          rows="2"
          maxlength={500}
          bind:value={description}
          placeholder={$LL.storyboardReleaseDescriptionPlaceholder()}
        ></textarea>
      </div>
      <div>
        <label class="block text-gray-700 dark:text-gray-300 font-bold mb-2" for="releaseTargetDate">
          {$LL.releaseTargetDate()}
        </label>
        <TextInput id="releaseTargetDate" name="releaseTargetDate" type="date" bind:value={targetDate} />
      </div>
      <div class="flex justify-end gap-2">
        {#if editingId !== ''}
          <SolidButton type="button" color="gray" onClick={resetForm} testid="release-cancel">
            {$LL.cancel()}
          </SolidButton>
        {/if}
        <SolidButton type="submit" testid="release-save">{$LL.save()}</SolidButton>
      </div>
    </form>
  </div>

  {#if deleteRelease}
    <DeleteConfirmation
      toggleDelete={() => (deleteRelease = null)}
      handleDelete={confirmDelete}
      confirmText={$LL.storyboardReleaseDeleteConfirm()}
      confirmBtnText={$LL.storyboardReleaseDelete()}
    />
  {/if}
</Modal>
