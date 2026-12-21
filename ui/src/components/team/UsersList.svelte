<script lang="ts">
  import Table from '../table/Table.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';

  import LL from '../../i18n/i18n-svelte';
  import UserAvatar from '../../components/user/UserAvatar.svelte';
  import DisabledBadge from '../global/DisabledBadge.svelte';
  import CountryFlag from '../../components/user/CountryFlag.svelte';
  import AddUser from '../../components/team/AddUser.svelte';
  import UpdateUser from '../../components/team/UpdateUser.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import CrudActions from '../table/CrudActions.svelte';
  import OrgMemberRolesForm from '../organization/OrgMemberRolesForm.svelte';
  import { loadOrgStructure, orgStructureEnabled } from '../organization/orgStructure.svelte';
  import { createEventDispatcher, onMount } from 'svelte';
  import { BadgeCheck, UserCheck, UserX } from '@lucide/svelte';
  import { user as sessionUser } from '../../stores';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { AppConfig } from '../../config';

  import type { AddUserRequest, InviteUserRequest, OrganizationUserRole, UserTitle } from '../../types/team';
  import type { NotificationService } from '../../types/notifications';
  import type { ScimSyncedFields } from '../../types/scim';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    orgId?: string;
    deptId?: string;
    teamPrefix?: string;
    isAdmin?: boolean;
    pageType?: string;
    users?: any;
    getUsers?: any;
  }

  let {
    xfetch,
    notifications,
    orgId = '',
    deptId = '',
    teamPrefix = '',
    isAdmin = false,
    pageType = '',
    users = [],
    getUsers = () => {},
  }: Props = $props();

  const dispatch = createEventDispatcher();

  let showAddUser = $state(false);
  let showUpdateUser = $state(false);
  let updateUser = $state<any>({});
  let titleOptions = $state<string[]>([]);
  let showRemoveUser = $state(false);
  let removeUserId = $state<string | null>(null);
  let memberRoles = $state<OrganizationUserRole[]>([]);
  let rolesUser = $state<any>(null);

  let disableUser = $state<{ id: string; name: string } | null>(null);
  // the members whose title the organization's identity provider keeps
  let managedTitles = $state<string[]>([]);
  // and those it keeps in this department, who can't be removed from it
  let managedHere = $state<string[]>([]);
  // projects have no members of their own to disable
  const canDisable = $derived(pageType !== 'project');

  // org roles are held by members of the organization, so only its own list shows them
  const showOrgRoles = $derived(pageType === 'organization' && orgStructureEnabled(teamPrefix));

  function getMemberRoles() {
    xfetch(`${teamPrefix}/user-roles`)
      .then(res => res.json())
      .then(function (result) {
        memberRoles = result.data;
      })
      .catch(function () {
        notifications.danger($LL.orgMemberRolesGetError());
      });
  }

  onMount(() => {
    const scimPage = pageType === 'organization' || pageType === 'department';
    if (scimPage && orgId && isAdmin && AppConfig.OrgSSOEnabled) {
      xfetch(`/api/organizations/${orgId}/scim/synced-fields`)
        .then(res => res.json())
        .then(function (result) {
          const fields: ScimSyncedFields[] = result.data;
          if (pageType === 'organization') {
            managedTitles = fields.filter(f => f.title).map(f => f.userId);
          } else {
            managedHere = fields.filter(f => f.departmentId === deptId).map(f => f.userId);
          }
        })
        // the server refuses the change all the same
        .catch(() => {});
    }
    if (pageType === 'organization') {
      loadOrgStructure(teamPrefix, xfetch).then(enabled => {
        if (enabled) {
          getMemberRoles();
        }
      });
    }
  });

  function handleUserAdd(addUsers: AddUserRequest[]) {
    const requests = addUsers.map(u => {
      const body = {
        user_id: u.user_id,
        role: u.role,
      };

      return xfetch(`${teamPrefix}/users`, { body }).then(result => result.json());
    });

    Promise.all(requests)
      .then(function () {
        toggleAddUser();
        dispatch('user-added');
        notifications.success($LL.userAddSuccess());
        getUsers();
      })
      .catch(async function (error) {
        notifications.danger(await refusal(error, $LL.userAddError()));
        getUsers();
      });
  }

  function handleUserInvite(inviteUsers: InviteUserRequest[]) {
    const requests = inviteUsers.map(u => {
      const body = {
        email: u.email,
        role: u.role,
      };

      return xfetch(`${teamPrefix}/invites`, { body }).then(result => result.json());
    });

    Promise.all(requests)
      .then(function (results) {
        toggleAddUser();
        dispatch('user-invited');
        // an email belonging to someone who needs no invite adds them right away
        const allAdded = results.every(result => result?.meta?.user_added);
        if (results.some(result => result?.meta?.email_queued)) {
          notifications.warning($LL.userInviteQueued());
        } else {
          notifications.success(allAdded ? $LL.userAddSuccess() : $LL.userInviteSent());
        }
        getUsers();
      })
      .catch(async function (error) {
        notifications.danger(await refusal(error, $LL.userAddError()));
        getUsers();
      });
  }

  function handleUserUpdate(userId: string, role: string, details?: { title: string; notes: string }) {
    const body = {
      role,
      ...details,
    };

    xfetch(`${teamPrefix}/users/${userId}`, { body, method: 'PUT' })
      .then(function () {
        toggleUpdateUser({})();
        notifications.success($LL.userUpdateSuccess());
        getUsers();
      })
      .catch(async function (error) {
        notifications.danger(
          (await apiErrorCode(error)).includes('SCIM_MANAGED_FIELD') ? $LL.scimManagedField() : $LL.userUpdateError(),
        );
      });
  }

  function handleUserRemove() {
    xfetch(`${teamPrefix}/users/${removeUserId}`, { method: 'DELETE' })
      .then(function () {
        toggleRemoveUser(null)();
        notifications.success($LL.userRemoveSuccess());
        getUsers();
      })
      .catch(async function (error) {
        notifications.danger(
          (await apiErrorCode(error)).includes('SCIM_MANAGED_FIELD') ? $LL.scimManagedField() : $LL.userRemoveError(),
        );
      });
  }

  /** why someone couldn't be added or invited */
  async function refusal(error: any, otherwise: string) {
    const code = await apiErrorCode(error);
    if (code.includes('MEMBER_DISABLED')) {
      return $LL.memberDisabledRefused();
    }
    // projects only take people from outside their organization or team with a subscription
    return code.includes('SUBSCRIPTION_REQUIRED') ? $LL.projectOutsideInviteSubscribe() : otherwise;
  }

  function setDisabled(userId: string, disabled: boolean) {
    xfetch(`${teamPrefix}/users/${userId}/disabled`, { method: disabled ? 'PUT' : 'DELETE' })
      .then(function () {
        notifications.success(disabled ? $LL.memberDisableSuccess() : $LL.memberEnableSuccess());
        getUsers();
      })
      .catch(async function (error) {
        const code = await apiErrorCode(error);
        notifications.danger(
          code.includes('MEMBER_DISABLE_LAST_ADMIN') ? $LL.memberDisableLastAdmin() : $LL.memberDisableError(),
        );
      })
      .finally(() => (disableUser = null));
  }

  function toggleAddUser() {
    showAddUser = !showAddUser;
  }

  const toggleUpdateUser = (user: any) => () => {
    updateUser = user;
    showUpdateUser = !showUpdateUser;
  };

  // project members only have a role
  const showDetails = $derived(pageType !== 'project');

  // load the organization titles before opening the form, teams without an organization have none
  function openUpdateUser(user: any) {
    if (!showDetails) {
      toggleUpdateUser(user)();
      return;
    }

    xfetch(`${teamPrefix}/user-titles`)
      .then(res => res.json())
      .then(function (result) {
        titleOptions = result.data.map((t: UserTitle) => t.name);
      })
      .catch(function () {
        titleOptions = [];
        notifications.danger($LL.userTitlesGetError());
      })
      .finally(toggleUpdateUser(user));
  }

  const toggleRemoveUser = (userId: string | null) => () => {
    showRemoveUser = !showRemoveUser;
    removeUserId = userId;
  };
</script>

<div class="w-full">
  <TableContainer>
    <TableNav
      title={$LL.users()}
      createBtnEnabled={isAdmin}
      createBtnText={$LL.userAdd()}
      createButtonHandler={toggleAddUser}
      createBtnTestId="user-add"
    />
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>
            {$LL.name()}
          </HeadCol>
          <HeadCol>
            {$LL.email()}
          </HeadCol>
          {#if showDetails}
            <HeadCol>
              {$LL.userTitleLabel()}
            </HeadCol>
          {/if}
          <HeadCol>
            {$LL.role()}
          </HeadCol>
          <HeadCol type="action">
            <span class="sr-only">{$LL.actions()}</span>
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each users as user, i}
            <TableRow itemIndex={i}>
              <RowCol>
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-10 w-10">
                    <UserAvatar
                      warriorId={user.id}
                      avatar={user.avatar}
                      gravatarHash={user.gravatarHash}
                      userName={user.name}
                      width={48}
                      class="h-10 w-10 rounded-full"
                    />
                  </div>
                  <div class="ms-4">
                    <div class="font-medium text-gray-900 dark:text-gray-200">
                      <span data-testid="user-name">{user.name}</span>
                      {#if user.disabled}
                        <DisabledBadge />
                        {#if canDisable && !user.disabledHere}
                          <span class="text-xs font-normal text-gray-500 dark:text-gray-400">
                            {$LL.memberDisabledAbove()}
                          </span>
                        {/if}
                      {/if}
                      {#if user.country}
                        &nbsp;
                        <CountryFlag country={user.country} additionalClass="inline-block" width="32" height="24" />
                      {/if}
                    </div>
                    {#if showOrgRoles}
                      <div class="flex max-w-xs flex-wrap gap-1 whitespace-normal">
                        {#each memberRoles.filter(r => r.userId === user.id) as held (held.roleId)}
                          <span
                            class="rounded-full px-2 text-xs {held.isPrimary
                              ? 'bg-indigo-100 text-indigo-800 dark:bg-indigo-900 dark:text-indigo-200'
                              : 'bg-gray-100 text-gray-700 dark:bg-gray-700 dark:text-gray-300'}"
                            title={held.isPrimary ? $LL.orgMemberRolePrimary() : undefined}
                            data-testid="user-org-role"
                          >
                            {held.name}
                          </span>
                        {/each}
                      </div>
                    {/if}
                  </div>
                </div>
              </RowCol>
              <RowCol>
                <span data-testid="user-email">{user.email}</span>
              </RowCol>
              {#if showDetails}
              <RowCol>
                <div class="min-w-48 max-w-xs whitespace-normal break-words">
                  <div class="text-gray-900 dark:text-gray-200" data-testid="user-title">
                    {user.title || user.inheritedTitle}
                  </div>
                  {#if !user.title && user.inheritedTitle}
                    <div class="text-xs font-normal italic text-gray-500 dark:text-gray-400" data-testid="user-title-source">
                      {user.inheritedTitleSource === 'department'
                        ? $LL.userTitleFromDepartment()
                        : $LL.userTitleFromOrganization()}
                    </div>
                  {/if}
                  {#if user.notes}
                    <div
                      class="text-sm font-normal whitespace-pre-line text-gray-500 dark:text-gray-400"
                      data-testid="user-notes"
                    >
                      {user.notes}
                    </div>
                  {/if}
                </div>
              </RowCol>
              {/if}
              <RowCol>
                <div class="text-sm text-gray-500 dark:text-gray-300">
                  {user.role}
                </div>
              </RowCol>
              <RowCol type="action">
                {#if isAdmin}
                  <CrudActions
                    editBtnClickHandler={() => openUpdateUser(user)}
                    deleteBtnClickHandler={toggleRemoveUser(user.id)}
                    deleteBtnEnabled={!managedHere.includes(user.id)}
                  >
                    {#if managedHere.includes(user.id)}
                      <span class="text-xs text-gray-500 dark:text-gray-400" title={$LL.scimManagedField()} data-testid="scim-managed">
                        SCIM<span class="sr-only">: {$LL.scimManagedField()}</span>
                      </span>
                    {/if}
                    {#if canDisable && user.disabledHere}
                      <button
                        type="button"
                        class="hover:text-green-500"
                        onclick={() => setDisabled(user.id, false)}
                        title={$LL.memberEnable()}
                        aria-label="{$LL.memberEnable()}: {user.name}"
                        data-testid="member-enable"
                      >
                        <UserCheck />
                      </button>
                    {:else if canDisable && user.id !== $sessionUser.id}
                      <button
                        type="button"
                        class="hover:text-red-500"
                        onclick={() => (disableUser = user)}
                        title={$LL.memberDisable()}
                        aria-label="{$LL.memberDisable()}: {user.name}"
                        data-testid="member-disable"
                      >
                        <UserX />
                      </button>
                    {/if}
                    {#if showOrgRoles}
                      <button
                        type="button"
                        class="hover:text-indigo-500"
                        onclick={() => (rolesUser = user)}
                        title={$LL.orgRoles()}
                        aria-label="{$LL.orgRoles()}: {user.name}"
                        data-testid="org-roles-assign"
                      >
                        <BadgeCheck />
                      </button>
                    {/if}
                  </CrudActions>
                {/if}
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
  </TableContainer>

  {#if showAddUser}
    <AddUser
      toggleAdd={toggleAddUser}
      handleAdd={handleUserAdd}
      handleInvite={handleUserInvite}
      {pageType}
      {orgId}
      {deptId}
      availableUsersEndpoint={pageType === 'project' ? `${teamPrefix}/available-users` : ''}
      membersEndpoint={pageType === 'team' || pageType === 'department' ? `${teamPrefix}/users` : ''}
      {xfetch}
      {notifications}
    />
  {/if}

  {#if showUpdateUser}
    <UpdateUser
      titleManaged={managedTitles.includes(updateUser.id)}
      toggleUpdate={toggleUpdateUser({})}
      handleUpdate={handleUserUpdate}
      userId={updateUser.id}
      userEmail={updateUser.email}
      role={updateUser.role}
      title={updateUser.title || ''}
      notes={updateUser.notes || ''}
      inheritedTitle={updateUser.inheritedTitle || ''}
      {titleOptions}
      {showDetails}
    />
  {/if}

  {#if rolesUser}
    <OrgMemberRolesForm
      {xfetch}
      {notifications}
      apiPrefix={teamPrefix}
      member={rolesUser}
      held={memberRoles.filter(r => r.userId === rolesUser.id)}
      toggleClose={() => (rolesUser = null)}
      handleSaved={() => {
        rolesUser = null;
        getMemberRoles();
        getUsers();
      }}
    />
  {/if}

  {#if disableUser}
    <DeleteConfirmation
      toggleDelete={() => (disableUser = null)}
      handleDelete={() => disableUser && setDisabled(disableUser.id, true)}
      permanent={false}
      confirmText={$LL.memberDisableConfirm()}
      confirmBtnText={$LL.memberDisable()}
      ariaLabel="{$LL.memberDisable()}: {disableUser.name}"
    />
  {/if}

  {#if showRemoveUser}
    <DeleteConfirmation
      toggleDelete={toggleRemoveUser(null)}
      handleDelete={handleUserRemove}
      permanent={false}
      confirmText={$LL.removeUserConfirmText()}
      confirmBtnText={$LL.removeUser()}
    />
  {/if}
</div>
