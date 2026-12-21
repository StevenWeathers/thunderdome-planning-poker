<script lang="ts">
  import { onMount } from 'svelte';
  import UpdatePasswordForm from '../../../components/user/UpdatePasswordForm.svelte';
  import UserAvatar from '../../../components/user/UserAvatar.svelte';
  import AdminPasskeys from '../../../components/user/AdminPasskeys.svelte';
  import UserMemberships from '../../../components/admin/UserMemberships.svelte';
  import UserSupportTickets from '../../../components/admin/UserSupportTickets.svelte';
  import ConnectedApps from '../../../components/user/ConnectedApps.svelte';
  import CountryFlag from '../../../components/user/CountryFlag.svelte';
  import Modal from '../../../components/global/Modal.svelte';
  import DeleteConfirmation from '../../../components/global/DeleteConfirmation.svelte';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../../config';
  import { validateUserIsAdmin } from '../../../validationUtils';
  import Table from '../../../components/table/Table.svelte';
  import HeadCol from '../../../components/table/HeadCol.svelte';
  import TableRow from '../../../components/table/TableRow.svelte';
  import RowCol from '../../../components/table/RowCol.svelte';
  import AdminPageLayout from '../../../components/admin/AdminPageLayout.svelte';
  import AccountSubscriptions from '../../../components/subscription/AccountSubscriptions.svelte';
  import SolidButton from '../../../components/global/SolidButton.svelte';
  import HollowButton from '../../../components/global/HollowButton.svelte';
  import TableContainer from '../../../components/table/TableContainer.svelte';
  import TableNav from '../../../components/table/TableNav.svelte';
  import TableFooter from '../../../components/table/TableFooter.svelte';
  import { BadgeCheck } from '@lucide/svelte';

  import type { NotificationService } from '../../../types/notifications';
  import type { ApiClient } from '../../../types/apiclient';

  interface Battle {
    id: string;
    name: string;
    createdDate: string;
    updatedDate: string;
  }

  interface Retro {
    id: string;
    name: string;
    createdDate: string;
    updatedDate: string;
  }

  interface Storyboard {
    id: string;
    name: string;
    createdDate: string;
    updatedDate: string;
  }

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    userId: any;
  }

  let { xfetch, router, notifications, userId }: Props = $props();

  const { FeaturePoker, FeatureRetro, FeatureStoryboard } = AppConfig;

  let showUpdatePassword = $state(false);
  let showRemoveMfa = $state(false);

  let userDetails = $state({
    id: '',
    name: '',
    email: '',
    rank: '',
    avatar: '',
    gravatarHash: '',
    verified: false,
    notificationsEnabled: true,
    country: '',
    locale: '',
    company: '',
    jobTitle: '',
    createdDate: '',
    updatedDate: '',
    lastActive: '',
    disabled: false,
    mfaEnabled: false,
  });

  function toggleUpdatePassword() {
    showUpdatePassword = !showUpdatePassword;
  }

  function getUser() {
    xfetch(`/api/users/${userId}`)
      .then(res => res.json())
      .then(function (result) {
        userDetails = result.data;
      })
      .catch(function () {
        notifications.danger($LL.getUserError());
      });
  }

  const battlesPageLimit = 100;
  let battleCount = $state(0);
  let battles = $state<Battle[]>([]);
  let battlesPage = $state(1);

  function getBattles() {
    const battlesOffset = (battlesPage - 1) * battlesPageLimit;
    xfetch(`/api/users/${userId}/battles?limit=${battlesPageLimit}&offset=${battlesOffset}`)
      .then(res => res.json())
      .then(function (result) {
        battles = result.data;
        battleCount = result.meta.count;
      })
      .catch(function () {
        notifications.danger($LL.getBattlesError());
      });
  }

  const changeBattlesPage = (evt: CustomEvent) => {
    battlesPage = evt.detail;
    getBattles();
  };

  const retrosPageLimit = 100;
  let retroCount = $state(0);
  let retros = $state<Retro[]>([]);
  let retrosPage = $state(1);

  function getRetros() {
    const offset = (retrosPage - 1) * retrosPageLimit;
    xfetch(`/api/users/${userId}/retros?limit=${retrosPageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(function (result) {
        retros = result.data;
        retroCount = result.meta.count;
      })
      .catch(function () {
        notifications.danger($LL.getRetrosErrorMessage());
      });
  }

  const changeRetrosPage = (evt: CustomEvent) => {
    retrosPage = evt.detail;
    getRetros();
  };

  const storyboardsPageLimit = 100;
  let storyboardCount = $state(0);
  let storyboards = $state<Storyboard[]>([]);
  let storyboardsPage = $state(1);

  function getStoryboards() {
    const offset = (storyboardsPage - 1) * storyboardsPageLimit;
    xfetch(`/api/users/${userId}/storyboards?limit=${storyboardsPageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(function (result) {
        storyboards = result.data;
        storyboardCount = result.meta.count;
      })
      .catch(function () {
        notifications.danger($LL.getStoryboardsErrorMessage());
      });
  }

  const changeStoryboardsPage = (evt: CustomEvent) => {
    storyboardsPage = evt.detail;
    getStoryboards();
  };

  function updatePassword(password1: string, password2: string) {
    const body = {
      password1,
      password2,
    };

    xfetch(`/api/admin/users/${userId}/password`, { body, method: 'PATCH' })
      .then(function () {
        notifications.success($LL.passwordUpdated(), 1500);
        toggleUpdatePassword();
      })
      .catch(function () {
        notifications.danger($LL.passwordUpdateError());
      });
  }

  function verifyEmail() {
    xfetch(`/api/admin/users/${userId}/verify`, { method: 'PATCH' })
      .then(function () {
        userDetails.verified = true;
        notifications.success($LL.verifyUserEmailSuccess());
      })
      .catch(function () {
        notifications.danger($LL.verifyUserEmailError());
      });
  }

  function removeMfa() {
    xfetch(`/api/admin/users/${userId}/mfa`, { method: 'DELETE' })
      .then(function () {
        userDetails.mfaEnabled = false;
        notifications.success($LL.mfa2faRemoveSuccess());
      })
      .catch(function () {
        notifications.danger($LL.mfa2faRemoveFailure());
      })
      .finally(function () {
        showRemoveMfa = false;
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

    getUser();
    FeaturePoker && getBattles();
    FeatureRetro && getRetros();
    FeatureStoryboard && getStoryboards();
  });
</script>

<svelte:head>
  <title>{$LL.users()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="users">
  <div class="mb-6 lg:mb-8">
    <TableContainer>
      <TableNav title={userDetails.name} createBtnEnabled={false}>
        {#if !userDetails.verified && userDetails.rank !== 'GUEST'}
          <HollowButton onClick={verifyEmail} testid="admin-verify-email" additionalClasses="me-2">
            {$LL.verifyUserEmail()}
          </HollowButton>
        {/if}
        {#if userDetails.mfaEnabled && userId !== $user.id}
          <HollowButton
            color="red"
            onClick={() => (showRemoveMfa = true)}
            testid="admin-remove-mfa"
            additionalClasses="me-2"
          >
            {$LL.mfa2faRemove()}
          </HollowButton>
        {/if}
        <SolidButton onClick={toggleUpdatePassword}>{$LL.updatePassword()}</SolidButton>
      </TableNav>
      {#if userDetails.id}
        <ul class="flex flex-wrap gap-2 px-4 pb-4 text-sm font-medium" data-testid="admin-user-facts">
          {#if userDetails.disabled}
            <li class="rounded-full px-3 py-1 bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-200">
              {$LL.memberDisabled()}
            </li>
          {/if}
          {#if userDetails.verified}
            <li
              class="rounded-full px-3 py-1 bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-200"
            >
              {$LL.verified()}
            </li>
          {:else if userDetails.rank !== 'GUEST'}
            <li class="rounded-full px-3 py-1 bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200">
              {$LL.adminUserNotVerified()}
            </li>
          {/if}
          {#if userDetails.mfaEnabled}
            <li class="rounded-full px-3 py-1 bg-blue-100 text-blue-800 dark:bg-blue-900/40 dark:text-blue-200">
              {$LL.adminUserMfaOn()}
            </li>
          {/if}
        </ul>
      {/if}
      <Table>
        {#snippet header()}
          <tr>
            <HeadCol />
            <HeadCol>
              {$LL.country()}
            </HeadCol>
            <HeadCol>
              {$LL.email()}
            </HeadCol>
            <HeadCol>
              {$LL.type()}
            </HeadCol>
            <HeadCol>
              {$LL.dateCreated()}
            </HeadCol>
            <HeadCol>
              {$LL.dateUpdated()}
            </HeadCol>
            <HeadCol>
              {$LL.lastActive()}
            </HeadCol>
          </tr>
        {/snippet}
        {#snippet body({ class: className })}
          <tbody class={className}>
            <TableRow itemIndex={0}>
              <RowCol>
                <div class="flex items-center flex-nowrap">
                  <div class="flex-shrink-0 h-10 w-10">
                    <UserAvatar
                      warriorId={userDetails.id}
                      avatar={userDetails.avatar}
                      gravatarHash={userDetails.gravatarHash}
                      userName={userDetails.name}
                      width={48}
                      class="h-10 w-10 rounded-full"
                    />
                  </div>
                </div>
              </RowCol>
              <RowCol>
                {#if userDetails.country}
                  &nbsp;
                  <CountryFlag country={userDetails.country} additionalClass="inline-block" width="32" height="24" />
                {/if}
              </RowCol>
              <RowCol>
                {userDetails.email}
                {#if userDetails.verified}
                  <span class="text-green-600" title={$LL.verified()}>
                    <BadgeCheck class="inline-block" />
                  </span>
                {/if}
              </RowCol>
              <RowCol>
                {userDetails.rank}
              </RowCol>
              <RowCol>
                {new Date(userDetails.createdDate).toLocaleString()}
              </RowCol>
              <RowCol>
                {new Date(userDetails.updatedDate).toLocaleString()}
              </RowCol>
              <RowCol>
                {new Date(userDetails.lastActive).toLocaleString()}
              </RowCol>
            </TableRow>
          </tbody>
        {/snippet}
      </Table>
      <p class="px-4 py-2 text-sm text-gray-600 dark:text-gray-400">{$LL.lastActiveNote()}</p>
    </TableContainer>
  </div>

  <UserMemberships {userId} {xfetch} {notifications} />
  <UserSupportTickets {userId} {xfetch} {notifications} />

  <AccountSubscriptions {xfetch} {notifications} {userId} />

  {#if AppConfig.PasskeyEnabled}
    <AdminPasskeys {userId} {xfetch} {notifications} />
  {/if}

  {#if AppConfig.FeatureMCPOAuth}
    <div class="mb-8">
      <ConnectedApps
        endpoint="/api/admin/users/{userId}/oauth-apps"
        description={$LL.connectedAppsAdminDescription()}
        {xfetch}
        {notifications}
      />
    </div>
  {/if}

  {#if FeaturePoker}
    <div class="mb-6 lg:mb-8">
      <TableContainer>
        <TableNav title={$LL.battles()} createBtnEnabled={false} />
        <Table>
          {#snippet header()}
            <tr>
              <HeadCol>
                {$LL.name()}
              </HeadCol>
              <HeadCol>
                {$LL.dateCreated()}
              </HeadCol>
              <HeadCol>
                {$LL.dateUpdated()}
              </HeadCol>
              <HeadCol type="action">
                <span class="sr-only">{$LL.actions()}</span>
              </HeadCol>
            </tr>
          {/snippet}
          {#snippet body({ class: className })}
            <tbody class={className}>
              {#each battles as battle, i}
                <TableRow itemIndex={i}>
                  <RowCol>
                    <a
                      href="{appRoutes.adminPokerGames}/{battle.id}"
                      class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                      >{battle.name}</a
                    >
                  </RowCol>
                  <RowCol>
                    {new Date(battle.createdDate).toLocaleString()}
                  </RowCol>
                  <RowCol>
                    {new Date(battle.updatedDate).toLocaleString()}
                  </RowCol>
                  <RowCol type="action">
                    <HollowButton href="{appRoutes.game}/{battle.id}">
                      {$LL.battleJoin()}
                    </HollowButton>
                  </RowCol>
                </TableRow>
              {/each}
            </tbody>
          {/snippet}
        </Table>
        <TableFooter
          bind:current={battlesPage}
          num_items={battleCount}
          per_page={battlesPageLimit}
          on:navigate={changeBattlesPage}
        />
      </TableContainer>
    </div>
  {/if}

  {#if FeatureRetro}
    <div class="mb-6 lg:mb-8">
      <TableContainer>
        <TableNav title={$LL.retros()} createBtnEnabled={false} />
        <Table>
          {#snippet header()}
            <tr>
              <HeadCol>
                {$LL.name()}
              </HeadCol>
              <HeadCol>
                {$LL.dateCreated()}
              </HeadCol>
              <HeadCol>
                {$LL.dateUpdated()}
              </HeadCol>
              <HeadCol type="action">
                <span class="sr-only">{$LL.actions()}</span>
              </HeadCol>
            </tr>
          {/snippet}
          {#snippet body({ class: className })}
            <tbody class={className}>
              {#each retros as retro, i}
                <TableRow itemIndex={i}>
                  <RowCol>
                    <a
                      href="{appRoutes.adminRetros}/{retro.id}"
                      class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                      >{retro.name}</a
                    >
                  </RowCol>
                  <RowCol>
                    {new Date(retro.createdDate).toLocaleString()}
                  </RowCol>
                  <RowCol>
                    {new Date(retro.updatedDate).toLocaleString()}
                  </RowCol>
                  <RowCol type="action">
                    <HollowButton href="{appRoutes.retro}/{retro.id}">
                      {$LL.joinRetro()}
                    </HollowButton>
                  </RowCol>
                </TableRow>
              {/each}
            </tbody>
          {/snippet}
        </Table>
        <TableFooter
          bind:current={retrosPage}
          num_items={retroCount}
          per_page={retrosPageLimit}
          on:navigate={changeRetrosPage}
        />
      </TableContainer>
    </div>
  {/if}

  {#if FeatureStoryboard}
    <div class="mb-6 lg:mb-8">
      <TableContainer>
        <TableNav title={$LL.storyboards()} createBtnEnabled={false} />
        <Table>
          {#snippet header()}
            <tr>
              <HeadCol>
                {$LL.name()}
              </HeadCol>
              <HeadCol>
                {$LL.dateCreated()}
              </HeadCol>
              <HeadCol>
                {$LL.dateUpdated()}
              </HeadCol>
              <HeadCol type="action">
                <span class="sr-only">{$LL.actions()}</span>
              </HeadCol>
            </tr>
          {/snippet}
          {#snippet body({ class: className })}
            <tbody class={className}>
              {#each storyboards as storyboard, i}
                <TableRow itemIndex={i}>
                  <RowCol>
                    <a
                      href="{appRoutes.adminStoryboards}/{storyboard.id}"
                      class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                      >{storyboard.name}</a
                    >
                  </RowCol>
                  <RowCol>
                    {new Date(storyboard.createdDate).toLocaleString()}
                  </RowCol>
                  <RowCol>
                    {new Date(storyboard.updatedDate).toLocaleString()}
                  </RowCol>
                  <RowCol type="action">
                    <HollowButton href="{appRoutes.storyboard}/{storyboard.id}">
                      {$LL.joinStoryboard()}
                    </HollowButton>
                  </RowCol>
                </TableRow>
              {/each}
            </tbody>
          {/snippet}
        </Table>
        <TableFooter
          bind:current={storyboardsPage}
          num_items={storyboardCount}
          per_page={storyboardsPageLimit}
          on:navigate={changeStoryboardsPage}
        />
      </TableContainer>
    </div>
  {/if}

  {#if showRemoveMfa}
    <DeleteConfirmation
      toggleDelete={() => (showRemoveMfa = false)}
      handleDelete={removeMfa}
      confirmText={$LL.adminMfaRemoveText({ name: userDetails.name })}
      confirmBtnText={$LL.mfa2faRemove()}
      ariaLabel={$LL.mfa2faRemove()}
      permanent={false}
    />
  {/if}

  {#if showUpdatePassword}
    <Modal closeModal={toggleUpdatePassword}>
      <UpdatePasswordForm
        handleUpdate={updatePassword}
        toggleForm={toggleUpdatePassword}
        {notifications}
        note={AppConfig.PasskeyEnabled ? $LL.adminPasswordUpdatePasskeyNote() : $LL.adminPasswordUpdateNote()}
      />
    </Modal>
  {/if}
</AdminPageLayout>
