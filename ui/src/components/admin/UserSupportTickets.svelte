<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import Table from '../table/Table.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import TableFooter from '../table/TableFooter.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';
  import TicketStatus from '../support/TicketStatus.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { AdminUserSupportTicket } from '../../types/user';

  interface Props {
    userId: string;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { userId, xfetch, notifications }: Props = $props();

  const pageLimit = 20;
  let tickets: AdminUserSupportTicket[] | null = $state(null);
  let count = $state(0);
  let currentPage = $state(1);

  function getTickets() {
    const offset = (currentPage - 1) * pageLimit;
    xfetch(`/api/admin/users/${userId}/support-tickets?limit=${pageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        tickets = result.data;
        count = result.meta.count;
      })
      .catch(() => {
        notifications.danger($LL.adminUserSupportTicketsError());
      });
  }

  const changePage = (evt: CustomEvent) => {
    currentPage = evt.detail;
    getTickets();
  };

  onMount(getTickets);
</script>

{#if tickets}
  <div class="mb-6 lg:mb-8" data-testid="admin-user-support-tickets">
    <TableContainer>
      <TableNav title={$LL.supportTickets()} createBtnEnabled={false} />
      {#if count === 0}
        <p class="px-4 pb-4 text-gray-500 dark:text-gray-400">{$LL.adminUserNoSupportTickets()}</p>
      {:else}
        <Table>
          {#snippet header()}
            <tr>
              <HeadCol>{$LL.supportTicketTitle()}</HeadCol>
              <HeadCol>{$LL.dateCreated()}</HeadCol>
              <HeadCol>{$LL.adminUserAssignedTo()}</HeadCol>
              <HeadCol>{$LL.supportTicketStatus()}</HeadCol>
            </tr>
          {/snippet}
          {#snippet body({ class: className })}
            <tbody class={className}>
              {#each tickets as ticket, i (ticket.id)}
                <TableRow itemIndex={i}>
                  <RowCol>
                    <a
                      href="{appRoutes.adminSupportTickets}/{ticket.id}"
                      class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600">{ticket.id}</a
                    >
                  </RowCol>
                  <RowCol>{new Date(ticket.createdAt).toLocaleString()}</RowCol>
                  <RowCol>{ticket.assignedToName || '—'}</RowCol>
                  <RowCol>
                    <TicketStatus resolved={ticket.resolvedAt !== null} />
                  </RowCol>
                </TableRow>
              {/each}
            </tbody>
          {/snippet}
        </Table>
        <TableFooter bind:current={currentPage} num_items={count} per_page={pageLimit} on:navigate={changePage} />
      {/if}
    </TableContainer>
  </div>
{/if}
