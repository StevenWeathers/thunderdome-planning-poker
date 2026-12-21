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
  import { listAddress, pageFromAddress } from '../../../components/admin/listAddress';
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

  let totalUsers = $state(0);
  let users = $state<User[]>([]);
  let showCreateUser = $state(false);
  let usersPage = $state(1);
  let userDeleteId: string | null = null;
  let showUserDeletion = $state(false);
  const inactivePeriods = ['30', '90', '180', '365'];

  let search = $state('');
  let disabledOnly = $state(false);
  let unverifiedOnly = $state(false);
  let inactiveDays = $state('');
  let loaded = $state(false);
  let latestRequest = 0;
  let address: ReturnType<typeof listAddress> | undefined;

  let filtered = $derived(search !== '' || disabledOnly || unverifiedOnly || inactiveDays !== '');
  let showUserEdit = $state(false);
  let selectedUserProfile = $state<Partial<User>>({});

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
        getUsers();
        toggleCreateUser();
      })
      .catch(function () {
        notifications.danger($LL.createUserError());
      });
  }

  function filterValues(): Record<string, string> {
    return {
      search,
      disabled: disabledOnly ? 'true' : '',
      unverified: unverifiedOnly ? 'true' : '',
      inactive: inactiveDays,
    };
  }

  function readAddress(params: URLSearchParams) {
    search = params.get('search') ?? '';
    disabledOnly = params.get('disabled') === 'true';
    unverifiedOnly = params.get('unverified') === 'true';
    inactiveDays = inactivePeriods.find(days => days === params.get('inactive')) ?? '';
    usersPage = pageFromAddress(params);
  }

  function getUsers() {
    const request = ++latestRequest;
    const params = new URLSearchParams({
      limit: String(usersPageLimit),
      offset: String((usersPage - 1) * usersPageLimit),
    });
    Object.entries(filterValues()).forEach(([name, value]) => value && params.set(name, value));

    xfetch(`/api/admin/users?${params}`)
      .then(res => res.json())
      .then(function (result) {
        // an earlier filter's answer can arrive after a later one's
        if (request !== latestRequest) return;

        const lastPage = Math.ceil(result.meta.count / usersPageLimit);
        if (result.data.length === 0 && lastPage > 0 && usersPage > lastPage) {
          showPage(lastPage);
          return;
        }

        users = result.data;
        totalUsers = result.meta.count;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.getUsersError());
      });
  }

  function showPage(page: number) {
    usersPage = page;
    address?.write(filterValues(), page);
    getUsers();
  }

  function clearFilters() {
    search = '';
    disabledOnly = false;
    unverifiedOnly = false;
    inactiveDays = '';
    showPage(1);
  }

  function handleUserEdit(p: Partial<User>) {
    xfetch(`/api/users/${(selectedUserProfile as User).id}`, {
      body: p,
      method: 'PUT',
    })
      .then(res => res.json())
      .then(function () {
        notifications.success($LL.profileUpdateSuccess());
        getUsers();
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
          getUsers();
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
          getUsers();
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
          getUsers();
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
          getUsers();
        })
        .catch(function () {
          notifications.danger('Error enabling user');
        });
    };
  }

  function handleDeleteUser() {
    xfetch(`/api/users/${userDeleteId}`, { method: 'DELETE' })
      .then(function () {
        getUsers();
        toggleDeleteUser(null)();
      })
      .catch(function () {
        notifications.danger('deleteUserError');
      });
  }

  function onSearchSubmit(term: string) {
    const wanted = term.trim();
    if (wanted !== '' && wanted.length < 3) {
      notifications.danger($LL.searchLengthError());
      return;
    }
    search = wanted;
    showPage(1);
  }

  const changePage = (evt: CustomEvent) => {
    showPage(evt.detail);
  };

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    if (!validateUserIsAdmin($user)) {
      router.route(appRoutes.landing);
      return;
    }

    address = listAddress(params => {
      readAddress(params);
      getUsers();
    });
    readAddress(new URLSearchParams(window.location.search));
    getUsers();

    return () => address?.stop();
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
      searchValue={search}
      searchHandler={onSearchSubmit}
    />
    <div class="flex flex-wrap items-center gap-4 mx-4 pb-4">
      <Checkbox
        id="filter-disabled"
        label={$LL.adminFilterDisabledUsers()}
        bind:checked={
          () => disabledOnly,
          checked => {
            disabledOnly = !!checked;
            showPage(1);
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
            showPage(1);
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
            showPage(1);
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
    {#if loaded && users.length === 0}
      <AdminListEmpty message={$LL.adminNoUsersFound()} {filtered} onClear={clearFilters} />
    {:else}
      <TableFooter bind:current={usersPage} num_items={totalUsers} per_page={usersPageLimit} on:navigate={changePage} />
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
