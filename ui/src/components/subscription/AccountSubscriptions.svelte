<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import HeadCol from '../table/HeadCol.svelte';
  import RowCol from '../table/RowCol.svelte';
  import Table from '../table/Table.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import TableRow from '../table/TableRow.svelte';
  import { subscriptionStatus } from './subscriptionStatus';
  import { statusLabel, typeLabel } from './subscriptionLabels';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the account to show, one of these */
    userId?: string;
    teamId?: string;
    organizationId?: string;
    /** organizationId is that of the department being looked at */
    isDepartment?: boolean;
  }

  let { xfetch, notifications, userId, teamId, organizationId, isDepartment = false }: Props = $props();

  interface Subscription {
    id: string;
    organization_id: string;
    type: string;
    active: boolean;
    expires: string;
  }

  let subscriptions = $state<Subscription[]>();

  let coveredByOrganization = $derived(
    (Boolean(teamId) || isDepartment) &&
      (subscriptions ?? []).some(s => s.organization_id && ['active', 'expiring'].includes(subscriptionStatus(s))),
  );

  onMount(() => {
    if (!AppConfig.SubscriptionsEnabled) return;

    const account = Object.entries({ userId, teamId, organizationId }).filter((e): e is [string, string] =>
      Boolean(e[1]),
    );
    xfetch(`/api/subscriptions?${new URLSearchParams([...account, ['limit', '100']])}`)
      .then(res => res.json())
      .then(function (result) {
        subscriptions = result.data;
      })
      .catch(function () {
        notifications.danger($LL.subscriptionsGetError());
      });
  });
</script>

{#if AppConfig.SubscriptionsEnabled}
  <div class="w-full mb-6 lg:mb-8" data-testid="account-subscriptions">
    <TableContainer>
      <TableNav title={$LL.adminPageSubscriptions()} createBtnEnabled={false} />
      {#if coveredByOrganization}
        <p class="px-4 py-2 text-sm font-bold text-green-700 dark:text-lime-400" data-testid="covered-by-organization">
          {$LL.subscriptionCoveredByOrganization()}
        </p>
      {/if}
      {#if subscriptions?.length === 0}
        <p class="px-4 py-2 text-sm text-gray-600 dark:text-gray-400">{$LL.subscriptionNone()}</p>
      {:else if subscriptions}
        <Table>
          {#snippet header()}
            <tr>
              <HeadCol>{$LL.subscriptionStatus()}</HeadCol>
              <HeadCol>{$LL.type()}</HeadCol>
              <HeadCol>{$LL.subscriptionExpires()}</HeadCol>
              <HeadCol type="action">
                <span class="sr-only">{$LL.actions()}</span>
              </HeadCol>
            </tr>
          {/snippet}
          {#snippet body({ class: className })}
            <tbody class={className}>
              {#each subscriptions ?? [] as subscription, i}
                <TableRow itemIndex={i} testid="account-subscription-{subscription.id}">
                  <RowCol>{statusLabel($LL, subscriptionStatus(subscription))}</RowCol>
                  <RowCol>{typeLabel($LL, subscription.type)}</RowCol>
                  <RowCol>{new Date(subscription.expires).toLocaleString()}</RowCol>
                  <RowCol type="action">
                    <a
                      href="{appRoutes.adminSubscriptions}/{subscription.id}"
                      class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                    >
                      {$LL.subscriptionView()}
                    </a>
                  </RowCol>
                </TableRow>
              {/each}
            </tbody>
          {/snippet}
        </Table>
      {/if}
    </TableContainer>
  </div>
{/if}
