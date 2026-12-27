<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, X } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import InitiativeForm from './InitiativeForm.svelte';
  import InitiativeProgress from './InitiativeProgress.svelte';
  import InitiativeRisks from './InitiativeRisks.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { initiativeErrorKey } from './initiativeLabels';
  import { initiativeItemHref } from './initiativeScope';
  import { objectiveHref } from '../objective/objectiveScope';
  import { AppConfig } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { InitiativeDetail, InitiativeItem } from '../../types/initiative';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the initiative */
    apiPrefix: string;
    initiativeId: string;
    /** the teams whose column of the planning board work can be placed in */
    teams: { id: string; name: string }[];
    /** may change the initiative and its work, which the admins of the owner can */
    canManage: boolean;
    onLoaded?: (initiative: InitiativeDetail) => void;
  }

  let { xfetch, notifications, apiPrefix, initiativeId, teams, canManage, onLoaded }: Props = $props();

  const prefix = $derived(`${apiPrefix}/initiatives/${initiativeId}`);
  let initiative = $state<InitiativeDetail | null>(null);
  let editing = $state(false);
  let adding = $state(false);
  let search = $state('');
  let candidates = $state<InitiativeItem[]>([]);
  let searched = $state(false);
  let removing = $state<InitiativeItem | null>(null);

  const teamName = (id?: string) => teams.find(team => team.id === id)?.name ?? '';

  function load() {
    xfetch(prefix)
      .then(res => res.json())
      .then(result => {
        initiative = result.data;
        onLoaded?.(result.data);
      })
      .catch(() => notifications.danger($LL.initiativeError()));
  }

  function find() {
    xfetch(`${prefix}/candidates?q=${encodeURIComponent(search.trim())}`)
      .then(res => res.json())
      .then(result => {
        candidates = result.data;
        searched = true;
      })
      .catch(() => notifications.danger($LL.initiativeItemError()));
  }

  function openPicker() {
    adding = true;
    search = '';
    searched = false;
    find();
  }

  async function fail(error: unknown, fallback: string) {
    const key = initiativeErrorKey(await apiErrorCode(error));
    notifications.danger(key ? $LL[key]() : fallback);
  }

  function add(item: InitiativeItem) {
    xfetch(`${prefix}/items`, { method: 'POST', body: { id: item.id } })
      .then(() => {
        notifications.success($LL.initiativeItemAdded());
        candidates = candidates.filter(candidate => candidate.id !== item.id);
        load();
      })
      .catch(error => fail(error, $LL.initiativeItemError()));
  }

  function place(item: InitiativeItem, teamId: string) {
    xfetch(`${prefix}/items/${item.id}`, { method: 'PUT', body: { teamId } })
      .then(() => {
        notifications.success($LL.initiativeItemPlaced());
        load();
      })
      .catch(error => fail(error, $LL.initiativeItemError()));
  }

  function remove() {
    const item = removing;
    removing = null;
    if (!item) return;

    xfetch(`${prefix}/items/${item.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.initiativeItemRemoved());
        load();
      })
      .catch(error => fail(error, $LL.initiativeItemError()));
  }

  onMount(load);
</script>

{#if initiative}
  <div class="space-y-8 text-gray-800 dark:text-gray-200" data-testid="initiative-detail">
    <section class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <h2 class="break-words text-2xl font-semibold dark:text-white" data-testid="initiative-title">
            {initiative.title}
          </h2>
          <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">
            {initiative.scopeName}
            · {initiative.startDate} – {initiative.endDate}
            {#if initiative.ownerName}· {$LL.initiativeOwner()}: {initiative.ownerName}{/if}
          </p>
        </div>
        {#if canManage}
          <HollowButton onClick={() => (editing = true)} testid="initiative-edit">{$LL.edit()}</HollowButton>
        {/if}
      </div>
      <div class="mt-3">
        <InitiativeProgress progress={initiative.progress} status={initiative.status} label={initiative.title} />
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">
          {$LL.initiativeWorkDone({ done: initiative.workDone, total: initiative.workTotal })}
        </p>
      </div>
      {#if initiative.description}
        <p class="mt-3 whitespace-pre-line break-words text-gray-700 dark:text-gray-300">{initiative.description}</p>
      {/if}
    </section>

    <section aria-labelledby="initiative-items-heading">
      <div class="mb-2 flex items-center justify-between">
        <h3 id="initiative-items-heading" class="text-xl font-semibold dark:text-white">{$LL.initiativeItems()}</h3>
        {#if canManage}
          <button
            type="button"
            class="inline-flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
            onclick={openPicker}
            data-testid="initiative-item-add"
          >
            <Plus class="h-4 w-4" />
            {$LL.initiativeItemAdd()}
          </button>
        {/if}
      </div>

      {#if adding}
        <div class="mb-3 rounded border border-gray-300 p-3 dark:border-gray-700" data-testid="initiative-picker">
          <form
            class="mb-2 flex gap-2"
            onsubmit={event => {
              event.preventDefault();
              find();
            }}
          >
            <input
              class="w-full rounded border border-gray-300 bg-white px-3 py-1 text-gray-700 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
              bind:value={search}
              aria-label={$LL.initiativeItemSearch()}
              placeholder={$LL.initiativeItemSearch()}
            />
            <button type="submit" class="rounded bg-gray-200 px-3 dark:bg-gray-700 dark:text-gray-200">{$LL.search()}</button>
            <button type="button" class="text-gray-500" aria-label={$LL.cancel()} onclick={() => (adding = false)}>
              <X class="h-4 w-4" />
            </button>
          </form>
          {#if searched && candidates.length === 0}
            <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.initiativeCandidatesNone()}</p>
          {/if}
          <ul class="max-h-48 space-y-1 overflow-y-auto">
            {#each candidates as candidate (candidate.id)}
              <li>
                <button
                  type="button"
                  class="w-full rounded px-2 py-1 text-start hover:bg-gray-100 dark:text-gray-200 dark:hover:bg-gray-700"
                  onclick={() => add(candidate)}
                  data-testid="initiative-candidate"
                >
                  {#if candidate.key}<span class="me-1 text-gray-500 dark:text-gray-400">{candidate.key}</span>{/if}
                  {candidate.title}
                  <span class="ms-1 text-sm text-gray-500">{candidate.project}</span>
                </button>
              </li>
            {/each}
          </ul>
        </div>
      {/if}

      {#if initiative.items.length === 0 && initiative.hiddenCount === 0}
        <p class="text-gray-600 dark:text-gray-400">{$LL.initiativeItemsNone()}</p>
      {/if}
      <ul class="space-y-2">
        {#each initiative.items as item (item.id)}
          <li class="rounded-lg bg-white p-3 shadow dark:bg-gray-800" data-testid="initiative-item-row">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="min-w-0 break-words">
                {#if item.key}<span class="me-1 text-gray-500 dark:text-gray-400">{item.key}</span>{/if}
                <a class="text-blue-600 hover:underline dark:text-sky-400" href={initiativeItemHref(item)}>{item.title}</a>
                <span class="ms-1 text-sm text-gray-500 dark:text-gray-400">{item.project}</span>
              </span>
              <span class="flex shrink-0 items-center gap-3 text-sm text-gray-600 dark:text-gray-400">
                {$LL.initiativeWorkDone({ done: item.done, total: item.total })}
                {#if canManage}
                  <SelectInput
                    value={item.teamId ?? ''}
                    aria-label="{$LL.initiativeColumn()} {item.title}"
                    onchange={event => place(item, (event.currentTarget as HTMLSelectElement).value)}
                    data-testid="initiative-item-team"
                  >
                    <option value="">{$LL.initiativeNoColumn()}</option>
                    {#each teams as team (team.id)}
                      <option value={team.id}>{team.name}</option>
                    {/each}
                  </SelectInput>
                  <button
                    type="button"
                    class="hover:text-red-600"
                    aria-label="{$LL.initiativeItemRemove()} {item.title}"
                    onclick={() => (removing = item)}
                    data-testid="initiative-item-remove"
                  >
                    <X class="h-4 w-4" />
                  </button>
                {:else if item.teamId}
                  <span>{teamName(item.teamId)}</span>
                {/if}
              </span>
            </div>
          </li>
        {/each}
      </ul>
      {#if initiative.hiddenCount > 0}
        <p class="mt-2 text-sm italic text-gray-600 dark:text-gray-400" data-testid="initiative-hidden">
          {$LL.initiativeHidden({ count: initiative.hiddenCount })}
        </p>
      {/if}
    </section>

    {#if AppConfig.FeatureRisks}
      {#key initiative.updatedAt}
        <InitiativeRisks {xfetch} {notifications} {apiPrefix} {initiativeId} {canManage} />
      {/key}
    {/if}

    {#if initiative.objectives.length > 0}
      <section aria-labelledby="initiative-objectives-heading" data-testid="initiative-objectives">
        <h3 id="initiative-objectives-heading" class="mb-2 text-xl font-semibold dark:text-white">
          {$LL.initiativeObjectives()}
        </h3>
        <ul class="space-y-2">
          {#each initiative.objectives as objective (objective.id)}
            <li class="rounded-lg bg-white p-3 shadow dark:bg-gray-800">
              <a class="text-blue-600 hover:underline dark:text-sky-400" href={objectiveHref(objective)}>
                {objective.title}
              </a>
              <span class="ms-1 text-sm text-gray-500 dark:text-gray-400">
                {objective.scopeName} · {objective.periodStart} – {objective.periodEnd}
              </span>
            </li>
          {/each}
        </ul>
      </section>
    {/if}

    {#if editing}
      <InitiativeForm
        {initiative}
        {apiPrefix}
        toggleClose={() => (editing = false)}
        handleSaved={() => {
          editing = false;
          load();
        }}
        {xfetch}
        {notifications}
      />
    {/if}
    {#if removing}
      <DeleteConfirmation
        toggleDelete={() => (removing = null)}
        handleDelete={remove}
        confirmText={$LL.initiativeItemRemoveConfirm()}
        confirmBtnText={$LL.initiativeItemRemove()}
      />
    {/if}
  </div>
{/if}
