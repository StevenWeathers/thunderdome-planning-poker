<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import TableContainer from '../../components/table/TableContainer.svelte';
  import TableNav from '../../components/table/TableNav.svelte';
  import Table from '../../components/table/Table.svelte';
  import HeadCol from '../../components/table/HeadCol.svelte';
  import TableRow from '../../components/table/TableRow.svelte';
  import RowCol from '../../components/table/RowCol.svelte';
  import TableFooter from '../../components/table/TableFooter.svelte';
  import TicketStatus from '../../components/support/TicketStatus.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import { formatTimestamp } from '../../dateUtils';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { UserSupportTicket } from '../../types/support';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const pageLimit = 20;
  let tickets: UserSupportTicket[] = $state([]);
  let count: number = $state(0);
  let currentPage: number = $state(1);
  let loaded: boolean = $state(false);

  function getTickets() {
    xfetch(`/api/users/${$user.id}/support-tickets?limit=${pageLimit}&offset=${(currentPage - 1) * pageLimit}`)
      .then(res => res.json())
      .then(result => {
        tickets = result.data;
        count = result.meta.count;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.getSupportTicketsError());
      });
  }

  const changePage = (evt: CustomEvent) => {
    currentPage = evt.detail;
    getTickets();
  };

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    getTickets();
  });
</script>

<svelte:head>
  <title>{$LL.supportTicketsMine()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <TableContainer>
    <TableNav title={$LL.supportTicketsMine()} createBtnEnabled={false} />
    {#if loaded && count === 0}
      <div class="p-8 text-center text-gray-600 dark:text-gray-300">
        <p class="mb-2">{$LL.supportTicketsEmpty()}</p>
        <a class="text-blue-600 dark:text-sky-400 underline" href={appRoutes.support}>{$LL.supportTicketsContact()}</a>
      </div>
    {:else}
      <Table>
        {#snippet header()}
          <tr>
            <HeadCol>{$LL.supportTicketInquiry()}</HeadCol>
            <HeadCol>{$LL.supportTicketSubmitted()}</HeadCol>
            <HeadCol>{$LL.supportTicketStatus()}</HeadCol>
          </tr>
        {/snippet}
        {#snippet body({ class: className })}
          <tbody class={className}>
            {#each tickets as ticket, i (ticket.id)}
              <TableRow itemIndex={i}>
                <RowCol>
                  <a
                    class="text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600 break-words"
                    href="{appRoutes.supportTickets}/{ticket.id}"
                  >
                    {ticket.inquiry.length > 80 ? `${ticket.inquiry.substring(0, 80)}...` : ticket.inquiry}
                  </a>
                </RowCol>
                <RowCol>{formatTimestamp(ticket.createdAt)}</RowCol>
                <RowCol><TicketStatus resolved={ticket.resolvedAt !== null} /></RowCol>
              </TableRow>
            {/each}
          </tbody>
        {/snippet}
      </Table>
      <TableFooter bind:current={currentPage} num_items={count} per_page={pageLimit} on:navigate={changePage} />
    {/if}
  </TableContainer>
</PageLayout>
