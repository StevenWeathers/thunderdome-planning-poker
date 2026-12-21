<script lang="ts">
  import { onMount } from 'svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { ChevronRight } from '@lucide/svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import CreateOrganization from '../../components/team/CreateOrganization.svelte';
  import ScopeSettings from '../../components/settings/ScopeSettings.svelte';
  import ScopeFeatures from '../../components/settings/ScopeFeatures.svelte';
  import LogoUpload from '../../components/global/LogoUpload.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import OrgSSOSettings from '../../components/organization/OrgSSOSettings.svelte';
  import OrgSCIMSettings from '../../components/organization/OrgSCIMSettings.svelte';
  import OrgStructureSettings from '../../components/organization/OrgStructureSettings.svelte';
  import OrgCompanyValues from '../../components/organization/OrgCompanyValues.svelte';
  import OrgProfileSettings from '../../components/organization/OrgProfileSettings.svelte';
  import ProjectWebhooks from '../../components/project/ProjectWebhooks.svelte';
  import { organizationWebhookEvents } from '../../components/project/projectWebhookEvents';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: any;
  }

  let { xfetch, router, notifications, organizationId }: Props = $props();

  const orgPrefix = $derived(`/api/organizations/${organizationId}`);

  let organization = $state({ id: '', name: '', color: 'gray', logoVersion: 0, subscribed: false });
  let role = $state('MEMBER');
  const isAdmin = $derived(role === 'ADMIN');
  // on the hosted service organization SSO is for subscribed organizations
  const orgSSOAvailable = $derived(!AppConfig.SubscriptionsEnabled || organization.subscribed);

  function getOrganization() {
    xfetch(orgPrefix)
      .then(res => res.json())
      .then(function (result) {
        organization = result.data.organization;
        role = result.data.role;
      })
      .catch(function () {
        notifications.danger($LL.organizationGetError());
      });
  }

  let showDeleteOrganization = $state(false);

  function toggleDeleteOrganization() {
    showDeleteOrganization = !showDeleteOrganization;
  }

  function handleDeleteOrganization() {
    xfetch(orgPrefix, { method: 'DELETE' })
      .then(function () {
        toggleDeleteOrganization();
        notifications.success($LL.organizationDeleteSuccess());
        router.route(appRoutes.teams);
      })
      .catch(function () {
        notifications.danger($LL.organizationDeleteError());
      });
  }

  let showOrganizationUpdate = $state(false);

  function toggleUpdateOrganization() {
    showOrganizationUpdate = !showOrganizationUpdate;
  }

  function updateOrganizationHandler(name: string, color: string) {
    xfetch(orgPrefix, { method: 'PUT', body: { name, color } })
      .then(res => res.json())
      .then(function () {
        toggleUpdateOrganization();
        getOrganization();
        notifications.success($LL.orgUpdateSuccess());
      })
      .catch(function () {
        notifications.danger($LL.orgUpdateError());
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    getOrganization();
  });
</script>

<svelte:head>
  <title>{$LL.settings()} {organization.name} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="settings" {organizationId}>
  <div class="flex mb-6">
    <h1 class="flex-1 text-3xl font-semibold font-rajdhani dark:text-white">
      <span class="uppercase">{$LL.organization()}</span>
      <ChevronRight class="w-8 h-8 inline-block" />
      {organization.name}
      <ChevronRight class="w-8 h-8 inline-block" />
      {$LL.settings()}
    </h1>
    {#if isAdmin}
      <div class="flex-1 text-right">
        <HollowButton onClick={toggleUpdateOrganization} testid="organization-edit">{$LL.edit()}</HollowButton>
      </div>
    {/if}
  </div>

  {#if showOrganizationUpdate}
    <CreateOrganization
      organizationName={organization.name}
      color={organization.color}
      toggleCreate={toggleUpdateOrganization}
      handleCreate={updateOrganizationHandler}
    />
  {/if}

    <LogoUpload
      {xfetch}
      {notifications}
      apiPath={orgPrefix}
      name={organization.name}
      color={organization.color}
      bind:logoVersion={organization.logoVersion}
      canEdit={isAdmin}
      subscribed={organization.subscribed}
    />

  <ScopeFeatures {xfetch} {notifications} apiPrefix={orgPrefix} {isAdmin} />

  {#if isAdmin}
    <OrgStructureSettings {xfetch} {notifications} apiPrefix={orgPrefix} />
    <OrgProfileSettings {xfetch} {notifications} apiPrefix={orgPrefix} />
    <OrgCompanyValues {xfetch} {notifications} apiPrefix={orgPrefix} />
  {/if}

  <ScopeSettings
    {xfetch}
    {notifications}
    scope="organization"
    {isAdmin}
    subscribed={organization.subscribed}
    apiPrefix={orgPrefix}
    {organizationId}
  />

  {#if isAdmin && AppConfig.FeatureProjectWebhooks && organization.id}
    <div class="mt-8">
      <ProjectWebhooks
        {xfetch}
        {notifications}
        apiPrefix={orgPrefix}
        eventChoices={organizationWebhookEvents}
        defaultEvents={['member.joined', 'member.left']}
        title={$LL.organizationWebhooksTitle()}
        description={$LL.organizationWebhooksDescription()}
        subscribe={$LL.organizationWebhooksSubscribe()}
        none={$LL.organizationWebhooksNone()}
        limitMessage={$LL.organizationWebhooksLimit()}
        paid={!AppConfig.SubscriptionsEnabled || organization.subscribed}
      />
    </div>
  {/if}

  {#if isAdmin && AppConfig.OrgSSOEnabled && organization.id}
    {#if orgSSOAvailable}
      <OrgSSOSettings {xfetch} {notifications} {organizationId} />
      <OrgSCIMSettings {xfetch} {notifications} {organizationId} />
    {:else}
      <p class="mt-8 text-sm text-gray-600 dark:text-gray-400" data-testid="org-sso-subscription">
        {$LL.orgSSOSubscriptionRequired()}
      </p>
    {/if}
  {/if}

  {#if isAdmin}
    <div class="w-full text-center mt-8">
      <HollowButton onClick={toggleDeleteOrganization} color="red" testid="organization-delete">
        {$LL.deleteOrganization()}
      </HollowButton>
    </div>
  {/if}

  {#if showDeleteOrganization}
    <DeleteConfirmation
      toggleDelete={toggleDeleteOrganization}
      handleDelete={handleDeleteOrganization}
      confirmText={$LL.deleteOrganizationConfirmText()}
      confirmBtnText={$LL.deleteOrganization()}
    />
  {/if}
</OrgPageLayout>
