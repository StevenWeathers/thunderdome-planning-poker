<script lang="ts">
  import { onMount } from 'svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';
  import MemberProfile from '../../components/organization/MemberProfile.svelte';
  import GoalList from '../../components/goal/GoalList.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: string;
    userId: string;
  }

  let { xfetch, router, notifications, organizationId, userId }: Props = $props();

  let ready = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    ready = true;
  });
</script>

<svelte:head>
  <title>{$LL.memberProfile()} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="Directory" {organizationId}>
  {#if ready}
    <!-- following a link to another person starts the page afresh -->
    {#key userId}
      <MemberProfile {xfetch} {notifications} {organizationId} {userId} />
      <!-- those they report to, and anyone a goal is shared with, see it here -->
      <GoalList {xfetch} {notifications} {organizationId} {userId} hideWhenEmpty />
    {/key}
  {/if}
</OrgPageLayout>
