<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, Trash2 } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import InitiativeForm from './InitiativeForm.svelte';
  import InitiativeProgress from './InitiativeProgress.svelte';
  import InitiativePlan from './InitiativePlan.svelte';
  import InitiativeRoadmap from './InitiativeRoadmap.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { initiativeStatusKey } from './initiativeLabels';
  import {
    initiativeHref,
    initiativeQuery,
    initiativeScopeOf,
    initiativeStatuses,
    quarterOptions,
  } from './initiativeScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Initiative, InitiativeFilter, InitiativeView } from '../../types/initiative';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the initiatives */
    apiPrefix: string;
    /** may create, change and delete initiatives and place them on the planning board */
    canManage: boolean;
  }

  let { xfetch, notifications, apiPrefix, canManage }: Props = $props();

  const noFilter: InitiativeFilter = { period: '', ownerId: '', status: '' };
  const views: { id: InitiativeView; label: 'initiativeViewList' | 'initiativeViewPlan' | 'initiativeViewRoadmap' }[] = [
    { id: 'list', label: 'initiativeViewList' },
    { id: 'plan', label: 'initiativeViewPlan' },
    { id: 'roadmap', label: 'initiativeViewRoadmap' },
  ];

  let view = $state<InitiativeView>('list');
  let filter = $state<InitiativeFilter>({ ...noFilter });
  let initiatives = $state<Initiative[]>([]);
  let ready = $state(false);
  let showCreate = $state(false);
  let editing = $state<Initiative | null>(null);
  let deleting = $state<Initiative | null>(null);
  // the people who own what is listed, to filter by
  let owners = $state<{ id: string; name: string }[]>([]);

  const filtered = $derived(JSON.stringify(filter) !== JSON.stringify(noFilter));
  const periods = quarterOptions();

  function load() {
    xfetch(`${apiPrefix}/initiatives${initiativeQuery(filter)}`)
      .then(res => res.json())
      .then(result => {
        initiatives = result.data;
        ready = true;
        if (!filtered) {
          const seen = new Map<string, string>();
          for (const initiative of result.data as Initiative[]) {
            if (initiative.ownerId) seen.set(initiative.ownerId, initiative.ownerName ?? '');
          }
          owners = [...seen].map(([id, name]) => ({ id, name }));
        }
      })
      .catch(() => notifications.danger($LL.initiativesError()));
  }

  function handleDelete() {
    const initiative = deleting;
    deleting = null;
    if (!initiative) return;

    xfetch(`${initiativeScopeOf(initiative).apiPrefix}/initiatives/${initiative.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.initiativeDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.initiativeDeleteError()));
  }

  function saved() {
    showCreate = false;
    editing = null;
    load();
  }

  onMount(load);
</script>

<div class="text-gray-800 dark:text-gray-200">
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
    <div class="flex rounded border border-gray-300 dark:border-gray-700" role="group" aria-label={$LL.initiativeViews()}>
      {#each views as option (option.id)}
        <button
          type="button"
          class="px-4 py-2 text-sm font-semibold first:rounded-s last:rounded-e {view === option.id
            ? 'bg-blue-500 text-white dark:bg-sky-600'
            : 'bg-white text-gray-700 hover:bg-gray-100 dark:bg-gray-800 dark:text-gray-300 dark:hover:bg-gray-700'}"
          aria-pressed={view === option.id}
          onclick={() => (view = option.id)}
          data-testid="initiative-view-{option.id}"
        >
          {$LL[option.label]()}
        </button>
      {/each}
    </div>
    {#if canManage}
      <SolidButton onClick={() => (showCreate = true)} testid="initiative-create">{$LL.initiativeCreate()}</SolidButton>
    {/if}
  </div>

  {#if view === 'plan'}
    <InitiativePlan {xfetch} {notifications} {apiPrefix} {canManage} />
  {:else}
    <form class="mb-4 flex flex-wrap items-end gap-3" onsubmit={event => event.preventDefault()} role="search">
      <SelectInput
        bind:value={filter.period}
        onchange={load}
        aria-label={$LL.initiativePeriod()}
        data-testid="initiatives-filter-period"
      >
        <option value="">{$LL.initiativeAnyPeriod()}</option>
        {#each periods as period (period)}
          <option value={period}>{period.replace('-', ' ')}</option>
        {/each}
      </SelectInput>
      <SelectInput
        bind:value={filter.ownerId}
        onchange={load}
        aria-label={$LL.initiativeOwner()}
        data-testid="initiatives-filter-owner"
      >
        <option value="">{$LL.initiativeAnyOwner()}</option>
        {#each owners as owner (owner.id)}
          <option value={owner.id}>{owner.name}</option>
        {/each}
      </SelectInput>
      <SelectInput
        bind:value={filter.status}
        onchange={load}
        aria-label={$LL.initiativeStatus()}
        data-testid="initiatives-filter-status"
      >
        <option value="">{$LL.initiativeAnyStatus()}</option>
        {#each initiativeStatuses as status (status)}
          <option value={status}>{$LL[initiativeStatusKey(status)]()}</option>
        {/each}
      </SelectInput>
    </form>

    {#if ready && initiatives.length === 0}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="initiatives-none">
        {filtered ? $LL.initiativesNoMatch() : $LL.initiativesNone()}
      </p>
    {:else if view === 'roadmap'}
      <InitiativeRoadmap {initiatives} />
    {:else}
      <ul class="space-y-3" data-testid="initiatives-list">
        {#each initiatives as initiative (initiative.id)}
          <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="initiative-row">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="min-w-0">
                <a
                  class="break-words text-lg font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href={initiativeHref(initiative)}
                >
                  {initiative.title}
                </a>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  <span data-testid="initiative-scope">{initiative.scopeName}</span>
                  · {initiative.startDate} – {initiative.endDate}
                  {#if initiative.ownerName}
                    · <span data-testid="initiative-owner">{initiative.ownerName}</span>
                  {/if}
                  · {$LL.initiativeWorkDone({ done: initiative.workDone, total: initiative.workTotal })}
                </p>
              </div>
              <div class="flex items-center gap-3">
                <InitiativeProgress progress={initiative.progress} status={initiative.status} label={initiative.title} />
                {#if canManage}
                  <button
                    type="button"
                    class="text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white"
                    aria-label="{$LL.edit()} {initiative.title}"
                    onclick={() => (editing = initiative)}
                    data-testid="initiative-edit"
                  >
                    <Pencil class="h-4 w-4" />
                  </button>
                  <button
                    type="button"
                    class="text-gray-600 hover:text-red-600 dark:text-gray-400"
                    aria-label="{$LL.delete()} {initiative.title}"
                    onclick={() => (deleting = initiative)}
                    data-testid="initiative-delete"
                  >
                    <Trash2 class="h-4 w-4" />
                  </button>
                {/if}
              </div>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}

  {#if showCreate || editing}
    <InitiativeForm
      initiative={editing}
      apiPrefix={editing ? initiativeScopeOf(editing).apiPrefix : apiPrefix}
      toggleClose={() => {
        showCreate = false;
        editing = null;
      }}
      handleSaved={saved}
      {xfetch}
      {notifications}
    />
  {/if}
  {#if deleting}
    <DeleteConfirmation
      toggleDelete={() => (deleting = null)}
      {handleDelete}
      confirmText={$LL.initiativeDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
</div>
