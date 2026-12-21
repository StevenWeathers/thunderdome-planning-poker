<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import DepartmentPageLayout from '../../components/organization/DepartmentPageLayout.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import Wiki from '../../components/wiki/Wiki.svelte';
  import ProjectWebhooks from '../../components/project/ProjectWebhooks.svelte';
  import { wikiWebhookEvents } from '../../components/project/projectWebhookEvents';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import { loadWikiOwner, wikiOwner, type WikiOwnerInfo } from '../../components/wiki/wikiOwner';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes, AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  // the wiki of a team, a department or an organization: the one the route names. A project's has its own page.
  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    teamId?: string;
    departmentId?: string;
    organizationId?: string;
    pageId?: string;
  }

  let { xfetch, router, notifications, teamId, departmentId, organizationId, pageId }: Props = $props();

  const owner = $derived(wikiOwner({ teamId, departmentId, organizationId }));

  let info = $state<WikiOwnerInfo | null>(null);
  let showWebhooks = $state(false);

  // outbound webhooks tell addresses outside the app of what happens in the wiki, which is a paid feature
  const canManageWebhooks = $derived(AppConfig.FeatureProjectWebhooks && !!info?.isAdmin);
  const paid = $derived(!AppConfig.SubscriptionsEnabled || !!info?.subscribed || validateUserIsAdmin($user));

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    loadWikiOwner(xfetch, owner, validateUserIsAdmin($user))
      .then(loaded => (info = loaded))
      .catch(() => notifications.danger($LL.wikiLoadError()));
  });
</script>

<svelte:head>
  <title>{$LL.wiki()} {info?.name ?? ''} | {$LL.appName()}</title>
</svelte:head>

{#snippet content()}
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <h1 class="mb-4 min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
      {#if owner.kind !== 'project'}
        <span class="uppercase">{$LL[owner.kind]()}</span>
      {/if}
      <ChevronRight class="inline-block h-8 w-8" />
      <a class="hover:underline" href={owner.basePath.replace(/\/wiki$/, '')}>{info?.name ?? ''}</a>
      <ChevronRight class="inline-block h-8 w-8" />
      <span class="text-gray-500 dark:text-gray-400">{$LL.wiki()}</span>
    </h1>
    {#if canManageWebhooks}
      <div class="mb-4">
        <HollowButton onClick={() => (showWebhooks = !showWebhooks)} testid="wiki-webhooks-toggle">
          {$LL.wikiWebhooks()}
        </HollowButton>
      </div>
      {#if showWebhooks}
        <ProjectWebhooks
          {xfetch}
          {notifications}
          apiPrefix="{owner.apiPrefix}/wiki"
          eventChoices={wikiWebhookEvents}
          defaultEvents={['wiki.page_created', 'wiki.page_updated']}
          title={$LL.wikiWebhooksTitle()}
          description={$LL.wikiWebhooksDescription()}
          subscribe={$LL.wikiWebhooksSubscribe()}
          none={$LL.wikiWebhooksNone()}
          {paid}
        />
      {/if}
    {/if}
    {#if info}
      <Wiki
        apiPrefix={owner.apiPrefix}
        imagePrefix={owner.imagePrefix}
        basePath={owner.basePath}
        {pageId}
        canWrite={info.canWrite}
        isAdmin={info.isAdmin}
        {router}
        {xfetch}
        {notifications}
      />
    {/if}
  </div>
  <GuideLink slug="decision-records" label={$LL.decisionRecordsGuideLink()} />
{/snippet}

{#if owner.kind === 'team'}
  <TeamPageLayout activePage="wiki" teamId={teamId ?? ''} {organizationId} {departmentId}>
    {@render content()}
  </TeamPageLayout>
{:else if owner.kind === 'organization'}
  <OrgPageLayout activePage="wiki" organizationId={organizationId ?? ''}>
    {@render content()}
  </OrgPageLayout>
{:else}
  <DepartmentPageLayout activePage="wiki" organizationId={organizationId ?? ''} departmentId={departmentId ?? ''}>
    {@render content()}
  </DepartmentPageLayout>
{/if}
