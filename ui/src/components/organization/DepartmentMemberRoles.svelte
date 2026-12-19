<script lang="ts">
  import { onMount } from 'svelte';

  import TableContainer from '../table/TableContainer.svelte';
  import DisabledBadge from '../global/DisabledBadge.svelte';
  import TableNav from '../table/TableNav.svelte';
  import Table from '../table/Table.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';
  import OrgMemberRolesForm from './OrgMemberRolesForm.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationUserRole } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    departmentId: string;
    canManage?: boolean;
    /** changes when the department's roles do, so that the members' are read again */
    version?: number;
    handleChanged?: () => void;
  }

  let {
    xfetch,
    notifications,
    apiPrefix,
    departmentId,
    canManage = false,
    version = 0,
    handleChanged = () => {},
  }: Props = $props();

  let members = $state<{ id: string; name: string; disabled?: boolean }[]>([]);
  let memberRoles = $state<OrganizationUserRole[]>([]);
  let editing = $state<{ id: string; name: string } | null>(null);

  const get = (path: string) =>
    xfetch(`${apiPrefix}${path}`)
      .then(res => res.json())
      .then(result => result.data);

  function load() {
    Promise.all([get('/users?limit=1000&offset=0'), get('/user-roles')])
      .then(([users, held]) => {
        members = users;
        memberRoles = held;
      })
      .catch(() => notifications.danger($LL.orgRolesGetError()));
  }

  onMount(load);

  $effect(() => {
    if (version > 0) load();
  });
</script>

<TableContainer>
  <TableNav title={$LL.orgDepartmentMemberRoles()} createBtnEnabled={false} />
  <Table>
    {#snippet header()}
      <tr>
        <HeadCol>{$LL.name()}</HeadCol>
        <HeadCol>{$LL.orgRoles()}</HeadCol>
        {#if canManage}
          <HeadCol type="action"><span class="sr-only">{$LL.actions()}</span></HeadCol>
        {/if}
      </tr>
    {/snippet}
    {#snippet body({ class: className })}
      <tbody class={className}>
        {#each members as member, i (member.id)}
          <TableRow itemIndex={i}>
            <RowCol><span class="font-medium text-gray-900 dark:text-gray-200">{member.name}</span>
              {#if member.disabled}
                <DisabledBadge />
              {/if}
            </RowCol>
            <RowCol>
              <span data-testid="department-member-roles">
                {memberRoles
                  .filter(r => r.userId === member.id)
                  .map(r => r.name)
                  .join(', ')}
              </span>
            </RowCol>
            {#if canManage}
              <RowCol type="action">
                <button
                  type="button"
                  class="text-blue-500 hover:underline dark:text-sky-400"
                  aria-label="{$LL.orgDepartmentAssignRoles()}: {member.name}"
                  onclick={() => (editing = member)}
                >
                  {$LL.orgDepartmentAssignRoles()}
                </button>
              </RowCol>
            {/if}
          </TableRow>
        {/each}
      </tbody>
    {/snippet}
  </Table>
</TableContainer>

{#if editing}
  <OrgMemberRolesForm
    {xfetch}
    {notifications}
    {apiPrefix}
    {departmentId}
    member={editing}
    held={memberRoles.filter(r => r.userId === editing?.id)}
    toggleClose={() => (editing = null)}
    handleSaved={() => {
      editing = null;
      load();
      handleChanged();
    }}
  />
{/if}
