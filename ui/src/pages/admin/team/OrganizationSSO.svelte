<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';
  import { appRoutes } from '../../../config';
  import { validateUserIsAdmin } from '../../../validationUtils';
  import AdminPageLayout from '../../../components/admin/AdminPageLayout.svelte';
  import Badge from '../../../components/global/Badge.svelte';
  import HollowButton from '../../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../../components/global/DeleteConfirmation.svelte';
  import Table from '../../../components/table/Table.svelte';
  import HeadCol from '../../../components/table/HeadCol.svelte';
  import TableRow from '../../../components/table/TableRow.svelte';
  import RowCol from '../../../components/table/RowCol.svelte';
  import TableNav from '../../../components/table/TableNav.svelte';
  import TableContainer from '../../../components/table/TableContainer.svelte';
  import TableFooter from '../../../components/table/TableFooter.svelte';
  import { errorCode } from '../../../components/auth/orgSSO';

  import type { NotificationService } from '../../../types/notifications';
  import type { ApiClient } from '../../../types/apiclient';
  import type { OrgSSOAdminStatus, OrgSSOOverview, OrgSSOUnavailableReason } from '../../../types/orgsso';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const pageLimit = 100;

  let status = $state<OrgSSOAdminStatus | null>(null);
  let organizations = $state<OrgSSOOverview[]>([]);
  let count = $state(0);
  let page = $state(1);
  let pending = $state<{ org: OrgSSOOverview; action: 'unenforce' | 'disable' } | null>(null);

  const reasonText = (reason: OrgSSOUnavailableReason) => {
    switch (reason) {
      case 'disabled':
        return $LL.adminOrgSSOReasonDisabled();
      case 'auth_method':
        return $LL.adminOrgSSOReasonAuthMethod();
      case 'organizations':
        return $LL.adminOrgSSOReasonOrganizations();
      default:
        return $LL.adminOrgSSOReasonAesKey();
    }
  };

  function issuerHost(url: string) {
    try {
      return new URL(url).host;
    } catch {
      return url;
    }
  }

  function load() {
    const offset = (page - 1) * pageLimit;
    xfetch(`/api/admin/organization-sso?limit=${pageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(function (result) {
        status = result.data.status;
        organizations = result.data.organizations;
        count = result.meta?.count ?? organizations.length;
      })
      .catch(function () {
        notifications.danger($LL.adminOrgSSOLoadError());
      });
  }

  const changePage = (evt: CustomEvent) => {
    page = evt.detail;
    load();
  };

  function stop() {
    if (!pending) {
      return;
    }
    const { org, action } = pending;
    pending = null;
    xfetch(`/api/admin/organizations/${org.organizationId}/sso/${action}`, { method: 'POST' })
      .then(function () {
        notifications.success(action === 'disable' ? $LL.adminOrgSSODisabled() : $LL.adminOrgSSOUnenforced());
        load();
      })
      .catch(async function (error) {
        if ((await errorCode(error)) === 'SSO_ALREADY_STOPPED') {
          notifications.warning($LL.adminOrgSSOAlreadyStopped());
          load();
          return;
        }
        notifications.danger($LL.adminOrgSSOStopError());
      });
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

    load();
  });
</script>

<svelte:head>
  <title>
    {$LL.adminOrgSSOTitle()}
    {$LL.admin()} | {$LL.appName()}
  </title>
</svelte:head>

<AdminPageLayout activePage="OrganizationSSO">
  {#if status}
    <div
      class="mb-6 rounded-lg border border-gray-200 dark:border-gray-700 p-4 space-y-2 text-gray-700 dark:text-gray-300"
      data-testid="org-sso-status"
    >
      {#if status.available}
        <p class="font-semibold text-green-700 dark:text-green-400">{$LL.adminOrgSSOAvailable()}</p>
        <p>{status.emailConfirmation ? $LL.adminOrgSSOEmailOn() : $LL.adminOrgSSOEmailOff()}</p>
        {#if status.subscriptionRequired}
          <p>{$LL.adminOrgSSOSubscriptionRequired()}</p>
        {/if}
        <p>{$LL.adminOrgSSOPrivateNetworks({ count: status.allowedPrivateNetworks })}</p>
      {:else}
        <p class="font-semibold text-red-700 dark:text-red-400">{$LL.adminOrgSSOUnavailable()}</p>
        <ul class="list-disc ps-6">
          {#each status.reasons as reason}
            <li>{reasonText(reason)}</li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}

  <TableContainer>
    <TableNav title={$LL.adminOrgSSOTitle()} createBtnEnabled={false} />
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.adminOrgSSOOrganization()}</HeadCol>
          <HeadCol>{$LL.adminOrgSSOStatus()}</HeadCol>
          <HeadCol>{$LL.adminOrgSSOIssuer()}</HeadCol>
          <HeadCol>{$LL.adminOrgSSODomains()}</HeadCol>
          <HeadCol>{$LL.adminOrgSSOAccounts()}</HeadCol>
          <HeadCol type="action">
            <span class="sr-only">{$LL.adminOrgSSOActions()}</span>
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each organizations as org, i (org.organizationId)}
            <TableRow itemIndex={i}>
              <RowCol>
                <a
                  href="{appRoutes.adminOrganizations}/{org.organizationId}"
                  class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  >{org.organizationName}</a
                >
                {#if !org.subscribed}
                  <div class="text-sm text-gray-500 dark:text-gray-400">{$LL.adminOrgSSOUnsubscribed()}</div>
                {/if}
              </RowCol>
              <RowCol>
                <div class="flex flex-wrap gap-1">
                  {#if org.enforced}
                    <Badge label={$LL.adminOrgSSORequired()} color="red" />
                  {:else if org.enabled}
                    <Badge label={$LL.adminOrgSSOOn()} color="green" />
                  {:else}
                    <Badge label={$LL.adminOrgSSOOff()} color="gray" />
                  {/if}
                  {#if !org.tested}
                    <Badge label={$LL.adminOrgSSONotTested()} color="gray" />
                  {/if}
                </div>
              </RowCol>
              <RowCol>{issuerHost(org.issuerUrl)}</RowCol>
              <RowCol>
                {$LL.adminOrgSSODomainsSummary({
                  verified: org.domainsVerified,
                  failing: org.domainsFailing,
                  pending: org.domainsPending,
                })}
              </RowCol>
              <RowCol>
                {$LL.adminOrgSSOAccountsSummary({ linked: org.linkedAccounts, unlinked: org.unlinkedAccounts })}
              </RowCol>
              <RowCol type="action">
                <div class="flex justify-end gap-2">
                  {#if org.enforced}
                    <HollowButton
                      color="orange"
                      onClick={() => (pending = { org, action: 'unenforce' })}
                      testid="org-sso-unenforce-{org.organizationId}"
                    >
                      {$LL.adminOrgSSOUnenforce()}
                    </HollowButton>
                  {/if}
                  {#if org.enabled}
                    <HollowButton
                      color="red"
                      onClick={() => (pending = { org, action: 'disable' })}
                      testid="org-sso-disable-{org.organizationId}"
                    >
                      {$LL.adminOrgSSODisable()}
                    </HollowButton>
                  {/if}
                </div>
              </RowCol>
            </TableRow>
          {:else}
            <TableRow itemIndex={0}>
              <RowCol colspan={6}>{$LL.adminOrgSSOEmpty()}</RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
    <TableFooter bind:current={page} num_items={count} per_page={pageLimit} on:navigate={changePage} />
  </TableContainer>
</AdminPageLayout>

{#if pending}
  <DeleteConfirmation
    toggleDelete={() => (pending = null)}
    handleDelete={stop}
    permanent={false}
    confirmText={pending.action === 'disable'
      ? $LL.adminOrgSSODisableConfirm({ name: pending.org.organizationName })
      : $LL.adminOrgSSOUnenforceConfirm({ name: pending.org.organizationName })}
    confirmBtnText={pending.action === 'disable' ? $LL.adminOrgSSODisable() : $LL.adminOrgSSOUnenforce()}
    ariaLabel={$LL.adminOrgSSOActions()}
  />
{/if}
