<script lang="ts">
  import { onMount } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RoadmapHealthBadge from './RoadmapHealthBadge.svelte';
  import LL from '../../i18n/i18n-svelte';

  import { roadmapHealths } from '../../types/roadmap';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RoadmapHealth, RoadmapUpdate } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    roadmapPrefix: string;
    /** may post updates */
    canManage: boolean;
  }

  let { xfetch, notifications, roadmapPrefix, canManage }: Props = $props();

  let updates = $state<RoadmapUpdate[]>([]);
  let health = $state<RoadmapHealth>('on_track');
  let body = $state('');
  let saving = $state(false);

  const names = $derived<Record<RoadmapHealth, string>>({
    on_track: $LL.roadmapHealthOnTrack(),
    at_risk: $LL.roadmapHealthAtRisk(),
    off_track: $LL.roadmapHealthOffTrack(),
  });

  function load() {
    xfetch(`${roadmapPrefix}/updates`)
      .then(res => res.json())
      .then(result => {
        updates = result.data;
        if (updates[0]) {
          health = updates[0].health;
        }
      })
      .catch(() => {
        notifications.danger($LL.roadmapError());
      });
  }

  function post(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(`${roadmapPrefix}/updates`, { method: 'POST', body: { health, body } })
      .then(res => res.json())
      .then(result => {
        updates = [result.data, ...updates];
        body = '';
        notifications.success($LL.roadmapUpdatePosted());
      })
      .catch(() => {
        notifications.danger($LL.roadmapUpdateError());
      })
      .finally(() => {
        saving = false;
      });
  }

  onMount(load);
</script>

<section class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="roadmap-updates">
  <h2 class="mb-3 flex items-center gap-2 text-lg font-semibold text-gray-800 dark:text-gray-200">
    {$LL.roadmapHealth()}
    {#if updates[0]}
      <RoadmapHealthBadge health={updates[0].health} />
    {:else}
      <span class="text-sm font-normal text-gray-600 dark:text-gray-400">{$LL.roadmapHealthNone()}</span>
    {/if}
  </h2>

  {#if canManage}
    <form onsubmit={post} class="mb-4 space-y-2">
      <div class="max-w-xs">
        <SelectInput bind:value={health} aria-label={$LL.roadmapHealth()}>
          {#each roadmapHealths as option (option)}
            <option value={option}>{names[option]}</option>
          {/each}
        </SelectInput>
      </div>
      <textarea
        class="w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
        bind:value={body}
        aria-label={$LL.roadmapUpdateNote()}
        placeholder={$LL.roadmapUpdateNote()}
        rows="2"
        maxlength="2000"
        data-testid="roadmap-update-note"></textarea>
      <SolidButton type="submit" disabled={saving} testid="roadmap-update-post">{$LL.roadmapUpdatePost()}</SolidButton>
    </form>
  {/if}

  <ul class="space-y-3">
    {#each updates.slice(0, 5) as update (update.id)}
      <li class="text-sm text-gray-700 dark:text-gray-300" data-testid="roadmap-update">
        <div class="mb-1 flex flex-wrap items-center gap-2 text-gray-600 dark:text-gray-400">
          <RoadmapHealthBadge health={update.health} />
          {update.authorName}
          <time datetime={update.createdAt}>{new Date(update.createdAt).toLocaleDateString()}</time>
        </div>
        {#if update.body}
          <p class="whitespace-pre-line break-words">{update.body}</p>
        {/if}
      </li>
    {/each}
  </ul>
</section>
