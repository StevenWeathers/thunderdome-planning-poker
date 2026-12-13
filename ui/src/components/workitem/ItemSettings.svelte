<script lang="ts">
  import { onMount } from 'svelte';
  import Table from '../table/Table.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import CrudActions from '../table/CrudActions.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import ItemBadge from './ItemBadge.svelte';
  import ItemLookupForm from './ItemLookupForm.svelte';
  import ItemWorkflowSettings from './ItemWorkflowSettings.svelte';

  import LL from '../../i18n/i18n-svelte';
  import { validateUserIsAdmin } from '../../validationUtils';
  import { user } from '../../stores';
  import { apiErrorCode, itemCategoryName, itemLookupName } from './itemLookups';
  import { rememberCustomFields } from './customFields';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { CustomField, ItemLookup, ItemLookupKind, ItemLookups } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    isEntityAdmin?: boolean;
    apiPrefix: string;
  }

  let { xfetch, notifications, isEntityAdmin = false, apiPrefix }: Props = $props();

  let lookups = $state<ItemLookups>({ types: [], statuses: [], priorities: [] });
  let customFields = $state<CustomField[]>([]);
  let form = $state<{ kind: ItemLookupKind; entry: ItemLookup | null } | null>(null);
  let removal = $state<{ kind: ItemLookupKind; entry: ItemLookup } | null>(null);

  const canManage = $derived(validateUserIsAdmin($user) || isEntityAdmin);

  const sections = $derived([
    {
      kind: 'types' as ItemLookupKind,
      title: $LL.workItemTypes(),
      create: $LL.workItemTypeCreate(),
      edit: $LL.workItemTypeEdit(),
    },
    {
      kind: 'statuses' as ItemLookupKind,
      title: $LL.workItemStatuses(),
      create: $LL.workItemStatusCreate(),
      edit: $LL.workItemStatusEdit(),
    },
    {
      kind: 'priorities' as ItemLookupKind,
      title: $LL.workItemPriorities(),
      create: $LL.workItemPriorityCreate(),
      edit: $LL.workItemPriorityEdit(),
    },
  ]);
  const formSection = $derived(sections.find(section => section.kind === form?.kind));

  function getLookups() {
    xfetch(`${apiPrefix}/item-lookups`)
      .then(res => res.json())
      .then(result => {
        lookups = result.data;
        customFields = result.data.customFields ?? [];
        rememberCustomFields(customFields);
      })
      .catch(() => {
        notifications.danger($LL.workItemLookupsError());
      });
  }

  function handleSaved() {
    form = null;
    getLookups();
  }

  // new entries go after the others
  function nextOrder(kind: ItemLookupKind) {
    return Math.max(0, ...lookups[kind].map(entry => entry.sortOrder)) + 10;
  }

  function setHidden(kind: ItemLookupKind, entry: ItemLookup, hidden: boolean) {
    xfetch(`${apiPrefix}/item-lookups/${kind}/${entry.id}/hidden`, { method: 'PUT', body: { hidden } })
      .then(getLookups)
      .catch(async error => {
        const required = (await apiErrorCode(error)) === 'ITEM_LOOKUP_REQUIRED';
        notifications.danger(required ? $LL.workItemLookupRequired() : $LL.workItemLookupSaveError());
      });
  }

  function handleRemove() {
    if (!removal) {
      return;
    }
    const { kind, entry } = removal;
    removal = null;

    xfetch(`${apiPrefix}/item-lookups/${kind}/${entry.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.workItemLookupRemoved());
        getLookups();
      })
      .catch(async error => {
        const code = await apiErrorCode(error);
        if (code === 'ITEM_LOOKUP_IN_USE') {
          notifications.danger($LL.workItemLookupInUse());
        } else if (code === 'ITEM_LOOKUP_REQUIRED') {
          notifications.danger($LL.workItemLookupRequired());
        } else {
          notifications.danger($LL.workItemLookupRemoveError());
        }
      });
  }

  function source(entry: ItemLookup) {
    if (entry.isGlobal) {
      return $LL.workItemSourceDefault();
    }

    return entry.inherited ? $LL.workItemSourceInherited() : $LL.workItemSourceCustom();
  }

  onMount(getLookups);
</script>

<div class="w-full space-y-8" data-testid="item-settings">
  {#each sections as section (section.kind)}
    <TableContainer>
      <TableNav
        title={section.title}
        createBtnEnabled={canManage}
        createBtnText={section.create}
        createButtonHandler={() => (form = { kind: section.kind, entry: null })}
        createBtnTestId="item-{section.kind}-create"
      />
      <Table>
        {#snippet header()}
          <tr>
            <HeadCol>{$LL.name()}</HeadCol>
            {#if section.kind === 'statuses'}
              <HeadCol>{$LL.workItemCategory()}</HeadCol>
            {/if}
            <HeadCol>{$LL.workItemSource()}</HeadCol>
            <HeadCol type="action"><span class="sr-only">{$LL.actions()}</span></HeadCol>
          </tr>
        {/snippet}
        {#snippet body({ class: className })}
          <tbody class={className}>
            {#each lookups[section.kind] as entry, i (entry.id)}
              <TableRow itemIndex={i}>
                <RowCol>
                  <div
                    class="font-medium text-gray-900 dark:text-gray-200 {entry.hidden ? 'opacity-50' : ''}"
                    data-testid="item-lookup-name"
                  >
                    <ItemBadge {entry} kind={section.kind} />
                  </div>
                  {#if entry.hidden}
                    <div class="text-sm text-gray-500 dark:text-gray-400">
                      {entry.hiddenByParent ? $LL.workItemHiddenByParent() : $LL.workItemHidden()}
                    </div>
                  {/if}
                </RowCol>
                {#if section.kind === 'statuses'}
                  <RowCol>
                    {entry.category ? itemCategoryName(entry.category, $LL) : ''}
                    {#if entry.notDelivered}
                      <div class="text-sm text-gray-500 dark:text-gray-400">{$LL.workItemNotDelivered()}</div>
                    {/if}
                  </RowCol>
                {/if}
                <RowCol>{source(entry)}</RowCol>
                <RowCol type="action">
                  {#if canManage}
                    <div class="flex items-center justify-end gap-2">
                      {#if !entry.hiddenByParent}
                        <HollowButton
                          onClick={() => setHidden(section.kind, entry, !entry.hidden)}
                          testid="item-lookup-toggle-hidden"
                          options={{
                            'aria-label': `${entry.hidden ? $LL.workItemShow() : $LL.workItemHide()} ${itemLookupName(entry, section.kind, $LL)}`,
                          }}
                        >
                          {entry.hidden ? $LL.workItemShow() : $LL.workItemHide()}
                        </HollowButton>
                      {/if}
                      {#if !entry.isGlobal && !entry.inherited}
                        <CrudActions
                          editBtnClickHandler={() => (form = { kind: section.kind, entry })}
                          deleteBtnClickHandler={() => (removal = { kind: section.kind, entry })}
                        />
                      {/if}
                    </div>
                  {/if}
                </RowCol>
              </TableRow>
            {/each}
          </tbody>
        {/snippet}
      </Table>
    </TableContainer>
  {/each}

  <ItemWorkflowSettings {xfetch} {notifications} {apiPrefix} {lookups} {canManage} {customFields} />

  {#if form && formSection}
    <ItemLookupForm
      kind={form.kind}
      title={form.entry ? formSection.edit : formSection.create}
      entry={form.entry}
      nextOrder={nextOrder(form.kind)}
      toggleClose={() => (form = null)}
      {handleSaved}
      {apiPrefix}
      {xfetch}
      {notifications}
    />
  {/if}

  {#if removal}
    <DeleteConfirmation
      toggleDelete={() => (removal = null)}
      handleDelete={handleRemove}
      confirmText={$LL.workItemLookupRemoveConfirm({ name: removal.entry.name })}
      confirmBtnText={$LL.remove()}
    />
  {/if}
</div>
