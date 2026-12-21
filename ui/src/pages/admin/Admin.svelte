<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin } from '../../validationUtils';
  import AdminPageLayout from '../../components/admin/AdminPageLayout.svelte';
  import Headlines from '../../components/admin/dashboard/Headlines.svelte';
  import NeedsAttention from '../../components/admin/dashboard/NeedsAttention.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';

  import type { DashboardReads, Read } from '../../types/admin-dashboard';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
  }

  let { xfetch, router }: Props = $props();

  const unread = () => ({ data: null, failed: false });
  let reads: DashboardReads = $state({ overview: unread(), delivery: unread(), system: unread(), storage: unread() });
  // only the answers to the latest refresh are shown
  let latest = 0;

  // each is read on its own, so a slow or failed one doesn't hold up the others
  function read<T>(into: () => Read<T>, path: string, pick: (result: { data: T; meta: T }) => T) {
    const asked = latest;
    xfetch(path)
      .then(res => res.json())
      .then(result => {
        if (asked === latest) into().data = pick(result);
      })
      .catch(() => {
        if (asked === latest) into().failed = true;
      });
  }

  function refresh() {
    latest++;
    reads = { overview: unread(), delivery: unread(), system: unread(), storage: unread() };

    read(
      () => reads.overview,
      '/api/admin/stats/overview',
      result => result.data,
    );
    read(
      () => reads.delivery,
      '/api/admin/delivery',
      result => result.data,
    );
    read(
      () => reads.system,
      '/api/admin/system',
      result => result.data,
    );
    // only the count of those near a limit is shown, so the list is as short as it can be
    read(
      () => reads.storage,
      '/api/admin/storage/limits?limit=1',
      result => result.meta,
    );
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

    refresh();
  });
</script>

<svelte:head>
  <title>{$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="admin">
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
    <h1 class="font-rajdhani text-3xl font-semibold uppercase dark:text-white">{$LL.admin()}</h1>
    <HollowButton color="blue" onClick={refresh}>{$LL.dashboardRefresh()}</HollowButton>
  </div>

  <NeedsAttention {reads} />
  <Headlines overview={reads.overview} />
</AdminPageLayout>
