<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, Trash2 } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import ObjectiveForm from './ObjectiveForm.svelte';
  import ObjectiveProgress from './ObjectiveProgress.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { statusKey } from './objectiveLabels';
  import {

    objectiveHref,
    objectiveQuery,
    objectiveScopeOf,
    objectiveStatuses,
    objectiveTree,
    quarterOptions,
    type ObjectivePerson,
    type ObjectiveTeam,
  } from './objectiveScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Objective, ObjectiveFilter, ObjectiveTreeNode } from '../../types/objective';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the objectives */
    apiPrefix: string;
    /** the teams to filter by, when the owner has more than one */
    teams: ObjectiveTeam[];
    /** may create, change and delete objectives */
    canManage: boolean;
  }

  let { xfetch, notifications, apiPrefix, teams, canManage }: Props = $props();

  const noFilter: ObjectiveFilter = { period: '', ownerId: '', teamId: '', status: '' };

  let filter = $state<ObjectiveFilter>({ ...noFilter });
  let objectives = $state<Objective[]>([]);
  let ready = $state(false);
  let showCreate = $state(false);
  let editing = $state<Objective | null>(null);
  let deleting = $state<Objective | null>(null);

  const filtered = $derived(JSON.stringify(filter) !== JSON.stringify(noFilter));
  const tree = $derived(objectiveTree(objectives));
  const periods = quarterOptions();
  // the people who own what is listed, to filter by
  let owners = $state<ObjectivePerson[]>([]);

  function load() {
    xfetch(`${apiPrefix}/objectives${objectiveQuery(filter)}`)
      .then(res => res.json())
      .then(result => {
        objectives = result.data;
        ready = true;
        if (!filtered) {
          const seen = new Map<string, string>();
          for (const objective of result.data as Objective[]) {
            if (objective.ownerId) seen.set(objective.ownerId, objective.ownerName ?? '');
          }
          owners = [...seen].map(([id, name]) => ({ id, name }));
        }
      })
      .catch(() => notifications.danger($LL.objectivesError()));
  }


  function handleDelete() {
    const objective = deleting;
    deleting = null;
    if (!objective) return;

    xfetch(`${objectiveScopeOf(objective).apiPrefix}/objectives/${objective.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.objectiveDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.objectiveDeleteError()));
  }

  function saved() {
    showCreate = false;
    editing = null;
    load();
  }

  onMount(() => {
    load();
  });

  const inputClass =
    'rounded border border-gray-300 bg-white px-3 py-2 text-gray-700 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';
</script>

{#snippet node(item: ObjectiveTreeNode, depth: number)}
  {@const objective = item.objective}
  <li data-testid="objective-row">
    <div
      class="rounded-lg bg-white p-4 shadow dark:bg-gray-800 {objective.context ? 'opacity-75' : ''}"
      style="margin-inline-start: {Math.min(depth, 4) * 1.5}rem"
    >
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="min-w-0">
          <a
            class="break-words text-lg font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href={objectiveHref(objective)}
          >
            {objective.title}
          </a>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            <span data-testid="objective-scope">{objective.scopeName}</span>
            · {objective.periodStart} – {objective.periodEnd}
            {#if objective.ownerName}
              · <span data-testid="objective-owner">{objective.ownerName}</span>
            {/if}
            {#if objective.context}
              · <span class="italic">{$LL.objectiveContext()}</span>
            {/if}
          </p>
        </div>
        <div class="flex items-center gap-3">
          <ObjectiveProgress progress={objective.progress} status={objective.status} label={objective.title} />
          {#if canManage && !objective.context}
            <button
              type="button"
              class="text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white"
              aria-label="{$LL.edit()} {objective.title}"
              onclick={() => (editing = objective)}
              data-testid="objective-edit"
            >
              <Pencil class="h-4 w-4" />
            </button>
            <button
              type="button"
              class="text-gray-600 hover:text-red-600 dark:text-gray-400"
              aria-label="{$LL.delete()} {objective.title}"
              onclick={() => (deleting = objective)}
              data-testid="objective-delete"
            >
              <Trash2 class="h-4 w-4" />
            </button>
          {/if}
        </div>
      </div>
    </div>
  </li>
  {#each item.children as child (child.objective.id)}
    {@render node(child, depth + 1)}
  {/each}
{/snippet}

<div class="text-gray-800 dark:text-gray-200">
  <div class="mb-4 flex flex-wrap items-end justify-between gap-3">
    <form class="flex flex-wrap items-end gap-3" onsubmit={event => event.preventDefault()} role="search">
      <SelectInput
        bind:value={filter.period}
        onchange={load}
        aria-label={$LL.objectivePeriod()}
        data-testid="objectives-filter-period"
      >
        <option value="">{$LL.objectiveAnyPeriod()}</option>
        {#each periods as period (period)}
          <option value={period}>{period.replace('-', ' ')}</option>
        {/each}
      </SelectInput>
      <SelectInput
        bind:value={filter.ownerId}
        onchange={load}
        aria-label={$LL.objectiveOwner()}
        data-testid="objectives-filter-owner"
      >
        <option value="">{$LL.objectiveAnyOwner()}</option>
        {#each owners as owner (owner.id)}
          <option value={owner.id}>{owner.name}</option>
        {/each}
      </SelectInput>
      {#if teams.length > 1}
        <SelectInput
          bind:value={filter.teamId}
          onchange={load}
          aria-label={$LL.objectiveTeam()}
          data-testid="objectives-filter-team"
        >
          <option value="">{$LL.objectiveAnyTeam()}</option>
          {#each teams as team (team.id)}
            <option value={team.id}>{team.name}</option>
          {/each}
        </SelectInput>
      {/if}
      <SelectInput
        bind:value={filter.status}
        onchange={load}
        aria-label={$LL.objectiveStatus()}
        data-testid="objectives-filter-status"
      >
        <option value="">{$LL.objectiveAnyStatus()}</option>
        {#each objectiveStatuses as status (status)}
          <option value={status}>{$LL[statusKey(status)]()}</option>
        {/each}
      </SelectInput>
    </form>
    {#if canManage}
      <SolidButton onClick={() => (showCreate = true)} testid="objective-create">{$LL.objectiveCreate()}</SolidButton>
    {/if}
  </div>

  {#if ready && objectives.length === 0}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="objectives-none">
      {filtered ? $LL.objectivesNoMatch() : $LL.objectivesNone()}
    </p>
  {:else}
    <ul class="space-y-3" data-testid="objectives-tree">
      {#each tree as item (item.objective.id)}
        {@render node(item, 0)}
      {/each}
    </ul>
  {/if}

  {#if showCreate || editing}
    <ObjectiveForm
      objective={editing}
      apiPrefix={editing ? objectiveScopeOf(editing).apiPrefix : apiPrefix}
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
      confirmText={$LL.objectiveDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
</div>
