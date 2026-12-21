<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../../config';
  import { validateUserIsAdmin } from '../../../validationUtils';
  import HeadCol from '../../../components/table/HeadCol.svelte';
  import Table from '../../../components/table/Table.svelte';
  import AdminPageLayout from '../../../components/admin/AdminPageLayout.svelte';
  import TableRow from '../../../components/table/TableRow.svelte';
  import RowCol from '../../../components/table/RowCol.svelte';
  import TableNav from '../../../components/table/TableNav.svelte';
  import TableContainer from '../../../components/table/TableContainer.svelte';
  import TableFooter from '../../../components/table/TableFooter.svelte';
  import AdminListEmpty from '../../../components/admin/AdminListEmpty.svelte';
  import { listAddress, pageFromAddress } from '../../../components/admin/listAddress';
  import Checkbox from '../../../components/forms/Checkbox.svelte';

  import type { NotificationService } from '../../../types/notifications';
  import type { ApiClient } from '../../../types/apiclient';
  import type { Team } from '../../../types/team';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const teamsPageLimit = 100;

  let teamCount = $state(0);
  let teams = $state<Team[]>([]);
  let teamsPage = $state(1);
  let search = $state('');
  let allScopes = $state(false);
  let loaded = $state(false);
  let latestRequest = 0;
  let address: ReturnType<typeof listAddress> | undefined;

  function filterValues(): Record<string, string> {
    return { search, scope: allScopes ? 'all' : '' };
  }

  function readAddress(params: URLSearchParams) {
    search = params.get('search') ?? '';
    allScopes = params.get('scope') === 'all';
    teamsPage = pageFromAddress(params);
  }

  /** where a team is managed, under what it belongs to */
  function teamPath(team: Team): string {
    if (!team.organization_id) {
      return `${appRoutes.adminTeams}/${team.id}`;
    }
    const organization = `${appRoutes.adminOrganizations}/${team.organization_id}`;
    const parent = team.department_id ? `${organization}/department/${team.department_id}` : organization;

    return `${parent}/team/${team.id}`;
  }

  function getTeams() {
    const request = ++latestRequest;
    const params = new URLSearchParams({
      limit: String(teamsPageLimit),
      offset: String((teamsPage - 1) * teamsPageLimit),
    });
    Object.entries(filterValues()).forEach(([name, value]) => value && params.set(name, value));

    xfetch(`/api/admin/teams?${params}`)
      .then(res => res.json())
      .then(function (result) {
        if (request !== latestRequest) return;

        const lastPage = Math.ceil(result.meta.count / teamsPageLimit);
        if (result.data.length === 0 && lastPage > 0 && teamsPage > lastPage) {
          showPage(lastPage);
          return;
        }

        teams = result.data;
        teamCount = result.meta.count;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.getTeamsError());
      });
  }

  function showPage(page: number) {
    teamsPage = page;
    address?.write(filterValues(), page);
    getTeams();
  }

  function onSearchSubmit(term: string) {
    const wanted = term.trim();
    if (wanted !== '' && wanted.length < 3) {
      notifications.danger($LL.searchLengthError());
      return;
    }
    search = wanted;
    showPage(1);
  }

  function clearSearch() {
    search = '';
    showPage(1);
  }

  const changePage = (evt: CustomEvent) => {
    showPage(evt.detail);
  };

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    if (!validateUserIsAdmin($user)) {
      router.route(appRoutes.landing);
      return;
    }

    address = listAddress(params => {
      readAddress(params);
      getTeams();
    });
    readAddress(new URLSearchParams(window.location.search));
    getTeams();

    return () => address?.stop();
  });
</script>

<svelte:head>
  <title>{$LL.teams()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="teams">
  <TableContainer>
    <TableNav
      title={$LL.teams()}
      createBtnEnabled={false}
      searchEnabled={true}
      searchPlaceholder={$LL.name()}
      searchValue={search}
      searchHandler={onSearchSubmit}
    >
      {#if AppConfig.OrganizationsEnabled}
        <Checkbox
          id="teams-all-scopes"
          label={$LL.adminTeamsAllScopes()}
          bind:checked={
            () => allScopes,
            checked => {
              allScopes = !!checked;
              showPage(1);
            }
          }
        />
      {/if}
    </TableNav>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>
            {$LL.name()}
          </HeadCol>
          {#if allScopes}
            <HeadCol>
              {$LL.organization()}
            </HeadCol>
            <HeadCol>
              {$LL.department()}
            </HeadCol>
          {/if}
          <HeadCol>
            {$LL.dateCreated()}
          </HeadCol>
          <HeadCol>
            {$LL.dateUpdated()}
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each teams as team, i}
            <TableRow itemIndex={i}>
              <RowCol>
                <a href={teamPath(team)} class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  >{team.name}</a
                >
              </RowCol>
              {#if allScopes}
                <RowCol>{team.organizationName}</RowCol>
                <RowCol>{team.departmentName}</RowCol>
              {/if}
              <RowCol>
                {new Date(team.createdDate).toLocaleString()}
              </RowCol>
              <RowCol>
                {new Date(team.updatedDate).toLocaleString()}
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
    {#if loaded && teams.length === 0}
      <AdminListEmpty message={$LL.adminNoTeamsFound()} filtered={search !== ''} onClear={clearSearch} />
    {:else}
      <TableFooter bind:current={teamsPage} num_items={teamCount} per_page={teamsPageLimit} on:navigate={changePage} />
    {/if}
  </TableContainer>
</AdminPageLayout>
