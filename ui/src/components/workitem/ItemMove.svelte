<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { apiErrorCode, itemLookupName } from './itemLookups';
  import { cloneTitle } from './childrenToMove';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type {
    ItemLookup,
    ItemLookupKind,
    ItemMoveChoice,
    ItemMovePreview,
    ItemMoveUsed,
    WorkItem,
  } from '../../types/workitem';

  interface Props {
    projectId: string;
    item: WorkItem;
    /** clone leaves the item where it is and makes a copy in the target */
    mode?: 'move' | 'clone';
    xfetch: ApiClient;
    notifications: NotificationService;
    onMoved: (moved: WorkItem) => void;
    toggleClose: () => void;
  }

  let { projectId, item, mode = 'move', xfetch, notifications, onMoved, toggleClose }: Props = $props();

  const cloning = $derived(mode === 'clone');
  const title = $derived(
    cloning ? $LL.workItemCloneToTitle({ key: item.itemKey }) : $LL.workItemMoveTitle({ key: item.itemKey }),
  );

  type ProjectOption = { id: string; name: string; projectKey: string };

  // what the target offers is read again whenever another project is chosen
  const kinds = [
    { kind: 'types', preview: 'types', label: () => $LL.workItemTypes() },
    { kind: 'statuses', preview: 'statuses', label: () => $LL.workItemStatuses() },
    { kind: 'priorities', preview: 'priorities', label: () => $LL.workItemPriorities() },
  ] as const;

  const createValue = '__create__';

  let projects = $state<ProjectOption[]>([]);
  let loaded = $state(false);
  let targetId = $state('');
  let preview = $state<ItemMovePreview | null>(null);
  let needsSubscription = $state(false);
  // the choice for each type, status and priority in use, by its id: an entry of the target, 'create' or none
  let choices = $state<Record<ItemLookupKind, Record<string, string>>>({ types: {}, statuses: {}, priorities: {} });
  let moving = $state(false);

  const target = $derived(projects.find(project => project.id === targetId));

  onMount(() => {
    // a move is checked when previewed, a clone is only offered where the person can make items
    xfetch(cloning ? `/api/projects/${projectId}/transfer-targets` : `/api/users/${$user.id}/projects?limit=1000`)
      .then(res => res.json())
      .then(result => {
        projects = (result.data ?? []).filter((project: ProjectOption) => project.id !== projectId);
      })
      .catch(() => notifications.danger($LL.workItemMovePreviewError()))
      .finally(() => (loaded = true));
  });

  function chooseTarget(event: Event) {
    targetId = (event.currentTarget as HTMLSelectElement).value;
    preview = null;
    needsSubscription = false;
    if (!targetId) {
      return;
    }
    const chosen = targetId;

    xfetch(`/api/projects/${projectId}/items/${item.id}/${mode}-preview?targetProjectId=${chosen}`)
      .then(res => res.json())
      .then(result => {
        if (chosen !== targetId) {
          return;
        }
        preview = result.data;
        // an entry with a match in the target is kept as that one, others wait for a choice
        choices = {
          types: Object.fromEntries(result.data.types.map((used: ItemMoveUsed) => [used.id, used.suggestedId])),
          statuses: Object.fromEntries(result.data.statuses.map((used: ItemMoveUsed) => [used.id, used.suggestedId])),
          priorities: Object.fromEntries(
            result.data.priorities.map((used: ItemMoveUsed) => [used.id, used.suggestedId]),
          ),
        };
      })
      .catch(async error => {
        const code = await apiErrorCode(error);
        if (code === 'ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED') {
          needsSubscription = true;
        } else {
          notifications.danger(
            code === 'PROJECT_MEMBERSHIP_REQUIRED' && !cloning ? $LL.workItemMoveNotMember() : $LL.workItemMovePreviewError(),
          );
        }
        targetId = '';
      });
  }

  const offered = (entries: ItemLookup[]) => entries.filter(entry => !entry.hidden);

  // a type or status needs a match, a priority may go without
  const complete = $derived(
    preview !== null &&
      kinds.every(({ kind, preview: key }) =>
        preview![key].every(used => kind === 'priorities' || Boolean(choices[kind][used.id])),
      ),
  );

  function toBody() {
    const body: Record<string, Record<string, ItemMoveChoice>> & { targetProjectId?: string } = {
      types: {},
      statuses: {},
      priorities: {},
    };
    for (const { kind } of kinds) {
      for (const [id, value] of Object.entries(choices[kind])) {
        body[kind][id] = value === createValue ? { id: '', create: true } : { id: value, create: false };
      }
    }

    return { ...body, targetProjectId: targetId };
  }

  function move(event: SubmitEvent) {
    event.preventDefault();
    if (!complete || moving) {
      return;
    }
    moving = true;

    const sent = cloning
      ? xfetch(`/api/projects/${projectId}/items/${item.id}/clone`, {
          method: 'POST',
          body: { ...toBody(), title: cloneTitle($LL.workItemCloneTitle({ title: item.title })) },
        })
      : xfetch(`/api/projects/${projectId}/items/${item.id}/project`, { method: 'PUT', body: toBody() });

    sent
      .then(res => res.json())
      .then(result => {
        notifications.success(
          cloning ? $LL.workItemCloned({ key: result.data.itemKey }) : $LL.workItemMoved({ key: result.data.itemKey }),
        );
        onMoved(result.data);
      })
      .catch(async error => {
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED'
            ? cloning
            ? $LL.workItemCloneToSubscription()
            : $LL.workItemMoveSubscription()
            : code === 'ITEM_MOVE_INVALID' || code === 'ITEM_MOVE_MAPPING_REQUIRED'
              ? $LL.workItemMoveInvalid()
              : cloning
                ? $LL.workItemCloneError()
                : $LL.workItemMoveError(),
        );
      })
      .finally(() => (moving = false));
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={title} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={move} class="space-y-4 text-gray-800 dark:text-gray-200" data-testid="item-move">
    <h2 class="text-2xl font-semibold">{title}</h2>

    {#if loaded && projects.length === 0}
      <p>{cloning ? $LL.workItemCloneToNoProjects() : $LL.workItemMoveNoProjects()}</p>
    {:else}
      <label class="block">
        <span class="mb-1 block font-semibold">{cloning ? $LL.diagramTargetProject() : $LL.workItemMoveTarget()}</span>
        <SelectInput value={targetId} onchange={chooseTarget} data-testid="item-move-target">
          <option value="">{$LL.workItemMoveChooseProject()}</option>
          {#each projects as project (project.id)}
            <option value={project.id}>{project.name} ({project.projectKey})</option>
          {/each}
        </SelectInput>
      </label>
    {/if}

    {#if needsSubscription}
      <p
        class="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-200"
        data-testid="item-move-subscription"
      >
        {cloning ? $LL.workItemCloneToSubscription() : $LL.workItemMoveSubscription()}
      </p>
    {/if}

    {#if preview && target}
      {#if cloning}
        <p data-testid="item-move-summary">{$LL.workItemCloneToSummary()}</p>
        {#if preview.droppedAssignees?.length}
          <p data-testid="item-clone-dropped-assignees">
            {$LL.workItemCloneDroppedAssignees({ names: preview.droppedAssignees.join(', ') })}
          </p>
        {/if}
        {#if preview.droppedSkills?.length}
          <p>{$LL.workItemCloneDroppedSkills({ names: preview.droppedSkills.join(', ') })}</p>
        {/if}
      {:else}
        <p data-testid="item-move-summary">{$PL.workItemMoveSummary({ count: preview.count })}</p>
      {/if}

      {#each kinds as { kind, preview: key, label } (kind)}
        {#if preview[key].length}
          <fieldset class="space-y-2">
            <legend class="font-semibold">{label()}</legend>
            {#each preview[key] as used (used.id)}
              <div class="grid items-center gap-2 sm:grid-cols-2">
                <span>
                  {itemLookupName(used, kind, $LL)}
                  <span class="text-sm text-gray-500 dark:text-gray-400">· {used.count}</span>
                </span>
                <SelectInput
                  bind:value={choices[kind][used.id]}
                  aria-label={itemLookupName(used, kind, $LL)}
                  data-testid="item-move-{kind}-{used.id}"
                >
                  {#if kind === 'priorities'}
                    <option value="">{$LL.workItemNone()}</option>
                  {:else if !used.suggestedId}
                    <option value="" disabled>{$LL.workItemMoveChoose()}</option>
                  {/if}
                  <!-- a pitch stays one where no new ones are made -->
                  {#each preview.target[kind].filter(entry => !entry.hidden || (entry.isPitch && used.isPitch)) as entry (entry.id)}
                    <option value={entry.id}>{itemLookupName(entry, kind, $LL)}</option>
                  {/each}
                  {#if preview.canCreate && (kind !== 'types' || used.hierarchyLevel === 1)}
                    <option value={createValue}>{$LL.workItemMoveCreate({ name: itemLookupName(used, kind, $LL) })}</option>
                  {/if}
                </SelectInput>
              </div>
            {/each}
          </fieldset>
        {/if}
      {/each}
    {/if}

    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose} testid="item-move-cancel">{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={!complete || moving} testid="item-move-submit">
        {cloning ? $LL.workItemClone() : $LL.workItemMoveSubmit()}
      </SolidButton>
    </div>
  </form>
</Modal>
