<script lang="ts">
  import { onMount } from 'svelte';
  import HollowButton from '../../../components/global/HollowButton.svelte';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';
  import { appRoutes } from '../../../config';
  import { validateUserIsAdmin } from '../../../validationUtils';
  import Table from '../../../components/table/Table.svelte';
  import HeadCol from '../../../components/table/HeadCol.svelte';
  import AdminPageLayout from '../../../components/admin/AdminPageLayout.svelte';
  import TableRow from '../../../components/table/TableRow.svelte';
  import RowCol from '../../../components/table/RowCol.svelte';
  import UserAvatar from '../../../components/user/UserAvatar.svelte';
  import CountryFlag from '../../../components/user/CountryFlag.svelte';
  import ProfileForm from '../../../components/user/ProfileForm.svelte';
  import Modal from '../../../components/global/Modal.svelte';
  import DeleteConfirmation from '../../../components/global/DeleteConfirmation.svelte';
  import CreateUser from '../../../components/user/CreateUser.svelte';
  import TableContainer from '../../../components/table/TableContainer.svelte';
  import TableNav from '../../../components/table/TableNav.svelte';
  import TableFooter from '../../../components/table/TableFooter.svelte';
  import CrudActions from '../../../components/table/CrudActions.svelte';
  import { BadgeCheck, ToggleLeft, ToggleRight } from '@lucide/svelte';
  import AdminListEmpty from '../../../components/admin/AdminListEmpty.svelte';
  import { adminList } from '../../../components/admin/adminList.svelte';
  import Checkbox from '../../../components/forms/Checkbox.svelte';
  import SelectInput from '../../../components/forms/SelectInput.svelte';

  import type { NotificationService } from '../../../types/notifications';
  import type { ApiClient } from '../../../types/apiclient';
  import type { User } from '../../../types/user';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const usersPageLimit = 100;

  let showCreateUser = $state(false);
  let userDeleteId: string | null = null;
  let showUserDeletion = $state(false);

  let showUserEdit = $state(false);
  let selectedUserProfile = $state<Partial<User>>({});

  const inactivePeriods = ['30', '90', '180', '365'];

  let disabledOnly = $state(false);
  let unverifiedOnly = $state(false);
  let inactiveDays = $state('');

  const list = adminList<User>({
    xfetch: (url, options) => xfetch(url, options),
    endpoint: '/api/admin/users',
    limit: usersPageLimit,
    filters: () => ({
      disabled: disabledOnly ? 'true' : '',
      unverified: unverifiedOnly ? 'true' : '',
      inactive: inactiveDays,
    }),
    readFilters: params => {
      disabledOnly = params.get('disabled') === 'true';
      unverifiedOnly = params.get('unverified') === 'true';
      inactiveDays = inactivePeriods.find(days => days === params.get('inactive')) ?? '';
    },
    clearFilters: () => {
      disabledOnly = false;
      unverifiedOnly = false;
      inactiveDays = '';
    },
    onSearchTooShort: () => notifications.danger($LL.searchLengthError()),
    onError: () => notifications.danger($LL.getUsersError()),
  });

  let filtered = $derived(list.search !== '' || disabledOnly || unverifiedOnly || inactiveDays !== '');

  const toggleDeleteUser = (id: string | null) => () => {
    showUserDeletion = !showUserDeletion;
    userDeleteId = id;
  };

  function toggleCreateUser() {
    showCreateUser = !showCreateUser;
  }

  const toggleUserEdit = (profile: Partial<User>) => () => {
    showUserEdit = !showUserEdit;
    selectedUserProfile = profile;
  };

  function createUser(warriorName: string, warriorEmail: string, warriorPassword1: string, warriorPassword2: string) {
    const body = {
      name: warriorName,
      email: warriorEmail,
      password1: warriorPassword1,
      password2: warriorPassword2,
    };

    xfetch('/api/admin/users', { body })
      .then(function () {
        list.load();
        toggleCreateUser();
      })
      .catch(function () {
        notifications.danger($LL.createUserError());
      });
  }

  function handleUserEdit(p: Partial<User>) {
    xfetch(`/api/users/${(selectedUserProfile as User).id}`, {
      body: p,
      method: 'PUT',
    })
      .then(res => res.json())
      .then(function () {
        notifications.success($LL.profileUpdateSuccess());
        list.load();
        toggleUserEdit({})();
      })
      .catch(function () {
        notifications.danger($LL.profileErrorUpdating());
      });
  }

  function promoteUser(userId: string) {
    return function () {
      xfetch(`/api/admin/users/${userId}/promote`, { method: 'PATCH' })
        .then(function () {
          list.load();
        })
        .catch(function () {
          notifications.danger($LL.promoteUserError());
        });
    };
  }

  function demoteUser(userId: string) {
    return function () {
      xfetch(`/api/admin/users/${userId}/demote`, { method: 'PATCH' })
        .then(function () {
          list.load();
        })
        .catch(function () {
          notifications.danger($LL.demoteUserError());
        });
    };
  }

  function disableUser(userId: string) {
    return function () {
      xfetch(`/api/admin/users/${userId}/disable`, { method: 'PATCH' })
        .then(function () {
          list.load();
        })
        .catch(function () {
          notifications.danger('Error disabling user');
        });
    };
  }

  function enableUser(userId: string) {
    return function () {
      xfetch(`/api/admin/users/${userId}/enable`, { method: 'PATCH' })
        .then(function () {
          list.load();
        })
        .catch(function () {
          notifications.danger('Error enabling user');
        });
    };
  }

  function handleDeleteUser() {
    xfetch(`/api/users/${userDeleteId}`, { method: 'DELETE' })
      .then(function () {
        list.load();
        toggleDeleteUser(null)();
      })
      .catch(function () {
        notifications.danger('deleteUserError');
      });
  }

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    if (!validateUserIsAdmin($user)) {
      router.route(appRoutes.landing);
      return;
    }

    return list.start();
  });
</script>

<svelte:head>
  <title>{$LL.users()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="users">
  <TableContainer>
    <TableNav
      title={$LL.registeredUsers()}
      createBtnText={$LL.warriorCreate()}
      createButtonHandler={toggleCreateUser}
      createBtnTestId="user-create"
      searchEnabled={true}
      searchPlaceholder={$LL.adminSearchNameOrEmail()}
      searchValue={list.search}
      searchHandler={list.submitSearch}
    />
    <div class="flex flex-wrap items-center gap-4 mx-4 pb-4">
      <Checkbox
        id="filter-disabled"
        label={$LL.adminFilterDisabledUsers()}
        bind:checked={
          () => disabledOnly,
          checked => {
            disabledOnly = !!checked;
            list.showPage(1);
          }
        }
      />
      <Checkbox
        id="filter-unverified"
        label={$LL.adminFilterUnverifiedUsers()}
        bind:checked={
          () => unverifiedOnly,
          checked => {
            unverifiedOnly = !!checked;
            list.showPage(1);
          }
        }
      />
      <div class="flex items-center gap-2">
        <label for="filter-inactive" class="font-medium text-gray-700 dark:text-gray-300">
          {$LL.adminFilterInactive()}
        </label>
        <SelectInput
          id="filter-inactive"
          value={inactiveDays}
          onchange={(event: Event) => {
            inactiveDays = (event.target as HTMLSelectElement).value;
            list.showPage(1);
          }}
        >
          <option value="">{$LL.adminFilterInactiveAny()}</option>
          {#each inactivePeriods as days}
            <option value={days}>{$LL.adminFilterInactiveDays({ days: Number(days) })}</option>
          {/each}
        </SelectInput>
      </div>
      {#if inactiveDays}
        <p class="basis-full text-sm text-gray-500 dark:text-gray-400">{$LL.adminFilterInactiveNote()}</p>
      {/if}
    </div>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>
            {$LL.name()}
          </HeadCol>
          <HeadCol>
            {$LL.email()}
          </HeadCol>
          <HeadCol>
            {$LL.company()}
          </HeadCol>
          <HeadCol>
            {$LL.type()}
          </HeadCol>
          <HeadCol>Enabled</HeadCol>
          <HeadCol type="action">
            <span class="sr-only">{$LL.actions()}</span>
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each list.items as user, i}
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
                    <div class="text-sm font-medium text-gray-900">
                      <a
                        href="{appRoutes.adminUsers}/{user.id}"
                        class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                        >{user.name}</a
                      >
                      {#if user.country}
                        &nbsp;
                        <CountryFlag country={user.country} additionalClass="inline-block" width="32" height="24" />
                      {/if}
                    </div>
                  </div>
                </div>
              </RowCol>
              <RowCol>
                {user.email}
                {#if user.verified}
                  <span class="text-green-600" title={$LL.verified()}>
                    <BadgeCheck class="inline-block" />
                  </span>
                {/if}
              </RowCol>
              <RowCol>
                <div class="text-sm text-gray-900 dark:text-gray-400">
                  {user.company}
                </div>
                <div class="text-sm text-gray-500 dark:text-gray-300">
                  {user.jobTitle}
                </div>
              </RowCol>
              <RowCol>
                <span class="text-gray-500 dark:text-gray-300">{user.rank}</span>
              </RowCol>
              <RowCol>
                <button
                  onclick={!user.disabled ? disableUser(user.id) : enableUser(user.id)}
                  class:text-red-500={user.disabled}
                  class:text-green-500={!user.disabled}
                  title={!user.disabled ? 'enabled' : 'disabled'}
                >
                  {#if user.disabled}
                    <ToggleLeft class="h-10 w-10" />
                  {:else}
                    <ToggleRight class="h-10 w-10" />
                  {/if}
                </button>
              </RowCol>
              <RowCol type="action">
                <CrudActions
                  editBtnClickHandler={toggleUserEdit(user)}
                  deleteBtnClickHandler={toggleDeleteUser(user.id)}
                >
                  {#if user.rank !== 'ADMIN'}
                    <HollowButton onClick={promoteUser(user.id)} color="blue">
                      {$LL.promote()}
                    </HollowButton>
                  {:else}
                    <HollowButton onClick={demoteUser(user.id)} color="blue">
                      {$LL.demote()}
                    </HollowButton>
                  {/if}
                </CrudActions>
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
    {#if list.loaded && list.items.length === 0}
      <AdminListEmpty message={$LL.adminNoUsersFound()} {filtered} onClear={list.clear} />
    {:else}
      <TableFooter bind:current={list.page}
        num_items={list.count}
        per_page={usersPageLimit}
        on:navigate={e => list.showPage(e.detail)} />
    {/if}
  </TableContainer>

  {#if showCreateUser}
    <CreateUser toggleCreate={toggleCreateUser} handleCreate={createUser} {notifications} />
  {/if}

  {#if showUserEdit}
    <Modal closeModal={toggleUserEdit({})}>
      <ProfileForm
        profile={selectedUserProfile}
        handleUpdate={handleUserEdit}
        {xfetch}
        {notifications}
      />
    </Modal>
  {/if}

  {#if showUserDeletion}
    <DeleteConfirmation
      toggleDelete={toggleDeleteUser(null)}
      handleDelete={handleDeleteUser}
      confirmText={$LL.deleteAccountWarningStatement()}
      confirmBtnText={$LL.deleteConfirmButton()}
    />
  {/if}
</AdminPageLayout>
