<script lang="ts">
  import { onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';

  import LL from '../../i18n/i18n-svelte';
  import { itemLookupName, workflowFieldName, workflowFields } from './itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { CustomField, ItemLookups, ItemWorkflow, ItemWorkflowField } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    lookups: ItemLookups;
    canManage?: boolean;
    /** the custom fields of the scope, which a status can need */
    customFields?: CustomField[];
  }

  let { xfetch, notifications, apiPrefix, lookups, canManage = false, customFields = [] }: Props = $props();

  let workflows = $state<ItemWorkflow[]>([]);
  let typeId = $state('');
  // the draft is the type's rules as checked boxes: "from>to" for a move, "status:field" for a need
  let moves = $state<string[]>([]);
  let needs = $state<string[]>([]);
  let saving = $state(false);
  // the checkboxes are only shown while editing, a summary of the saved rules is shown otherwise
  let editing = $state(false);

  // what a status can need, the custom fields following the others
  const requirable = $derived<ItemWorkflowField[]>([
    ...workflowFields,
    ...customFields.map(field => `cf.${field.id}` as const),
  ]);
  const types = $derived(lookups.types.filter(entry => !entry.hidden));
  const statuses = $derived(lookups.statuses.filter(entry => !entry.hidden));
  const selected = $derived(workflows.find(workflow => workflow.typeId === typeId));
  const summary = $derived(
    statuses
      .map(status => ({
        status,
        moves: statuses.filter(other =>
          selected?.transitions.some(t => t.fromStatusId === status.id && t.toStatusId === other.id),
        ),
        needs: selected?.requirements.find(req => req.statusId === status.id)?.fields ?? [],
      }))
      .filter(row => row.moves.length || row.needs.length),
  );

  function loadDraft() {
    moves = (selected?.transitions ?? []).map(t => `${t.fromStatusId}>${t.toStatusId}`);
    needs = (selected?.requirements ?? []).flatMap(req => req.fields.map(field => `${req.statusId}:${field}`));
  }

  function getWorkflows() {
    xfetch(`${apiPrefix}/item-workflow`)
      .then(res => res.json())
      .then(result => {
        workflows = Array.isArray(result.data) ? result.data : [];
        loadDraft();
      })
      .catch(() => {
        notifications.danger($LL.workItemWorkflowLoadError());
      });
  }

  // the first type is chosen once the lookups are here
  $effect(() => {
    if (!typeId && types.length) {
      typeId = types.find(entry => entry.key === 'story')?.id ?? types[0].id;
    }
  });

  function toggle(list: string[], value: string, on: boolean) {
    return on ? [...list.filter(existing => existing !== value), value] : list.filter(existing => existing !== value);
  }

  function body() {
    return {
      transitions: moves.map(move => {
        const [fromStatusId, toStatusId] = move.split('>');
        return { fromStatusId, toStatusId };
      }),
      requirements: statuses
        .map(status => ({
          statusId: status.id,
          fields: requirable.filter(field => needs.includes(`${status.id}:${field}`)),
        }))
        .filter(req => req.fields.length),
    };
  }

  function save(payload: ReturnType<typeof body>) {
    saving = true;
    xfetch(`${apiPrefix}/item-workflow/${typeId}`, { method: 'PUT', body: payload })
      .then(() => {
        notifications.success($LL.workItemWorkflowSaved());
        editing = false;
        getWorkflows();
      })
      .catch(() => {
        notifications.danger($LL.workItemWorkflowSaveError());
      })
      .finally(() => {
        saving = false;
      });
  }

  onMount(getWorkflows);

  // choosing another type shows its rules
  $effect(() => {
    typeId;
    editing = false;
    loadDraft();
  });

  function cancel() {
    editing = false;
    loadDraft();
  }

  const boxClass = 'h-4 w-4 rounded border-gray-300 accent-indigo-600 dark:border-gray-600';
</script>

<section class="w-full rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="item-workflow">
  <h2 class="font-rajdhani text-2xl font-semibold uppercase dark:text-white">{$LL.workItemWorkflow()}</h2>
  <p class="mt-1 text-gray-600 dark:text-gray-400">{$LL.workItemWorkflowIntro()}</p>

  {#if types.length}
    <div class="mt-4 max-w-xs">
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="workflow-type">
        {$LL.workItemType()}
      </label>
      <SelectInput id="workflow-type" bind:value={typeId} data-testid="workflow-type">
        {#each types as entry (entry.id)}
          <option value={entry.id}>{itemLookupName(entry, 'types', $LL)}</option>
        {/each}
      </SelectInput>
    </div>

    {#if selected?.inherited}
      <p class="mt-3 text-sm text-gray-600 dark:text-gray-400" data-testid="workflow-inherited">
        {$LL.workItemWorkflowInherited()}
      </p>
    {/if}

    {#if !editing}
      {#if summary.length}
        <ul class="mt-4 space-y-2" data-testid="workflow-summary">
          {#each summary as row (row.status.id)}
            <li class="text-gray-800 dark:text-gray-200">
              <span class="font-semibold">{itemLookupName(row.status, 'statuses', $LL)}</span>
              {#if row.moves.length}
                <span aria-hidden="true">→</span>
                {row.moves.map(other => itemLookupName(other, 'statuses', $LL)).join(', ')}
              {/if}
              {#if row.needs.length}
                <span class="text-gray-600 dark:text-gray-400">
                  · {$LL.workItemWorkflowNeeds()}
                  {row.needs.map(field => workflowFieldName(field as ItemWorkflowField, $LL, customFields)).join(', ')}
                </span>
              {/if}
            </li>
          {/each}
        </ul>
      {:else}
        <p class="mt-4 text-gray-600 dark:text-gray-400" data-testid="workflow-none">{$LL.workItemWorkflowNone()}</p>
      {/if}
      {#if canManage}
        <div class="mt-4">
          <SolidButton onClick={() => (editing = true)} testid="workflow-edit">{$LL.edit()}</SolidButton>
        </div>
      {/if}
    {:else}
    <div class="mt-4 space-y-4">
      {#each statuses as status (status.id)}
        <fieldset class="rounded border border-gray-200 p-3 dark:border-gray-700" data-testid="workflow-status">
          <legend class="px-1 font-semibold dark:text-white">{itemLookupName(status, 'statuses', $LL)}</legend>
          <div class="grid gap-4 md:grid-cols-2">
            <div role="group" aria-label="{itemLookupName(status, 'statuses', $LL)}: {$LL.workItemWorkflowMovesTo()}">
              <div class="mb-1 text-sm font-bold text-gray-700 dark:text-gray-400">
                {$LL.workItemWorkflowMovesTo()}
              </div>
              <div class="flex flex-wrap gap-x-4 gap-y-1">
                {#each statuses.filter(other => other.id !== status.id) as other (other.id)}
                  <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
                    <input
                      type="checkbox"
                      class={boxClass}
                      checked={moves.includes(`${status.id}>${other.id}`)}
                      onchange={event =>
                        (moves = toggle(moves, `${status.id}>${other.id}`, (event.target as HTMLInputElement).checked))}
                    />
                    {itemLookupName(other, 'statuses', $LL)}
                  </label>
                {/each}
              </div>
            </div>
            <div role="group" aria-label="{itemLookupName(status, 'statuses', $LL)}: {$LL.workItemWorkflowRequires()}">
              <div class="mb-1 text-sm font-bold text-gray-700 dark:text-gray-400">
                {$LL.workItemWorkflowRequires()}
              </div>
              <div class="flex flex-wrap gap-x-4 gap-y-1">
                {#each requirable as field (field)}
                  <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
                    <input
                      type="checkbox"
                      class={boxClass}
                      checked={needs.includes(`${status.id}:${field}`)}
                      onchange={event =>
                        (needs = toggle(needs, `${status.id}:${field}`, (event.target as HTMLInputElement).checked))}
                    />
                    {workflowFieldName(field, $LL, customFields)}
                  </label>
                {/each}
              </div>
            </div>
          </div>
        </fieldset>
      {/each}
    </div>

    <div class="mt-4 flex items-center gap-2">
      <SolidButton onClick={() => save(body())} disabled={saving} testid="workflow-save">
        {$LL.workItemWorkflowSave()}
      </SolidButton>
      <HollowButton
        onClick={() => save({ transitions: [], requirements: [] })}
        disabled={saving || !selected || selected.inherited}
        testid="workflow-clear"
      >
        {$LL.workItemWorkflowClear()}
      </HollowButton>
      <HollowButton onClick={cancel} disabled={saving} testid="workflow-cancel">{$LL.cancel()}</HollowButton>
    </div>
    {/if}
  {/if}
</section>
