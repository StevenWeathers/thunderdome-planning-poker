<script lang="ts">
  import { onMount } from 'svelte';
  import { KeyRound } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { errorCode } from '../auth/orgSSO';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrgSSOAuditEvent, OrgSSOSettings } from '../../types/orgsso';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
    // where the browser goes to sign in at the identity provider, replaced in tests
    navigate?: (url: string) => void;
  }

  let {
    xfetch,
    notifications,
    organizationId,
    navigate = (url: string) => {
      window.location.href = url;
    },
  }: Props = $props();

  const ssoPrefix = $derived(`/api/organizations/${organizationId}/sso`);

  let settings = $state<OrgSSOSettings | null>(null);
  let admins = $state<{ id: string; name: string; email: string }[]>([]);
  let audit = $state<OrgSSOAuditEvent[]>([]);

  let issuerUrl = $state('');
  let clientId = $state('');
  let clientSecret = $state('');
  let enabled = $state(false);
  let enforced = $state(false);
  let breakGlassUserId = $state('');
  let revokeApiKeys = $state(false);
  let newDomain = $state('');
  let busy = $state(false);
  let showDelete = $state(false);

  const config = $derived(settings?.config ?? null);

  // the server sends the admin back here after a test sign in with a fixed outcome code, never its own text
  const testOutcome = new URLSearchParams(window.location.search).get('ssoTest') ?? '';

  // the message for an error code the API refused a change with
  async function failure(error: any, fallback: string) {
    const messages: Record<string, string> = {
      ORG_SSO_ISSUER_INVALID: $LL.orgSSOErrIssuer(),
      ORG_SSO_SECRET_REQUIRED: $LL.orgSSOErrSecretRequired(),
      ORG_SSO_DISABLE_FIRST: $LL.orgSSOErrDisableFirst(),
      ORG_SSO_NOT_TESTED: $LL.orgSSOTestRequired(),
      ORG_SSO_NOT_ENABLED: $LL.orgSSOErrNotEnabled(),
      ORG_SSO_BREAK_GLASS_INVALID: $LL.orgSSOErrBreakGlass(),
      ORG_SSO_DOMAIN_INVALID: $LL.orgSSOErrDomainInvalid(),
      ORG_SSO_DOMAIN_PUBLIC: $LL.orgSSOErrDomainPublic(),
      ORG_SSO_DOMAIN_CLAIMED: $LL.orgSSOErrDomainClaimed(),
      ORG_SSO_DOMAIN_EXISTS: $LL.orgSSOErrDomainExists(),
      ORG_SSO_DOMAIN_LIMIT: $LL.orgSSOErrDomainLimit(),
      ORG_SSO_DOMAIN_NOT_VERIFIED: $LL.orgSSODomainNotVerified(),
      RATE_LIMITED: $LL.orgSSOErrRateLimited(),
    };
    notifications.danger(messages[await errorCode(error)] ?? fallback);
  }

  function apply(next: OrgSSOSettings) {
    settings = next;
    issuerUrl = next.config?.issuerUrl ?? '';
    clientId = next.config?.clientId ?? '';
    clientSecret = '';
    enabled = next.config?.enabled ?? false;
    enforced = next.config?.enforced ?? false;
    breakGlassUserId = next.config?.breakGlassUserId ?? '';
    revokeApiKeys = false;
  }

  function load() {
    xfetch(ssoPrefix)
      .then(res => res.json())
      .then(result => {
        apply(result.data);
        if (result.data.config) {
          loadAudit();
        }
      })
      .catch(() => notifications.danger($LL.orgSSOLoadError()));
  }

  function loadAdmins() {
    xfetch(`/api/organizations/${organizationId}/users?limit=1000&offset=0`)
      .then(res => res.json())
      .then(result => {
        admins = (result.data ?? []).filter((u: any) => u.role === 'ADMIN');
      })
      .catch(() => {
        admins = [];
      });
  }

  function loadAudit() {
    xfetch(`${ssoPrefix}/audit?limit=50&offset=0`)
      .then(res => res.json())
      .then(result => {
        audit = result.data ?? [];
      })
      .catch(() => {
        audit = [];
      });
  }

  function saveConfig(e: Event) {
    e.preventDefault();
    busy = true;
    xfetch(ssoPrefix, { method: 'PUT', body: { issuerUrl, clientId, clientSecret } })
      .then(res => res.json())
      .then(() => {
        notifications.success($LL.orgSSOSaveSuccess());
        load();
      })
      .catch(error => failure(error, $LL.orgSSOSaveError()))
      .finally(() => (busy = false));
  }

  function startTest() {
    busy = true;
    xfetch(`${ssoPrefix}/test`, { method: 'POST' })
      .then(res => res.json())
      .then(result => navigate(result.data.authorizeUrl))
      .catch(error => {
        busy = false;
        failure(error, $LL.orgSSOTestFailed());
      });
  }

  function saveStatus(e: Event) {
    e.preventDefault();
    busy = true;
    xfetch(`${ssoPrefix}/status`, {
      method: 'PATCH',
      body: {
        enabled,
        enforced: enabled && enforced,
        breakGlassUserId: enforced ? breakGlassUserId : '',
        revokeApiKeys: !enabled && revokeApiKeys,
      },
    })
      .then(res => res.json())
      .then(() => {
        notifications.success($LL.orgSSOStatusSuccess());
        load();
      })
      .catch(error => failure(error, $LL.orgSSOStatusError()))
      .finally(() => (busy = false));
  }

  function addDomain(e: Event) {
    e.preventDefault();
    xfetch(`${ssoPrefix}/domains`, { body: { domain: newDomain } })
      .then(res => res.json())
      .then(() => {
        newDomain = '';
        load();
      })
      .catch(error => failure(error, $LL.orgSSODomainError()));
  }

  function verifyDomain(domainId: string) {
    xfetch(`${ssoPrefix}/domains/${domainId}/verify`, { method: 'POST' })
      .then(res => res.json())
      .then(() => {
        notifications.success($LL.orgSSODomainVerified());
        load();
      })
      .catch(error => failure(error, $LL.orgSSODomainError()));
  }

  function removeDomain(domainId: string) {
    xfetch(`${ssoPrefix}/domains/${domainId}`, { method: 'DELETE' })
      .then(() => load())
      .catch(error => failure(error, $LL.orgSSODomainError()));
  }

  function deleteConfig() {
    xfetch(ssoPrefix, { method: 'DELETE' })
      .then(() => {
        showDelete = false;
        audit = [];
        notifications.success($LL.orgSSODeleteSuccess());
        load();
      })
      .catch(error => failure(error, $LL.orgSSOSaveError()));
  }

  function statusLabel(status: string) {
    if (status === 'verified') return $LL.orgSSODomainStatusVerified();
    if (status === 'failing') return $LL.orgSSODomainStatusFailing();
    return $LL.orgSSODomainStatusPending();
  }

  onMount(() => {
    load();
    loadAdmins();
  });
</script>

<section class="mt-8 space-y-8" aria-labelledby="org-sso-title" data-testid="org-sso-settings">
  <div>
    <h2 id="org-sso-title" class="flex items-center gap-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      <KeyRound class="h-6 w-6" aria-hidden="true" />
      {$LL.orgSSOTitle()}
    </h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.orgSSODescription()}</p>
  </div>

  {#if testOutcome === 'passed'}
    <p class="text-sm text-green-700 dark:text-green-400" role="status" data-testid="org-sso-test-outcome">
      {$LL.orgSSOTestPassed()}
    </p>
  {:else if testOutcome !== ''}
    <p class="text-sm text-red-600 dark:text-red-400" role="alert" data-testid="org-sso-test-outcome">
      {$LL.orgSSOTestFailed()}
    </p>
  {/if}

  {#if settings}
    {#if !settings.emailConfirmation}
      <p class="text-sm text-amber-700 dark:text-amber-400">{$LL.orgSSOEmailConfirmationOff()}</p>
    {/if}

    <form onsubmit={saveConfig} class="space-y-4" name="org-sso-config">
      <div>
        <label for="org-sso-issuer" class="block text-sm font-medium mb-1 dark:text-gray-300">
          {$LL.orgSSOIssuerUrl()}
        </label>
        <TextInput
          id="org-sso-issuer"
          data-testid="org-sso-issuer"
          type="url"
          required
          placeholder="https://"
          readonly={!!config?.enabled}
          bind:value={issuerUrl}
        />
        {#if config}
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{$LL.orgSSOIssuerChangeHelp()}</p>
          {#if !settings.emailConfirmation}
            <p class="mt-1 text-xs text-amber-700 dark:text-amber-400" data-testid="org-sso-issuer-no-email">
              {$LL.orgSSOIssuerMoveNoEmail()}
            </p>
          {/if}
        {/if}
      </div>
      <div>
        <label for="org-sso-client-id" class="block text-sm font-medium mb-1 dark:text-gray-300">
          {$LL.orgSSOClientId()}
        </label>
        <TextInput id="org-sso-client-id" data-testid="org-sso-client-id" required bind:value={clientId} />
      </div>
      <div>
        <label for="org-sso-client-secret" class="block text-sm font-medium mb-1 dark:text-gray-300">
          {$LL.orgSSOClientSecret()}
        </label>
        <TextInput
          id="org-sso-client-secret"
          data-testid="org-sso-client-secret"
          type="password"
          autocomplete="new-password"
          required={!config}
          placeholder={config ? $LL.orgSSOClientSecretKeep() : ''}
          bind:value={clientSecret}
        />
      </div>
      <div>
        <label for="org-sso-redirect" class="block text-sm font-medium mb-1 dark:text-gray-300">
          {$LL.orgSSORedirectUri()}
        </label>
        <TextInput id="org-sso-redirect" data-testid="org-sso-redirect" readonly value={settings.redirectUri} />
      </div>
      <SolidButton type="submit" disabled={busy} testid="org-sso-save">{$LL.save()}</SolidButton>
    </form>

    {#if config}
      <div class="space-y-2">
        <p class="text-sm dark:text-gray-300" data-testid="org-sso-tested">
          {config.tested ? $LL.orgSSOTested() : $LL.orgSSOTestRequired()}
        </p>
        <HollowButton onClick={startTest} disabled={busy} testid="org-sso-test">{$LL.orgSSOTest()}</HollowButton>
      </div>

      <form onsubmit={saveStatus} class="space-y-4" name="org-sso-status">
        <label class="flex items-center gap-2 dark:text-gray-300">
          <input
            type="checkbox"
            data-testid="org-sso-enabled"
            bind:checked={enabled}
            disabled={!config.tested && !config.enabled}
          />
          {$LL.orgSSOEnabled()}
        </label>
        {#if config.enabled && !enabled}
          <label class="flex items-center gap-2 ms-6 dark:text-gray-300">
            <input type="checkbox" data-testid="org-sso-revoke-keys" bind:checked={revokeApiKeys} />
            {$LL.orgSSORevokeApiKeys()}
          </label>
        {/if}
        <label class="flex items-center gap-2 dark:text-gray-300">
          <input type="checkbox" data-testid="org-sso-enforced" bind:checked={enforced} disabled={!enabled} />
          {$LL.orgSSOEnforced()}
        </label>
        {#if settings.unlinkedAccounts > 0}
          <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="org-sso-unlinked">
            {$LL.orgSSOUnlinkedAccounts({ count: settings.unlinkedAccounts })}
          </p>
        {/if}
        {#if enabled && enforced}
          <div>
            <label for="org-sso-break-glass" class="block text-sm font-medium mb-1 dark:text-gray-300">
              {$LL.orgSSOBreakGlass()}
            </label>
            <SelectInput id="org-sso-break-glass" data-testid="org-sso-break-glass" required bind:value={breakGlassUserId}>
              <option value="" disabled>{$LL.orgSSOBreakGlassChoose()}</option>
              {#each admins as admin (admin.id)}
                <option value={admin.id}>{admin.name} ({admin.email})</option>
              {/each}
            </SelectInput>
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{$LL.orgSSOBreakGlassHelp()}</p>
          </div>
        {/if}
        <SolidButton type="submit" disabled={busy} testid="org-sso-status-save">{$LL.orgSSOStatusSave()}</SolidButton>
      </form>

      <div class="space-y-4">
        <h3 class="text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.orgSSODomains()}</h3>
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.orgSSODomainsHelp()}</p>
        <form onsubmit={addDomain} class="flex gap-2" name="org-sso-domain">
          <label for="org-sso-domain" class="sr-only">{$LL.orgSSODomainAdd()}</label>
          <TextInput
            id="org-sso-domain"
            data-testid="org-sso-domain"
            required
            placeholder="example.com"
            bind:value={newDomain}
          />
          <SolidButton type="submit" testid="org-sso-domain-add">{$LL.orgSSODomainAdd()}</SolidButton>
        </form>
        <ul class="space-y-3" data-testid="org-sso-domains">
          {#each settings.domains as domain (domain.id)}
            <li class="rounded-lg border border-gray-200 dark:border-gray-700 p-4 space-y-2">
              <div class="flex items-center justify-between gap-4">
                <span class="font-medium dark:text-white">{domain.domain}</span>
                <span
                  class="text-sm {domain.status === 'verified'
                    ? 'text-green-700 dark:text-green-400'
                    : domain.status === 'failing'
                      ? 'text-red-600 dark:text-red-400'
                      : 'text-gray-600 dark:text-gray-400'}"
                >
                  {statusLabel(domain.status)}
                </span>
              </div>
              {#if domain.status !== 'verified'}
                <dl class="text-xs grid grid-cols-[auto_1fr] gap-x-2 gap-y-1 dark:text-gray-300">
                  <dt class="font-medium">{$LL.orgSSODomainRecordName()}</dt>
                  <dd class="font-mono break-all">{domain.recordName}</dd>
                  <dt class="font-medium">{$LL.orgSSODomainRecordValue()}</dt>
                  <dd class="font-mono break-all">{domain.recordValue}</dd>
                </dl>
              {/if}
              <div class="flex gap-2">
                {#if domain.status !== 'verified'}
                  <HollowButton onClick={() => verifyDomain(domain.id)} testid="org-sso-domain-verify">
                    {$LL.orgSSODomainVerify()}
                  </HollowButton>
                {/if}
                <HollowButton onClick={() => removeDomain(domain.id)} color="red" testid="org-sso-domain-remove">
                  {$LL.remove()}
                </HollowButton>
              </div>
            </li>
          {/each}
        </ul>
      </div>

      {#if audit.length > 0}
        <div class="space-y-2">
          <h3 class="text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.orgSSOAudit()}</h3>
          <ul class="text-sm divide-y divide-gray-200 dark:divide-gray-700 dark:text-gray-300" data-testid="org-sso-audit">
            {#each audit as event (event.id)}
              <li class="py-2 flex flex-wrap gap-x-4">
                <time datetime={event.createdAt}>{new Date(event.createdAt).toLocaleString()}</time>
                <span class="font-medium">{event.event.replaceAll('_', ' ')}</span>
                {#if event.userName}<span>{event.userName}</span>{/if}
                {#if event.detail?.reason}<span class="text-gray-500">{event.detail.reason.replaceAll('_', ' ')}</span>{/if}
              </li>
            {/each}
          </ul>
        </div>
      {/if}

      <HollowButton onClick={() => (showDelete = true)} color="red" testid="org-sso-delete">
        {$LL.orgSSODelete()}
      </HollowButton>
    {/if}
  {/if}
</section>

{#if showDelete}
  <DeleteConfirmation
    toggleDelete={() => (showDelete = false)}
    handleDelete={deleteConfig}
    confirmText={$LL.orgSSODeleteConfirm()}
    confirmBtnText={$LL.orgSSODelete()}
  />
{/if}
