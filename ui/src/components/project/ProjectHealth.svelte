<script lang="ts">
  import { onMount } from 'svelte';
  import { Trash2 } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RoadmapHealthBadge from '../roadmap/RoadmapHealthBadge.svelte';
  import ProjectWatchButton from './ProjectWatchButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import { roadmapHealths } from '../../types/roadmap';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RoadmapHealth, RoadmapUpdate } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** may post and remove updates, which an archived project doesn't allow */
    canManage: boolean;
  }

  let { xfetch, notifications, projectId, canManage }: Props = $props();

  const prefix = $derived(`/api/projects/${projectId}`);

  let updates = $state<RoadmapUpdate[]>([]);
  let loaded = $state(false);
  let health = $state<RoadmapHealth>('on_track');
  let body = $state('');
  let saving = $state(false);
  let posting = $state(false);
  let showAll = $state(false);
  let removeId = $state<string | null>(null);

  const names = $derived<Record<RoadmapHealth, string>>({
    on_track: $LL.roadmapHealthOnTrack(),
    at_risk: $LL.roadmapHealthAtRisk(),
    off_track: $LL.roadmapHealthOffTrack(),
    completed: $LL.roadmapHealthCompleted(),
    on_hold: $LL.roadmapHealthOnHold(),
    cancelled: $LL.roadmapHealthCancelled(),
  });

  function load() {
    xfetch(`${prefix}/updates`)
      .then(res => res.json())
      .then(result => {
        updates = result.data;
        if (updates[0]) {
          health = updates[0].health;
        }
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.projectUpdatesError());
      });
  }

  function post(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(`${prefix}/updates`, { method: 'POST', body: { health, body } })
      .then(res => res.json())
      .then(result => {
        updates = [result.data, ...updates];
        body = '';
        posting = false;
        notifications.success($LL.roadmapUpdatePosted());
      })
      .catch(() => {
        notifications.danger($LL.roadmapUpdateError());
      })
      .finally(() => {
        saving = false;
      });
  }

  function remove() {
    const id = removeId;
    xfetch(`${prefix}/updates/${id}`, { method: 'DELETE' })
      .then(() => {
        updates = updates.filter(update => update.id !== id);
        if (updates[0]) {
          health = updates[0].health;
        }
        notifications.success($LL.projectUpdateDeleted());
      })
      .catch(() => {
        notifications.danger($LL.projectUpdateDeleteError());
      })
      .finally(() => {
        removeId = null;
      });
  }

  onMount(load);
</script>

{#if loaded && (updates.length > 0 || canManage)}
  <section class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="project-updates">
    <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
      <h2 class="flex items-center gap-2 text-lg font-semibold text-gray-800 dark:text-gray-200">
        {$LL.roadmapHealth()}
        {#if updates[0]}
          <RoadmapHealthBadge health={updates[0].health} />
        {:else}
          <span class="text-sm font-normal text-gray-600 dark:text-gray-400">{$LL.roadmapHealthNone()}</span>
        {/if}
      </h2>
      <div class="flex items-center gap-2 print:hidden">
        <ProjectWatchButton {xfetch} {notifications} {projectId} />
        {#if canManage}
          <SolidButton onClick={() => (posting = true)} testid="project-update-open">
            {$LL.roadmapUpdatePost()}
          </SolidButton>
        {/if}
      </div>
    </div>

    <ul class="space-y-3">
      {#each showAll ? updates : updates.slice(0, 1) as update (update.id)}
        <li class="text-sm text-gray-700 dark:text-gray-300" data-testid="project-update">
          <div class="mb-1 flex flex-wrap items-center gap-2 text-gray-600 dark:text-gray-400">
            <RoadmapHealthBadge health={update.health} />
            {update.authorName}
            <time datetime={update.createdAt}>{new Date(update.createdAt).toLocaleDateString()}</time>
            {#if canManage}
              <button
                type="button"
                class="ms-auto hover:text-red-500 print:hidden"
                onclick={() => (removeId = update.id)}
                data-testid="project-update-delete"
              >
                <Trash2 class="h-4 w-4" aria-hidden="true" />
                <span class="sr-only">{$LL.projectUpdateDelete()}</span>
              </button>
            {/if}
          </div>
          {#if update.body}
            <p class="whitespace-pre-line break-words">{update.body}</p>
          {/if}
        </li>
      {/each}
    </ul>
    {#if updates.length > 1}
      <button
        type="button"
        class="mt-3 text-sm text-blue-600 hover:underline dark:text-sky-400 print:hidden"
        aria-expanded={showAll}
        onclick={() => (showAll = !showAll)}
        data-testid="project-updates-toggle"
      >
        {showAll ? $LL.roadmapUpdatesShowLess() : $LL.roadmapUpdatesShowAll({ count: updates.length })}
      </button>
    {/if}
  </section>
{/if}

{#if posting}
  <Modal closeModal={() => (posting = false)} ariaLabel={$LL.roadmapUpdatePost()} widthClasses="md:w-1/2">
    <h2 class="mb-4 font-rajdhani text-2xl font-semibold dark:text-white">{$LL.roadmapUpdatePost()}</h2>
    <form onsubmit={post} class="space-y-4">
      <SelectInput bind:value={health} aria-label={$LL.roadmapHealth()}>
        {#each roadmapHealths as option (option)}
          <option value={option}>{names[option]}</option>
        {/each}
      </SelectInput>
      <textarea
        class="w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
        bind:value={body}
        aria-label={$LL.roadmapUpdateNote()}
        placeholder={$LL.roadmapUpdateNote()}
        rows="4"
        maxlength="2000"
        data-testid="project-update-note"
      ></textarea>
      <div class="text-right">
        <SolidButton type="submit" disabled={saving} testid="project-update-post">
          {$LL.roadmapUpdatePost()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if removeId}
  <DeleteConfirmation
    toggleDelete={() => (removeId = null)}
    handleDelete={remove}
    permanent={true}
    ariaLabel={$LL.projectUpdateDelete()}
    confirmText={$LL.projectUpdateDeleteConfirmText()}
    confirmBtnText={$LL.projectUpdateDelete()}
  />
{/if}
