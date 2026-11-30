<script lang="ts">
  import { onMount } from 'svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import FeatureSubscribeBanner from '../../components/global/FeatureSubscribeBanner.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import ReleaseForm from '../../components/release/ReleaseForm.svelte';
  import ReleaseProgressBar from '../../components/release/ReleaseProgressBar.svelte';
  import ReleaseState from '../../components/release/ReleaseState.svelte';
  import { needsSubscription } from '../../components/workitem/projectItems';
  import { user } from '../../stores';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectMeta } from '../../types/project';
  import type { Release } from '../../types/release';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let meta = $state<Partial<ProjectMeta>>({});
  let releases = $state<Release[]>([]);
  let ready = $state(false);
  let subscriptionRequired = $state(false);
  let showCreate = $state(false);

  const isAdmin = $derived(meta.role === 'ADMIN' || validateUserIsAdmin($user));
  const groups = $derived(
    [
      { id: 'upcoming', title: $LL.releaseUpcoming(), releases: releases.filter(release => !release.releasedAt) },
      { id: 'released', title: $LL.releaseReleased(), releases: releases.filter(release => release.releasedAt) },
    ].filter(group => group.releases.length),
  );

  function load() {
    const data = (path: string) => xfetch(`${projectPrefix}${path}`).then(res => res.json());

    Promise.all([data(''), data('/releases')])
      .then(([project, result]) => {
        projectName = project.data.name;
        meta = project.meta ?? {};
        releases = result.data;
        ready = true;
      })
      .catch(async error => {
        if (await needsSubscription(error)) {
          subscriptionRequired = true;
          return;
        }
        notifications.danger($LL.releaseError());
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }
    load();
  });
</script>

<svelte:head>
  <title>{$LL.releases()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="releases" {projectId} canManage={meta.canManage}>
  <div class="container mx-auto px-4 py-4 md:py-6 lg:py-8 text-gray-800 dark:text-gray-200">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <h1 class="min-w-0 break-words text-3xl font-semibold font-rajdhani dark:text-white">
        <a class="hover:underline" href="{appRoutes.projects}/{projectId}">{projectName}</a>
        <span class="text-gray-500 dark:text-gray-400">{$LL.releases()}</span>
      </h1>
      {#if ready && isAdmin}
        <SolidButton onClick={() => (showCreate = true)} testid="release-create">{$LL.releaseCreate()}</SolidButton>
      {/if}
    </div>

    {#if subscriptionRequired}
      <FeatureSubscribeBanner salesPitch={$LL.projectSubscriptionRequired()} />
    {:else if ready && releases.length === 0}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400">{$LL.releasesNone()}</p>
    {:else}
      {#each groups as group (group.id)}
        <section class="mb-8" aria-labelledby="releases-{group.id}" data-testid="releases-{group.id}">
          <h2 id="releases-{group.id}" class="mb-3 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
            {group.title}
          </h2>
          <ul class="space-y-3">
            {#each group.releases as release (release.id)}
              <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="release-row">
                <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
                  <a
                    class="break-words text-lg font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                    href="{appRoutes.projects}/{projectId}/releases/{release.id}"
                  >
                    {release.name}
                  </a>
                  <ReleaseState {release} />
                </div>
                <ReleaseProgressBar progress={release.progress} />
              </li>
            {/each}
          </ul>
        </section>
      {/each}
    {/if}

    {#if showCreate}
      <ReleaseForm
        {projectPrefix}
        toggleClose={() => (showCreate = false)}
        handleSaved={() => {
          showCreate = false;
          load();
        }}
        {xfetch}
        {notifications}
      />
    {/if}
  </div>
</ProjectPageLayout>
