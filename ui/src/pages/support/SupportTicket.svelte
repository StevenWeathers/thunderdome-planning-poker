<script lang="ts">
  import { untrack } from 'svelte';
  import { ArrowLeft } from '@lucide/svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import TicketThread from '../../components/support/TicketThread.svelte';
  import TicketResolution from '../../components/support/TicketResolution.svelte';
  import TicketStatus from '../../components/support/TicketStatus.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import { formatTimestamp } from '../../dateUtils';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { UserSupportTicket } from '../../types/support';

  interface Props {
    ticketId: string;
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { ticketId, xfetch, router, notifications }: Props = $props();

  let ticket: UserSupportTicket | null = $state(null);
  let notFound: boolean = $state(false);

  function getTicket(id: string, clear: boolean = true) {
    if (clear) {
      ticket = null;
      notFound = false;
    }
    xfetch(`/api/users/${$user.id}/support-tickets/${id}`)
      .then(res => res.json())
      .then(result => {
        // a slower answer for the ticket left behind is dropped
        if (id === ticketId) ticket = result.data;
      })
      .catch(error => {
        if (error?.[1]?.status === 404) {
          notFound = true;
          return;
        }
        notifications.danger($LL.getSupportTicketsError());
      });
  }

  async function reply(body: string) {
    const id = ticketId;
    try {
      await xfetch(`/api/users/${$user.id}/support-tickets/${id}/replies`, { body: { body } });
    } catch (error: any) {
      notifications.danger(error?.[1]?.status === 429 ? $LL.supportTicketReplyTooMany() : $LL.supportTicketReplyError());
      return false;
    }
    // the reply may have reopened it
    getTicket(id, false);
    return true;
  }

  // this component is reused when moving between tickets, such as from a notification
  $effect(() => {
    const id = ticketId;
    untrack(() => {
      if (!$user.id) {
        router.route(appRoutes.login);
        return;
      }
      getTicket(id);
    });
  });
</script>

<svelte:head>
  <title>{$LL.supportTicketTitle()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="max-w-3xl mx-auto text-gray-900 dark:text-gray-100">
    <a class="inline-flex items-center gap-1 mb-4 text-blue-600 dark:text-sky-400" href={appRoutes.supportTickets}>
      <ArrowLeft class="w-4 h-4 rtl:rotate-180" />{$LL.supportTicketBack()}
    </a>

    {#if notFound}
      <p>{$LL.supportTicketNotFound()}</p>
    {:else if ticket}
      <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
        <h1 class="text-3xl font-semibold font-rajdhani uppercase">{$LL.supportTicketTitle()}</h1>
        <TicketStatus resolved={ticket.resolvedAt !== null} />
      </div>
      {#if ticket.resolution}
        <div class="mb-4"><TicketResolution resolution={ticket.resolution} /></div>
      {/if}
      <section class="bg-white dark:bg-gray-800 shadow-md rounded-lg p-6">
        <h2 class="text-lg font-semibold">{$LL.supportTicketInquiry()}</h2>
        <p class="text-sm text-gray-500 dark:text-gray-400 mb-3">{formatTimestamp(ticket.createdAt)}</p>
        <p class="whitespace-pre-line break-words">{ticket.inquiry}</p>
      </section>
      <div class="mt-4">
        {#key ticket.id}
          <TicketThread
            messages={ticket.messages ?? []}
            hint={ticket.resolvedAt ? $LL.supportTicketReopenHint() : ''}
            onReply={reply}
          />
        {/key}
      </div>
    {/if}
  </div>
</PageLayout>
