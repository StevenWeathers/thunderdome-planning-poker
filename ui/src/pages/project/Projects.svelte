<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import LL from '../../i18n/i18n-svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import MyProjects from '../../components/project/MyProjects.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  let signedIn = $state(false);

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    signedIn = true;
  });
</script>

<svelte:head>
  <title>{$LL.projects()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  {#if signedIn}
    <MyProjects {xfetch} {notifications} fullPage={true} />
  {/if}
</PageLayout>
