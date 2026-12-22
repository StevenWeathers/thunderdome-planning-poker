<script lang="ts">
  import type { Snippet } from 'svelte';
  import { tick } from 'svelte';
  import ItemList from './ItemList.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    parent: WorkItem;
    children: WorkItem[];
    lookups: ItemLookups;
    projectId: string;
    projectPrefix: string;
    onAdded: () => void;
    /** opens the full form for a child */
    onAddDetailed: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** an archived item gets no new children */
    readOnly?: boolean;
    /** what the items are called here, when not sub-items */
    title?: string;
    /** lists the items in place of the usual rows */
    list?: Snippet;
  }

  let {
    parent,
    children,
    lookups,
    projectId,
    projectPrefix,
    onAdded,
    onAddDetailed,
    xfetch,
    notifications,
    readOnly = false,
    title: heading,
    list,
  }: Props = $props();

  const parentLevel = $derived(lookups.types.find(type => type.id === parent.typeId)?.hierarchyLevel);
  // an item's children are one level down, so the lowest level has none to offer
  const childTypes = $derived(
    readOnly || parentLevel === undefined
      ? []
      : lookups.types.filter(type => type.hierarchyLevel === parentLevel + 1 && !type.hidden),
  );
  const quickType = $derived(childTypes.find(type => type.isGlobal && type.key === 'story') ?? childTypes[0]);
  // children closed without being delivered are neither done nor still to do, so progress leaves them out
  const statuses = $derived(children.map(child => lookups.statuses.find(status => status.id === child.statusId)));
  const counted = $derived(statuses.filter(status => !status?.notDelivered).length);
  const done = $derived(statuses.filter(status => status?.category === 'done' && !status.notDelivered).length);

  let title = $state('');
  let saving = $state(false);
  let adding = $state(false);
  let input = $state<TextInput>();

  async function toggleAdding() {
    adding = !adding;
    title = '';
    await tick();
    input?.focus();
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      // only the adding ends, not what is around it
      event.preventDefault();
      event.stopPropagation();
      toggleAdding();
    }
  }

  function quickAdd(event: Event) {
    event.preventDefault();
    if (!quickType || !title.trim() || saving) {
      return;
    }
    saving = true;

    xfetch(`${projectPrefix}/items`, { method: 'POST', body: { title, typeId: quickType.id, parentId: parent.id } })
      .then(() => {
        title = '';
        onAdded();
      })
      .catch(() => {
        notifications.danger($LL.workItemSaveError());
      })
      .finally(() => (saving = false));
  }
</script>

{#if childTypes.length || children.length}
  <section aria-labelledby="sub-items" data-testid="sub-items">
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2 id="sub-items" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {heading ?? $LL.workItemChildren()}
      </h2>
      {#if childTypes.length}
        <HollowButton onClick={toggleAdding} testid="item-add-child">
          {adding ? $LL.cancel() : $LL.workItemAddChild()}
        </HollowButton>
      {/if}
    </div>

    {#if children.length}
      <div class="mb-2 flex items-center gap-3 text-sm text-gray-600 dark:text-gray-400">
        <progress class="h-2 flex-1" max={counted || 1} value={done} aria-labelledby="sub-items-progress"></progress>
        <span id="sub-items-progress">{$LL.workItemProgress({ done, total: counted })}</span>
      </div>
      <div class="mb-2 rounded-lg bg-white shadow dark:bg-gray-800">
        {#if list}
          {@render list()}
        {:else}
          <ItemList items={children} {lookups} {projectId} />
        {/if}
      </div>
    {/if}

    {#if adding && childTypes.length}
      <div class="flex flex-wrap gap-2">
        <form class="flex min-w-0 flex-1 gap-2" onsubmit={quickAdd}>
          <div class="min-w-0 flex-1">
            <TextInput
              bind:this={input}
              bind:value={title}
              maxlength={255}
              aria-label={$LL.workItemQuickAdd()}
              placeholder={$LL.workItemQuickAdd()}
              onkeydown={handleKey}
            />
          </div>
          <SolidButton type="submit" disabled={saving || title.trim() === ''} testid="item-quick-add">
            {$LL.workItemAdd()}
          </SolidButton>
        </form>
        <HollowButton onClick={onAddDetailed} testid="item-child-details">{$LL.workItemMoreOptions()}</HollowButton>
      </div>
    {/if}
  </section>
{/if}
