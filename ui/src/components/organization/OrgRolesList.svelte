<script lang="ts">
  import { onMount } from 'svelte';
  import { ArrowDown, ArrowUp, Check } from '@lucide/svelte';

  import Table from '../table/Table.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import CrudActions from '../table/CrudActions.svelte';
  import OrgRoleDelete from './OrgRoleDelete.svelte';
  import OrgRoleForm from './OrgRoleForm.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationRole } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    canManage?: boolean;
  }

  let { xfetch, notifications, apiPrefix, canManage = false }: Props = $props();

  let roles = $state<OrganizationRole[]>([]);
  let showForm = $state(false);
  let editRole = $state<OrganizationRole | null>(null);
  let removeRole = $state<OrganizationRole | null>(null);
  let reordering = $state(false);

  const groups = $derived([...new Set(roles.map(r => r.group).filter(Boolean))]);
  const accessLabels = $derived({
    none: $LL.orgRoleAccessNone(),
    direct: $LL.orgRoleAccessDirect(),
    all: $LL.orgRoleAccessAll(),
  });

  function getRoles() {
    return xfetch(`${apiPrefix}/roles`)
      .then(res => res.json())
      .then(result => {
        roles = result.data;
      })
      .catch(() => {
        notifications.danger($LL.orgRolesGetError());
      });
  }

  function openForm(role: OrganizationRole | null) {
    editRole = role;
    showForm = true;
  }

  function closeForm() {
    showForm = false;
    editRole = null;
  }

  function handleSaved() {
    closeForm();
    getRoles();
  }

  function handleRemove(replacementRoleId: string) {
    const query = replacementRoleId ? `?replacementRoleId=${replacementRoleId}` : '';

    xfetch(`${apiPrefix}/roles/${removeRole?.id}${query}`, { method: 'DELETE' })
      .then(() => {
        removeRole = null;
        notifications.success($LL.orgRoleDeleteSuccess());
        getRoles();
      })
      .catch(() => {
        notifications.danger($LL.orgRoleDeleteError());
      });
  }

  function move(index: number, by: number) {
    const roleIds = roles.map(r => r.id);
    [roleIds[index], roleIds[index + by]] = [roleIds[index + by], roleIds[index]];
    reordering = true;

    xfetch(`${apiPrefix}/roles/order`, { method: 'PUT', body: { roleIds } })
      .then(getRoles)
      .catch(() => {
        notifications.danger($LL.orgRoleReorderError());
      })
      .finally(() => {
        reordering = false;
      });
  }

  onMount(() => {
    getRoles();
  });
</script>

<div class="w-full">
  <TableContainer>
    <TableNav
      title={$LL.orgRoles()}
      createBtnEnabled={canManage}
      createBtnText={$LL.orgRoleAdd()}
      createButtonHandler={() => openForm(null)}
      createBtnTestId="org-role-add"
    />
    <p class="px-4 pb-4 text-sm text-gray-500 dark:text-gray-400">{$LL.orgRolesHelp()}</p>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.orgRoleName()}</HeadCol>
          <HeadCol>{$LL.orgRoleGroup()}</HeadCol>
          <HeadCol>{$LL.orgRoleKind()}</HeadCol>
          <HeadCol>{$LL.orgRoleRequestFeedback()}</HeadCol>
          <HeadCol>{$LL.orgRoleWriteReviews()}</HeadCol>
          <HeadCol>{$LL.orgRoleReviewAccess()}</HeadCol>
          <HeadCol>{$LL.orgRoleMembers()}</HeadCol>
          {#if canManage}
            <HeadCol type="action"><span class="sr-only">{$LL.actions()}</span></HeadCol>
          {/if}
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each roles as role, i (role.id)}
            <TableRow itemIndex={i}>
              <RowCol>
                <div class="font-medium text-gray-900 dark:text-gray-200" data-testid="org-role-name">
                  {role.name}
                </div>
              </RowCol>
              <RowCol>{role.group}</RowCol>
              <RowCol>{role.kind === 'support' ? $LL.orgRoleKindSupport() : $LL.orgRoleKindReporting()}</RowCol>
              <RowCol>
                {#if role.canRequestFeedback}
                  <Check class="h-5 w-5 text-green-600 dark:text-lime-400" aria-label={$LL.orgRoleRequestFeedback()} />
                {/if}
              </RowCol>
              <RowCol>
                {#if role.canWriteReviews}
                  <Check class="h-5 w-5 text-green-600 dark:text-lime-400" aria-label={$LL.orgRoleWriteReviews()} />
                {/if}
              </RowCol>
              <RowCol>{accessLabels[role.reviewAccess]}</RowCol>
              <RowCol><span data-testid="org-role-members">{role.memberCount}</span></RowCol>
              {#if canManage}
                <RowCol type="action">
                  <CrudActions
                    editBtnClickHandler={() => openForm(role)}
                    deleteBtnClickHandler={() => (removeRole = role)}
                  >
                    <button
                      type="button"
                      class="hover:text-blue-500 disabled:opacity-30"
                      onclick={() => move(i, -1)}
                      disabled={reordering || i === 0}
                      aria-label="{$LL.orgRoleMoveUp()}: {role.name}"
                    >
                      <ArrowUp />
                    </button>
                    <button
                      type="button"
                      class="hover:text-blue-500 disabled:opacity-30"
                      onclick={() => move(i, 1)}
                      disabled={reordering || i === roles.length - 1}
                      aria-label="{$LL.orgRoleMoveDown()}: {role.name}"
                    >
                      <ArrowDown />
                    </button>
                  </CrudActions>
                </RowCol>
              {/if}
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
  </TableContainer>

  {#if showForm}
    <OrgRoleForm
      role={editRole}
      {groups}
      toggleClose={closeForm}
      {handleSaved}
      {apiPrefix}
      {xfetch}
      {notifications}
    />
  {/if}

  {#if removeRole}
    <OrgRoleDelete role={removeRole} {roles} toggleClose={() => (removeRole = null)} handleDelete={handleRemove} />
  {/if}
</div>
