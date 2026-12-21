<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';
  import { appRoutes } from '../../../config';
  import { validateUserIsAdmin } from '../../../validationUtils';
  import AdminPageLayout from '../../../components/admin/AdminPageLayout.svelte';
  import Table from '../../../components/table/Table.svelte';
  import HeadCol from '../../../components/table/HeadCol.svelte';
  import TableRow from '../../../components/table/TableRow.svelte';
  import RowCol from '../../../components/table/RowCol.svelte';
  import TableNav from '../../../components/table/TableNav.svelte';
  import TableContainer from '../../../components/table/TableContainer.svelte';
  import TableFooter from '../../../components/table/TableFooter.svelte';
  import AdminListEmpty from '../../../components/admin/AdminListEmpty.svelte';
  import { listAddress, pageFromAddress } from '../../../components/admin/listAddress';

  import type { NotificationService } from '../../../types/notifications';
  import type { ApiClient } from '../../../types/apiclient';
  import type { Organization } from '../../../types/organization';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const organizationsPageLimit = 100;

  let organizationCount = $state(0);
  let organizations = $state<Organization[]>([]);
  let organizationsPage = $state(1);
  let search = $state('');
  let loaded = $state(false);
  let latestRequest = 0;
  let address: ReturnType<typeof listAddress> | undefined;

  function readAddress(params: URLSearchParams) {
    search = params.get('search') ?? '';
    organizationsPage = pageFromAddress(params);
  }

  function getOrganizations() {
    const request = ++latestRequest;
    const params = new URLSearchParams({
      limit: String(organizationsPageLimit),
      offset: String((organizationsPage - 1) * organizationsPageLimit),
    });
    if (search) params.set('search', search);

    xfetch(`/api/admin/organizations?${params}`)
      .then(res => res.json())
      .then(function (result) {
        if (request !== latestRequest) return;

        const lastPage = Math.ceil(result.meta.count / organizationsPageLimit);
        if (result.data.length === 0 && lastPage > 0 && organizationsPage > lastPage) {
          showPage(lastPage);
          return;
        }

        organizations = result.data;
        organizationCount = result.meta.count;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.getOrganizationsError());
      });
  }

  function showPage(page: number) {
    organizationsPage = page;
    address?.write({ search }, page);
    getOrganizations();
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
      getOrganizations();
    });
    readAddress(new URLSearchParams(window.location.search));
    getOrganizations();

    return () => address?.stop();
  });
</script>

<svelte:head>
  <title>
    {$LL.organizations()}
    {$LL.admin()} | {$LL.appName()}
  </title>
</svelte:head>

<AdminPageLayout activePage="organizations">
  <TableContainer>
    <TableNav
      title={$LL.organizations()}
      createBtnEnabled={false}
      searchEnabled={true}
      searchPlaceholder={$LL.name()}
      searchValue={search}
      searchHandler={onSearchSubmit}
    />
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>
            {$LL.name()}
          </HeadCol>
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
          {#each organizations as org, i}
            <TableRow itemIndex={i}>
              <RowCol>
                <a
                  href="{appRoutes.adminOrganizations}/{org.id}"
                  class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600">{org.name}</a
                >
              </RowCol>
              <RowCol>
                {new Date(org.createdDate).toLocaleString()}
              </RowCol>
              <RowCol>
                {new Date(org.updatedDate).toLocaleString()}
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
    {#if loaded && organizations.length === 0}
      <AdminListEmpty message={$LL.adminNoOrganizationsFound()} filtered={search !== ''} onClear={clearSearch} />
    {:else}
      <TableFooter
        bind:current={organizationsPage}
        num_items={organizationCount}
        per_page={organizationsPageLimit}
        on:navigate={changePage}
      />
    {/if}
  </TableContainer>
</AdminPageLayout>
