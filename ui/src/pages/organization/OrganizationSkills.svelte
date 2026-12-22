<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import OrgSkillCatalog from '../../components/organization/OrgSkillCatalog.svelte';
  import OrgCredentialCatalog from '../../components/organization/OrgCredentialCatalog.svelte';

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

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(orgPrefix)
      .then(res => res.json())
      .then(result => {
        organization = result.data.organization;
      })
      .catch(() => {
        notifications.danger($LL.organizationGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.skills()} {organization.name} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="Skills" {organizationId}>
  <h1 class="mb-6 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.organization()}</span>
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {organization.name}
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {$LL.skills()}
  </h1>

  <OrgSkillCatalog {xfetch} {notifications} apiPrefix={orgPrefix} />
  <OrgCredentialCatalog {xfetch} {notifications} apiPrefix={orgPrefix} />
  <GuideLink slug="skills-matrix" label={$LL.skillsMatrixGuideLink()} />
</OrgPageLayout>
