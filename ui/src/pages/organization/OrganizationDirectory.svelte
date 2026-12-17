<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import Directory from '../../components/team/Directory.svelte';
  import ContactFieldsForm from '../../components/organization/ContactFieldsForm.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, router, notifications, organizationId }: Props = $props();

  const orgPrefix = $derived(`/api/organizations/${organizationId}`);

  let organization = $state({ id: '', name: '' });
  let loaded = $state(false);
  let role = $state('');
  let showFields = $state(false);
  // the listing is read again after its fields change
  let fieldsVersion = $state(0);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(orgPrefix)
      .then(res => res.json())
      .then(function (result) {
        organization = result.data.organization;
        role = result.data.role;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.organizationGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.directory()} {organization.name} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="Directory" {organizationId}>
  <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.organization()}</span>
    <ChevronRight class="w-8 h-8 inline-block" />
    {organization.name}
    <ChevronRight class="w-8 h-8 inline-block" />
    {$LL.directory()}
  </h1>

  {#if loaded}
    {#if role === 'ADMIN'}
      <div class="mb-4 text-right">
        <HollowButton onClick={() => (showFields = true)} testid="contact-fields-open">
          {$LL.contactFields()}
        </HollowButton>
      </div>
    {/if}
    {#key fieldsVersion}
      <Directory {xfetch} {notifications} apiPrefix={orgPrefix} showTeamFilter />
    {/key}
  {/if}

  {#if showFields}
    <ContactFieldsForm
      {xfetch}
      {notifications}
      apiPrefix={orgPrefix}
      toggleClose={() => (showFields = false)}
      handleChanged={() => fieldsVersion++}
    />
  {/if}
</OrgPageLayout>
