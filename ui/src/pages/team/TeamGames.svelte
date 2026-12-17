<script lang="ts">
  import { onMount } from 'svelte';

  import { ChevronRight } from '@lucide/svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import BoxList from '../../components/BoxList.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';
  import TableFooter from '../../components/table/TableFooter.svelte';
  import TeamPageLayout from '../../components/team/TeamPageLayout.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  type Kind = 'battles' | 'retros' | 'storyboards';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: any;
    departmentId: any;
    teamId: any;
    kind: Kind;
  }

  let { xfetch, router, notifications, organizationId, departmentId, teamId, kind }: Props = $props();

  const pageLimit = 12;

  let team = $state({ id: '', name: '', subscribed: false });
  let organization = $state({ id: '', name: '', subscribed: false });
  let department = $state({ id: '', name: '' });

  let items = $state([]);
  let itemCount = $state(0);
  let page = $state(1);
  let removeId = $state<string | null>(null);
  let isAdmin = $state(false);

  const apiPrefix = '/api';
  let orgPrefix = $derived(
    departmentId
      ? `${apiPrefix}/organizations/${organizationId}/departments/${departmentId}`
      : `${apiPrefix}/organizations/${organizationId}`,
  );
  let teamPrefix = $derived(organizationId ? `${orgPrefix}/teams/${teamId}` : `${apiPrefix}/teams/${teamId}`);
  let teamRoute = $derived(
    departmentId
      ? `${appRoutes.organization}/${organizationId}/department/${departmentId}/team/${teamId}`
      : organizationId
        ? `${appRoutes.organization}/${organizationId}/team/${teamId}`
        : `${appRoutes.team}/${teamId}`,
  );

  // what differs between the three lists
  let config = $derived(
    {
      battles: {
        title: $LL.battles(),
        pageRoute: appRoutes.game,
        joinBtnText: $LL.battleJoin(),
        showOwner: true,
        listError: $LL.teamGetBattlesError(),
        removeSuccess: $LL.battleRemoveSuccess(),
        removeError: $LL.battleRemoveError(),
        confirmText: $LL.removeBattleConfirmText(),
        confirmBtnText: $LL.removeBattle(),
        itemType: 'battle',
      },
      retros: {
        title: $LL.retros(),
        pageRoute: appRoutes.retro,
        joinBtnText: $LL.joinRetro(),
        showOwner: false,
        listError: $LL.teamGetRetrosError(),
        removeSuccess: $LL.retroRemoveSuccess(),
        removeError: $LL.retroRemoveError(),
        confirmText: $LL.removeRetroConfirmText(),
        confirmBtnText: $LL.removeRetro(),
        itemType: 'retro',
      },
      storyboards: {
        title: $LL.storyboards(),
        pageRoute: appRoutes.storyboard,
        joinBtnText: $LL.joinStoryboard(),
        showOwner: false,
        listError: $LL.teamGetStoryboardsError(),
        removeSuccess: $LL.storyboardRemoveSuccess(),
        removeError: $LL.storyboardRemoveError(),
        confirmText: $LL.removeStoryboardConfirmText(),
        confirmBtnText: $LL.removeStoryboard(),
        itemType: 'storyboard',
      },
    }[kind],
  );

  function getTeam() {
    xfetch(teamPrefix)
      .then(res => res.json())
      .then(function (result) {
        team = result.data.team;
        if (departmentId) department = result.data.department;
        if (organizationId) organization = result.data.organization;

        isAdmin =
          result.data.organizationRole === 'ADMIN' ||
          result.data.departmentRole === 'ADMIN' ||
          result.data.teamRole === 'ADMIN';

        getItems();
      })
      .catch(function () {
        notifications.danger($LL.teamGetError());
      });
  }

  function getItems() {
    const offset = (page - 1) * pageLimit;
    xfetch(`${teamPrefix}/${kind}?limit=${pageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(function (result) {
        items = result.data;
        itemCount = result.meta?.count ?? items.length;
      })
      .catch(function () {
        notifications.danger(config.listError);
      });
  }

  const changePage = (evt: CustomEvent) => {
    page = evt.detail;
    getItems();
  };

  const toggleRemove = (id: string | null) => () => {
    removeId = id;
  };

  function handleRemove() {
    xfetch(`${teamPrefix}/${kind}/${removeId}`, { method: 'DELETE' })
      .then(function () {
        removeId = null;
        notifications.success(config.removeSuccess);
        // step back when the last item of the final page was removed
        if (items.length === 1 && page > 1) page -= 1;
        getItems();
      })
      .catch(function () {
        notifications.danger(config.removeError);
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    getTeam();
  });
</script>

<svelte:head>
  <title>{config.title} {team.name} | {$LL.appName()}</title>
</svelte:head>

<TeamPageLayout activePage={kind === 'battles' ? 'games' : kind} {teamId} {organizationId} {departmentId}>
  <div class="flex mb-6 lg:mb-8">
    <div class="flex-1">
      <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">
        <span class="uppercase">{$LL.team()}</span>
        <ChevronRight class="w-8 h-8 inline-block" />
        <a class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600" href={teamRoute}>
          {team.name}
        </a>
        <ChevronRight class="w-8 h-8 inline-block" />
        {config.title}
      </h1>

      {#if organizationId}
        <div class="text-xl font-semibold font-rajdhani dark:text-white">
          <span class="uppercase">{$LL.organization()}</span>
          <ChevronRight class="inline-block" />
          <a
            class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href="{appRoutes.organization}/{organization.id}"
          >
            {organization.name}
          </a>
          {#if departmentId}
            &nbsp;
            <ChevronRight class="inline-block" />
            <span class="uppercase">{$LL.department()}</span>
            <ChevronRight class="inline-block" />
            <a
              class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href="{appRoutes.organization}/{organization.id}/department/{department.id}"
            >
              {department.name}
            </a>
          {/if}
        </div>
      {/if}
    </div>
  </div>

  <div class="flex flex-wrap" data-testid="team-games-list">
    <BoxList
      {items}
      itemType={config.itemType}
      pageRoute={config.pageRoute}
      joinBtnText={config.joinBtnText}
      {isAdmin}
      {toggleRemove}
      showOwner={config.showOwner}
    />
  </div>
  <TableFooter bind:current={page} num_items={itemCount} per_page={pageLimit} on:navigate={changePage} />

  {#if removeId}
    <DeleteConfirmation
      toggleDelete={toggleRemove(null)}
      handleDelete={handleRemove}
      permanent={false}
      confirmText={config.confirmText}
      confirmBtnText={config.confirmBtnText}
    />
  {/if}
</TeamPageLayout>
