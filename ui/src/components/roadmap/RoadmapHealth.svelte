<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RoadmapHealthBadge from './RoadmapHealthBadge.svelte';
  import RiskPicker from '../risk/RiskPicker.svelte';
  import RiskRefLink from '../risk/RiskRefLink.svelte';
  import { AppConfig } from '../../config';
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
    /** changes when the roadmap was changed by someone else, to read the updates again */
    version?: number;
  }

  let { xfetch, notifications, roadmapPrefix, canManage, version = 0 }: Props = $props();

  let updates = $state<RoadmapUpdate[]>([]);
  let health = $state<RoadmapHealth>('on_track');
  let body = $state('');
  let saving = $state(false);
  let posting = $state(false);
  let showAll = $state(false);
  let riskIds: string[] = [];
  const riskOwner = $derived(roadmapPrefix.replace(/\/roadmaps\/[^/]+$/, ''));

  const names = $derived<Record<RoadmapHealth, string>>({
    on_track: $LL.roadmapHealthOnTrack(),
    at_risk: $LL.roadmapHealthAtRisk(),
    off_track: $LL.roadmapHealthOffTrack(),
    completed: $LL.roadmapHealthCompleted(),
    on_hold: $LL.roadmapHealthOnHold(),
    cancelled: $LL.roadmapHealthCancelled(),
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

    xfetch(`${roadmapPrefix}/updates`, { method: 'POST', body: { health, body, ...(health === 'at_risk' && riskIds.length > 0 && { riskIds }) } })
      .then(res => res.json())
      .then(result => {
        updates = [result.data, ...updates];
        body = '';
        riskIds = [];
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

  let seen = untrack(() => version);
  $effect(() => {
    if (version !== seen) {
      seen = version;
      untrack(load);
    }
  });

  onMount(load);
</script>

<section class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="roadmap-updates">
  <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
    <h2 class="flex items-center gap-2 text-lg font-semibold text-gray-800 dark:text-gray-200">
      {$LL.roadmapHealth()}
      {#if updates[0]}
        <RoadmapHealthBadge health={updates[0].health} />
      {:else}
        <span class="text-sm font-normal text-gray-600 dark:text-gray-400">{$LL.roadmapHealthNone()}</span>
      {/if}
    </h2>
    {#if canManage}
      <span class="print:hidden"><SolidButton onClick={() => (posting = true)} testid="roadmap-update-open">{$LL.roadmapUpdatePost()}</SolidButton></span>
    {/if}
  </div>


  <ul class="space-y-3">
    {#each showAll ? updates : updates.slice(0, 1) as update (update.id)}
      <li class="text-sm text-gray-700 dark:text-gray-300" data-testid="roadmap-update">
        <div class="mb-1 flex flex-wrap items-center gap-2 text-gray-600 dark:text-gray-400">
          <RoadmapHealthBadge health={update.health} />
          {update.authorName}
          <time datetime={update.createdAt}>{new Date(update.createdAt).toLocaleDateString()}</time>
        </div>
        {#if update.body}
          <p class="whitespace-pre-line break-words">{update.body}</p>
        {/if}
        {#if update.risks?.length}
          <ul class="mt-1 space-y-1">
            {#each update.risks as risk (risk.id)}
              <li><RiskRefLink {risk} /></li>
            {/each}
          </ul>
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
      data-testid="roadmap-updates-toggle"
    >
      {showAll ? $LL.roadmapUpdatesShowLess() : $LL.roadmapUpdatesShowAll({ count: updates.length })}
    </button>
  {/if}
</section>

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
        data-testid="roadmap-update-note"></textarea>
      {#if AppConfig.FeatureRisks && health === 'at_risk'}
        <RiskPicker {xfetch} {notifications} apiPrefix={riskOwner} onChange={ids => (riskIds = ids)} />
      {/if}
      <div class="text-right">
        <SolidButton type="submit" disabled={saving} testid="roadmap-update-post">{$LL.roadmapUpdatePost()}</SolidButton>
      </div>
    </form>
  </Modal>
{/if}
