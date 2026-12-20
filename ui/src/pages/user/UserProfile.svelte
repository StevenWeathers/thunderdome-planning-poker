<script lang="ts">
  import { clearDrafts } from '../../components/wiki/drafts';
  import { onMount, tick } from 'svelte';
  import { Bell, Contact, Plug, ShieldCheck, UserRound } from '@lucide/svelte';

  import PageLayout from '../../components/PageLayout.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import ProfileDetails from '../../components/user/ProfileDetails.svelte';
  import ProfileForm from '../../components/user/ProfileForm.svelte';
  import ApiKeys from '../../components/user/ApiKeys.svelte';
  import McpConnection from '../../components/user/McpConnection.svelte';
  import ConnectedApps from '../../components/user/ConnectedApps.svelte';
  import SecuritySettings, { securityPasswordAvailable } from '../../components/user/SecuritySettings.svelte';
  import ItemEmailPreferences from '../../components/user/ItemEmailPreferences.svelte';
  import CheckinReminderPreference from '../../components/user/CheckinReminderPreference.svelte';
  import DirectoryProfileForm from '../../components/user/DirectoryProfileForm.svelte';
  import OrgSSOLinks from '../../components/user/OrgSSOLinks.svelte';
  import Connections from '../../components/integration/Connections.svelte';
  import UserSubscriptionsList from '../../components/subscription/UserSubscriptionsList.svelte';
  import { dir, user } from '../../stores';
  import { setSingleKeys } from '../../components/work/shortcuts';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';

  import type { Component } from 'svelte';
  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { SessionUser } from '../../types/user';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  type Tab = 'profile' | 'directory' | 'notifications' | 'connections' | 'security';

  let userProfile = $state<any>({});
  let userCredential = $state<{ mfa_enabled?: boolean } | null>(null);
  let editing = $state(false);
  // changes are made to a copy, so that cancelling leaves the profile as it was
  let draft = $state<any>({});
  let showAccountDeletion = $state(false);

  const { ExternalAPIEnabled, LdapEnabled, HeaderAuthEnabled, SubscriptionsEnabled, Subscription, OIDCAuthEnabled } =
    AppConfig;

  const isGuest = $derived($user.rank === 'GUEST');
  const canDeleteAccount = !OIDCAuthEnabled && !LdapEnabled && !HeaderAuthEnabled;
  const showEmailPreferences = $derived((AppConfig.ItemEmailNotifications || AppConfig.TeamDigests) && !isGuest);
  // guests have no password, and with an identity provider there may be nothing to manage here
  const securityAvailable = $derived(!isGuest && (securityPasswordAvailable() || userCredential !== null));

  const tabs = $derived(
    [
      { id: 'profile' as Tab, label: $LL.profile(), icon: UserRound as Component, enabled: true },
      { id: 'directory' as Tab, label: $LL.profileTabDirectory(), icon: Contact as Component, enabled: !isGuest },
      {
        id: 'notifications' as Tab,
        label: $LL.profileTabNotifications(),
        icon: Bell as Component,
        enabled: !isGuest,
      },
      { id: 'connections' as Tab, label: $LL.profileTabConnections(), icon: Plug as Component, enabled: true },
      { id: 'security' as Tab, label: $LL.profileTabSecurity(), icon: ShieldCheck as Component, enabled: securityAvailable },
    ].filter(entry => entry.enabled),
  );

  // the chosen tab is kept in the address, so a link opens it and a reload stays on it
  function tabFromAddress() {
    try {
      return new URLSearchParams(window.location.search).get('tab') ?? '';
    } catch {
      return '';
    }
  }

  let chosen = $state(tabFromAddress());
  const activeTab = $derived(tabs.find(entry => entry.id === chosen)?.id ?? 'profile');

  function chooseTab(id: Tab) {
    chosen = id;
    try {
      const url = new URL(window.location.href);
      if (id === 'profile') {
        url.searchParams.delete('tab');
      } else {
        url.searchParams.set('tab', id);
      }
      window.history.replaceState(window.history.state, '', url);
    } catch {
      // the tab is still shown without an address to keep it in
    }
  }

  async function handleTabKeydown(e: KeyboardEvent) {
    const index = tabs.findIndex(entry => entry.id === activeTab);
    const forward = $dir === 'rtl' ? 'ArrowLeft' : 'ArrowRight';
    const back = $dir === 'rtl' ? 'ArrowRight' : 'ArrowLeft';
    let next = -1;
    if (e.key === forward) next = (index + 1) % tabs.length;
    else if (e.key === back) next = (index - 1 + tabs.length) % tabs.length;
    else if (e.key === 'Home') next = 0;
    else if (e.key === 'End') next = tabs.length - 1;
    if (next < 0) return;

    e.preventDefault();
    chooseTab(tabs[next].id);
    await tick();
    document.getElementById(`profile-tab-${tabs[next].id}`)?.focus();
  }

  function getProfile() {
    xfetch(`/api/users/${$user.id}`)
      .then(res => res.json())
      .then(function (result) {
        userProfile = result.data;
      })
      .catch(function () {
        notifications.danger($LL.profileErrorRetrieving());
      });
  }

  function getCredential() {
    xfetch(`/api/users/${$user.id}/credential`)
      .then(res => res.json())
      .then(function (result) {
        userCredential = result.data;
      })
      .catch(function () {
        notifications.danger("Error retrieving user's credential");
      });
  }

  function startEditing() {
    draft = { ...userProfile };
    editing = true;
  }

  function cancelEditing() {
    editing = false;
    // an uploaded picture is saved straight away, so fetch the profile again to show it
    if (draft.avatar !== userProfile.avatar) {
      getProfile();
    }
  }

  function updateUserProfile(p: any) {
    xfetch(`/api/users/${$user.id}`, { body: { ...p }, method: 'PUT' })
      .then(res => res.json())
      .then(function () {
        userProfile = { ...userProfile, ...p };
        editing = false;
        setSingleKeys(!p.singleKeyShortcutsDisabled);

        user.update({
          ...$user,
          id: userProfile.id,
          name: p.name,
          email: userProfile.email,
          rank: userProfile.rank,
          avatar: p.avatar,
          verified: userProfile.verified,
          notificationsEnabled: p.notificationsEnabled,
          locale: p.locale,
        } as SessionUser);

        if (p.theme !== 'auto') {
          localStorage.setItem('theme', p.theme);
        } else {
          localStorage.removeItem('theme');
        }
        (window as any).setTheme();

        notifications.success($LL.profileUpdateSuccess());
      })
      .catch(function () {
        notifications.danger($LL.profileErrorUpdating());
      });
  }

  function handleDeleteAccount() {
    xfetch(`/api/users/${$user.id}`, { method: 'DELETE' })
      .then(function () {
        user.delete();
        clearDrafts();
        router.route(appRoutes.landing);
      })
      .catch(function () {
        notifications.danger($LL.profileDeleteError());
      });
  }

  function toggleDeleteAccount() {
    showAccountDeletion = !showAccountDeletion;
  }

  const tabClass = (selected: boolean) =>
    `inline-flex items-center gap-2 whitespace-nowrap border-b-2 px-4 py-3 font-semibold transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 rounded-t ${
      selected
        ? 'border-indigo-500 text-indigo-600 dark:text-indigo-300'
        : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-200'
    }`;

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }

    getProfile();

    if ($user.rank !== 'GUEST') {
      getCredential();
    }
  });
</script>

<svelte:head>
  <title>{$LL.profileTitle()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <h1 class="font-semibold font-rajdhani uppercase text-2xl md:text-3xl mb-4 md:leading-tight dark:text-white">
    {$LL.profileTitle()}
  </h1>

  <div
    class="flex overflow-x-auto border-b border-gray-200 dark:border-gray-700 mb-6"
    role="tablist"
    aria-label={$LL.profileTabsLabel()}
    tabindex="-1"
    onkeydown={handleTabKeydown}
  >
    {#each tabs as entry (entry.id)}
      <button
        type="button"
        role="tab"
        id="profile-tab-{entry.id}"
        aria-selected={entry.id === activeTab}
        aria-controls="profile-panel-{entry.id}"
        tabindex={entry.id === activeTab ? 0 : -1}
        class={tabClass(entry.id === activeTab)}
        data-testid="profile-tab-{entry.id}"
        onclick={() => chooseTab(entry.id)}
      >
        <entry.icon class="h-5 w-5" />
        {entry.label}
      </button>
    {/each}
  </div>

  <div role="tabpanel" id="profile-panel-{activeTab}" aria-labelledby="profile-tab-{activeTab}" tabindex="0">
    {#if activeTab === 'profile'}
      <div class="grid gap-6 lg:grid-cols-5">
        <div class={SubscriptionsEnabled ? 'lg:col-span-3' : 'lg:col-span-5 max-w-3xl'}>
          {#if editing}
            <section class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4 md:p-6" aria-labelledby="profile-edit-title">
              <h2
                id="profile-edit-title"
                class="font-semibold font-rajdhani uppercase text-xl md:text-2xl mb-4 dark:text-white"
              >
                {$LL.profileEdit()}
              </h2>
              <ProfileForm
                bind:profile={draft}
                handleUpdate={updateUserProfile}
                handleCancel={cancelEditing}
                {xfetch}
                {notifications}
              />
            </section>
          {:else if userProfile.id}
            <ProfileDetails profile={userProfile} onEdit={startEditing} {xfetch} {notifications} />
          {:else}
            <div class="h-64 bg-white dark:bg-gray-800 shadow-lg rounded-lg animate-pulse" aria-hidden="true"></div>
          {/if}
        </div>

        {#if SubscriptionsEnabled}
          <div class="lg:col-span-2">
            <section>
                <div class="flex flex-wrap items-start gap-2 mb-4">
                  <h2 class="flex-1 text-xl md:text-2xl font-semibold font-rajdhani uppercase dark:text-white">
                    Active Subscriptions
                  </h2>
                  {#if $user.subscribed}
                    <SolidButton color="green" href={Subscription.ManageLink} options={{ target: '_blank' }}
                      >Manage subscriptions
                    </SolidButton>
                  {/if}
                </div>
                {#if $user.subscribed}
                  <UserSubscriptionsList {xfetch} {notifications} />
                {:else}
                  <div class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4">
                    <p class="bg-yellow-thunder text-gray-900 p-4 rounded font-bold">
                      See <a href={appRoutes.subscriptionPricing} class="underline">Pricing page</a> to subscribe today.
                    </p>
                  </div>
                {/if}
            </section>
          </div>
        {/if}
      </div>

      {#if canDeleteAccount}
        <section
          class="mt-8 flex flex-wrap items-center justify-between gap-4 rounded-lg border border-red-300 dark:border-red-800 bg-white dark:bg-gray-800 p-4 md:p-6"
          aria-labelledby="profile-delete-title"
        >
          <div class="flex-1 min-w-[12rem]">
            <h2 id="profile-delete-title" class="text-lg font-semibold text-red-700 dark:text-red-400">
              {$LL.deleteAccount()}
            </h2>
            <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.deleteAccountDescription()}</p>
          </div>
          <HollowButton onClick={toggleDeleteAccount} color="red" testid="delete-account">
            {$LL.deleteAccount()}
          </HollowButton>
        </section>
      {/if}
    {:else if activeTab === 'directory'}
      <DirectoryProfileForm {xfetch} {notifications} userId={$user.id} />
    {:else if activeTab === 'notifications'}
      <div class="max-w-3xl">
        <CheckinReminderPreference {xfetch} {notifications} userId={$user.id} />
        {#if showEmailPreferences}
          <ItemEmailPreferences {xfetch} {notifications} userId={$user.id} />
        {/if}
      </div>
    {:else if activeTab === 'connections'}
      <div class="space-y-10">
        {#if ExternalAPIEnabled}
          <ApiKeys {xfetch} {notifications} />
          {#if AppConfig.FeatureMCP && !isGuest}
            <McpConnection {notifications} />
          {/if}
          {#if AppConfig.FeatureMCPOAuth && !isGuest}
            <ConnectedApps
              endpoint="/api/oauth-apps"
              description={$LL.connectedAppsDescription()}
              {xfetch}
              {notifications}
            />
          {/if}
        {/if}
        <Connections {xfetch} {notifications} />
        {#if AppConfig.OrgSSOEnabled && !isGuest}
          <OrgSSOLinks {xfetch} {notifications} userId={$user.id} />
        {/if}
      </div>
    {:else if activeTab === 'security'}
      <div class="max-w-3xl">
        <SecuritySettings bind:credential={userCredential} {xfetch} {notifications} />
      </div>
    {/if}
  </div>

  {#if showAccountDeletion}
    <DeleteConfirmation
      toggleDelete={toggleDeleteAccount}
      handleDelete={handleDeleteAccount}
      confirmText={$LL.deleteAccountWarningStatement()}
      confirmBtnText={$LL.deleteConfirmButton()}
    />
  {/if}
</PageLayout>
