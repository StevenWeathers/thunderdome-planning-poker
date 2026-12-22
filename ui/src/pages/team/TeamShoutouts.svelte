<script lang="ts">
  import GuideLink from '../../components/guides/GuideLink.svelte';
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';
  import { scopeApiPrefix } from '../../components/settings/featureVisibility.svelte';
  import ShoutoutBoard from '../../components/shoutout/ShoutoutBoard.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId?: string;
    departmentId?: string;
    teamId: string;
  }

  let { xfetch, router, notifications, organizationId, departmentId, teamId }: Props = $props();

  const teamPrefix = $derived(scopeApiPrefix({ organizationId, departmentId, teamId }));

  let name = $state('');

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(teamPrefix)
      .then(res => res.json())
      .then(result => {
        name = result.data.team.name;
      })
      .catch(() => {
        notifications.danger($LL.teamGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.shoutouts()} {name} | {$LL.appName()}</title>
</svelte:head>

<TeamPageLayout activePage="Shoutouts" {teamId} {organizationId} {departmentId}>
  <h1 class="mb-2 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.team()}</span>
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {name}
    <ChevronRight class="w-8 h-8 inline-block rtl:rotate-180" />
    {$LL.shoutouts()}
  </h1>

  {#key teamId}
    <ShoutoutBoard {xfetch} {notifications} audience={{ type: 'team', id: teamId }} />
  {/key}
  <GuideLink slug="peer-feedback" label={$LL.peerFeedbackGuideLink()} />
</TeamPageLayout>
