<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin } from '../../validationUtils';
  import AdminPageLayout from '../../components/admin/AdminPageLayout.svelte';
  import InstanceConfig from '../../components/admin/InstanceConfig.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import HeadCol from '../../components/table/HeadCol.svelte';
  import RowCol from '../../components/table/RowCol.svelte';
  import Table from '../../components/table/Table.svelte';
  import TableContainer from '../../components/table/TableContainer.svelte';
  import TableNav from '../../components/table/TableNav.svelte';
  import TableRow from '../../components/table/TableRow.svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ConfigSection, JobStatus, SystemStatus } from '../../types/system';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  let status: SystemStatus | null = $state(null);
  let loaded = $state(false);
  let sending = $state(false);
  let sendError = $state('');
  let config: ConfigSection[] = $state([]);

  // a job added later shows by its own name until it is given one here
  const jobNames = $derived<Record<string, string>>({
    integration_jobs: $LL.systemJobIntegration(),
    invite_emails: $LL.systemJobInviteEmails(),
    email_retries: $LL.systemJobEmailRetries(),
    item_emails: $LL.systemJobItemEmails(),
    feedback_portal: $LL.systemJobFeedbackPortal(),
    team_digests: $LL.systemJobTeamDigests(),
    checkin_reminders: $LL.systemJobCheckinReminders(),
    project_webhooks: $LL.systemJobProjectWebhooks(),
    org_sso_domains: $LL.systemJobOrgSsoDomains(),
    scim_provisioning: $LL.systemJobScim(),
    wiki_reviews: $LL.systemJobWikiReviews(),
    agreement_reminders: $LL.systemJobAgreementReminders(),
    profile_reminders: $LL.systemJobProfileReminders(),
    review_reminders: $LL.systemJobReviewReminders(),
    item_archiving: $LL.systemJobItemArchiving(),
    daily_stats: $LL.systemJobDailyStats(),
    file_sweep: $LL.systemJobFileSweep(),
  });

  const offReasons = $derived<Record<string, string>>({
    smtp_disabled: $LL.systemOffSmtp(),
    item_email_disabled: $LL.systemOffItemEmail(),
    feedback_portal_disabled: $LL.systemOffFeedbackPortal(),
    project_webhooks_disabled: $LL.systemOffProjectWebhooks(),
    org_sso_disabled: $LL.systemOffOrgSso(),
    scim_disabled: $LL.systemOffScim(),
    wiki_disabled: $LL.systemOffWiki(),
    external_storage_not_configured: $LL.systemOffExternalStorage(),
  });

  const details = $derived(
    status
      ? [
          { label: $LL.systemVersion(), value: status.version },
          {
            label: $LL.systemDatabase(),
            value: status.databaseReachable ? $LL.systemReachable() : $LL.systemUnreachable(),
          },
          {
            label: $LL.systemMigrationVersion(),
            value: status.migrationVersion ? String(status.migrationVersion) : $LL.systemUnknown(),
          },
          { label: $LL.systemWebsocketBus(), value: status.websocketBus },
          { label: $LL.systemStorage(), value: status.storageBackend },
          { label: $LL.systemSmtp(), value: status.smtpEnabled ? $LL.systemOn() : $LL.systemOff() },
        ]
      : [],
  );

  const formatDate = (date: string | null) => (date ? new Date(date).toLocaleString() : $LL.systemNever());

  function getStatus() {
    return xfetch('/api/admin/system')
      .then(res => res.json())
      .then(function (result) {
        status = result.data;
        loaded = true;
      })
      .catch(function () {
        loaded = true;
        notifications.danger($LL.systemGetError());
      });
  }

  function getConfig() {
    return xfetch('/api/admin/config')
      .then(res => res.json())
      .then(function (result) {
        config = result.data;
      })
      .catch(function () {
        notifications.danger($LL.systemConfigGetError());
      });
  }

  async function failureMessage(response?: Response) {
    if (response?.status === 429) return $LL.systemTestEmailRateLimited();
    // a mail server's own words are the most use
    const body = response?.status === 502 ? await response.json().catch(() => null) : null;
    return body?.error || $LL.systemTestEmailError();
  }

  function sendTestEmail() {
    sending = true;
    sendError = '';

    return xfetch('/api/admin/system/test-email', { method: 'POST' })
      .then(res => res.json())
      .then(function (result) {
        notifications.success($LL.systemTestEmailSent({ email: result.data.email }));
      })
      .catch(async function (error: [unknown, Response?]) {
        sendError = await failureMessage(error?.[1]);
      })
      .finally(() => (sending = false));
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

    getStatus();
    getConfig();
  });
</script>

<svelte:head>
  <title>{$LL.systemPageTitle()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

{#snippet jobState(job: JobStatus)}
  {#if job.enabled}
    <span class="block">{$LL.systemOn()}</span>
    {#if job.late}
      <span
        class="inline-block rounded bg-amber-100 px-2 text-xs font-semibold text-amber-900 dark:bg-amber-900/40 dark:text-amber-200"
      >
        {$LL.systemLate()}
      </span>
    {/if}
  {:else}
    <span class="block">{$LL.systemOff()}</span>
    <span class="block text-xs text-gray-500 dark:text-gray-400">
      {offReasons[job.disabledReason] ?? job.disabledReason}
    </span>
  {/if}
{/snippet}

<AdminPageLayout activePage="system">
  <TableContainer>
    <TableNav title={$LL.systemPageTitle()} createBtnEnabled={false} />

    {#if !loaded}
      <p class="px-4 pb-4 text-gray-600 dark:text-gray-400">{$LL.systemLoading()}</p>
    {:else if status}
      <dl class="grid gap-4 px-4 pb-4 sm:grid-cols-2 lg:grid-cols-3">
        {#each details as { label, value } (label)}
          <div>
            <dt class="text-sm text-gray-500 dark:text-gray-400">{label}</dt>
            <dd class="font-semibold dark:text-white" dir="auto">{value}</dd>
          </div>
        {/each}
      </dl>

      <div class="px-4 pb-4">
        <HollowButton color="blue" onClick={sendTestEmail} disabled={!status.smtpEnabled || sending}>
          {$LL.systemSendTestEmail()}
        </HollowButton>
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">{$LL.systemTestEmailHelp()}</p>
        {#if sendError}
          <p
            role="alert"
            dir="auto"
            class="mt-2 break-words rounded-lg border border-red-300 bg-red-50 p-4 text-red-900 dark:border-red-700 dark:bg-red-900/30 dark:text-red-200"
          >
            {sendError}
          </p>
        {/if}
      </div>
    {/if}
  </TableContainer>

  {#if status}
    <div class="mt-6">
      <TableContainer>
        <TableNav title={$LL.systemJobs()} createBtnEnabled={false} />
        {#if !status.jobRunsRead}
          <p role="status" class="px-4 pb-4 text-amber-800 dark:text-amber-200">{$LL.systemJobRunsUnread()}</p>
        {/if}
        <Table>
          {#snippet header()}
            <tr>
              <HeadCol>{$LL.systemJob()}</HeadCol>
              <HeadCol>{$LL.systemState()}</HeadCol>
              <HeadCol>{$LL.systemLastStarted()}</HeadCol>
              <HeadCol>{$LL.systemLastFinished()}</HeadCol>
              <HeadCol>{$LL.systemLastError()}</HeadCol>
            </tr>
          {/snippet}
          {#snippet body({ class: className })}
            <tbody class={className}>
              {#each status?.jobs ?? [] as job, i (job.name)}
                <TableRow itemIndex={i}>
                  <RowCol>{jobNames[job.name] ?? job.name}</RowCol>
                  <RowCol>{@render jobState(job)}</RowCol>
                  <RowCol>{formatDate(job.lastStartedAt)}</RowCol>
                  <RowCol>{formatDate(job.lastFinishedAt)}</RowCol>
                  <RowCol>
                    {#if job.lastError}
                      <div class="min-w-[14rem] whitespace-normal break-words" dir="auto">
                        <span class="block">{job.lastError}</span>
                        <span class="block text-xs text-gray-500 dark:text-gray-400">{formatDate(job.lastErrorAt)}</span>
                      </div>
                    {/if}
                  </RowCol>
                </TableRow>
              {/each}
            </tbody>
          {/snippet}
        </Table>
      </TableContainer>
    </div>
  {/if}

  {#if config.length}
    <div class="mt-6">
      <InstanceConfig sections={config} />
    </div>
  {/if}
</AdminPageLayout>
