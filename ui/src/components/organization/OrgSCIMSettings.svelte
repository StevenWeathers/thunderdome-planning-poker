<script lang="ts">
  import { onMount } from 'svelte';
  import { RefreshCw } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';

  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationRole } from '../../types/team';
  import type { ScimAction, ScimAuditEvent, ScimPreview, ScimStatus, ScimWaitingUser } from '../../types/scim';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, notifications, organizationId }: Props = $props();

  const orgPrefix = $derived(`/api/organizations/${organizationId}`);
  const scimPrefix = $derived(`${orgPrefix}/scim`);

  let status = $state<ScimStatus | null>(null);
  let roles = $state<OrganizationRole[]>([]);
  let preview = $state<ScimPreview | null>(null);
  let waiting = $state<ScimWaitingUser[]>([]);
  let log = $state<ScimAuditEvent[]>([]);
  let token = $state('');
  let reportingRoleId = $state('');
  let approved = $state<string[]>([]);
  let busy = $state(false);
  let confirmOff = $state(false);
  let confirmRotate = $state(false);

  const config = $derived(status?.config ?? null);
  const role = $derived(roles.find(r => r.id === reportingRoleId));
  const held = $derived(waiting.filter(u => u.held));
  const issues = $derived(waiting.filter(u => !u.held && u.issue));

  function get<T>(url: string, then: (data: T) => void) {
    xfetch(url)
      .then(res => res.json())
      .then(result => then(result.data))
      .catch(() => notifications.danger($LL.scimLoadError()));
  }

  function load() {
    get<ScimStatus>(scimPrefix, data => {
      status = data;
      reportingRoleId = data.config?.reportingRoleId ?? '';
      if (data.config) {
        get<ScimWaitingUser[]>(`${scimPrefix}/waiting`, users => {
          waiting = users;
          approved = [];
        });
        get<ScimAuditEvent[]>(`${scimPrefix}/log?limit=50&offset=0`, events => (log = events));
      } else {
        preview = null;
        waiting = [];
        log = [];
      }
    });
  }

  function change(url: string, options: { method: string; body?: unknown }, success: string) {
    busy = true;
    return xfetch(url, options)
      .then(res => res.json())
      .then(result => {
        if (success) notifications.success(success);
        load();
        return result;
      })
      .catch(async error => {
        // the provider sent more since the preview, which has to be looked at again
        const changed = (await apiErrorCode(error)) === 'SCIM_PREVIEW_CHANGED';
        notifications.danger(changed ? $LL.scimPreviewChanged() : $LL.scimSaveError());
        if (changed) loadPreview();
        return null;
      })
      .finally(() => (busy = false));
  }

  function createToken() {
    confirmRotate = false;
    change(`${scimPrefix}/token`, { method: 'POST' }, '').then(result => {
      if (result) token = result.data.token;
    });
  }

  function turnOff() {
    confirmOff = false;
    change(scimPrefix, { method: 'DELETE' }, $LL.scimTurnedOff()).then(() => (token = ''));
  }

  function saveRole() {
    change(scimPrefix, { method: 'PUT', body: { reportingRoleId } }, $LL.scimSaved()).then(() => {
      if (preview) loadPreview();
    });
  }

  function loadPreview() {
    get<ScimPreview>(`${scimPrefix}/preview`, data => (preview = data));
  }

  function applySync() {
    change(`${scimPrefix}/apply`, { method: 'POST', body: { version: preview?.version } }, $LL.scimApplied()).then(result => {
      if (result) preview = null;
    });
  }

  function approve() {
    change(`${scimPrefix}/approve`, { method: 'POST', body: { ids: approved } }, $LL.scimApproved());
  }

  const accessLabel = (access: string) =>
    access === 'all' ? $LL.orgRoleAccessAll() : access === 'direct' ? $LL.orgRoleAccessDirect() : $LL.orgRoleAccessNone();

  function reasonLabel(reason: string, name: string = '') {
    const labels: Record<string, string> = {
      no_email: $LL.scimReasonNoEmail(),
      removed_by_admin: $LL.scimReasonRemovedByAdmin(),
      last_admin: $LL.scimReasonLastAdmin(),
      break_glass: $LL.scimReasonBreakGlass(),
      department_unmatched: $LL.scimReasonDepartmentUnmatched({ name }),
      structure_off: $LL.scimReasonStructureOff(),
      manager_unavailable: $LL.scimReasonManagerUnavailable(),
      no_reporting_role: $LL.scimReasonNoReportingRole(),
      member_unmatched: $LL.scimReasonMemberUnmatched(),
      MEMBER_DISABLED: $LL.scimReasonMemberDisabled(),
      MEMBER_DISABLE_LAST_ADMIN: $LL.scimReasonLastAdmin(),
      ORGANIZATION_REPORTING_LOOP: $LL.orgReportingLoopError(),
    };
    return labels[reason] ?? $LL.scimReasonFailed();
  }

  function eventLabel(event: string) {
    const labels: Record<string, string> = {
      token_created: $LL.scimEventTokenCreated(),
      token_rotated: $LL.scimEventTokenRotated(),
      turned_off: $LL.scimEventTurnedOff(),
      reporting_role_set: $LL.scimEventReportingRoleSet(),
      applied: $LL.scimEventApplied(),
      approved: $LL.scimEventApproved(),
      user_created: $LL.scimEventUserCreated(),
      user_added: $LL.scimEventUserAdded(),
      user_linked: $LL.scimEventUserLinked(),
      user_invited: $LL.scimEventUserInvited(),
      invite_revoked: $LL.scimEventInviteRevoked(),
      user_disabled: $LL.scimEventUserDisabled(),
      user_enabled: $LL.scimEventUserEnabled(),
      delete_scheduled: $LL.scimEventDeleteScheduled(),
      user_removed: $LL.scimEventUserRemoved(),
      held: $LL.scimEventHeld(),
      title_set: $LL.scimEventTitleSet(),
      department_set: $LL.scimEventDepartmentSet(),
      manager_set: $LL.scimEventManagerSet(),
      issue: $LL.scimEventIssue(),
    };
    return labels[event] ?? event;
  }

  // what a new primary lead may see of their report comes from the role they lead under
  function leadAccess(a: ScimAction) {
    const r = roles.find(r => r.id === a.roleId);
    if (!r) return '';
    const access = $LL.scimActionLeadRole({ role: r.name, access: accessLabel(r.reviewAccess) });
    return [access, r.canWriteReviews ? $LL.orgRoleWriteReviews() : '', a.givesRole ? $LL.scimActionGivesRole() : '']
      .filter(Boolean)
      .join(' · ');
  }

  function actionLabel(a: ScimAction) {
    switch (a.kind) {
      case 'create':
        return $LL.scimActionCreate();
      case 'add':
        return $LL.scimActionAdd();
      case 'link':
        return $LL.scimActionLink();
      case 'invite':
        return $LL.scimActionInvite();
      case 'revokeInvite':
        return $LL.scimActionRevokeInvite();
      case 'enable':
        return $LL.scimActionEnable();
      case 'disable':
        return $LL.scimActionDisable();
      case 'delete':
        return $LL.scimActionDelete();
      case 'title':
        return $LL.scimActionTitle({ title: a.to });
      case 'department':
        return a.from
          ? $LL.scimActionDepartmentMove({ from: a.fromName, to: a.toName })
          : $LL.scimActionDepartment({ name: a.toName });
      case 'manager':
        return a.from
          ? $LL.scimActionManagerReplace({ from: a.fromName, to: a.toName })
          : $LL.scimActionManager({ name: a.toName });
      default:
        return reasonLabel(a.reason, a.to);
    }
  }

  onMount(() => {
    load();
    get<OrganizationRole[]>(
      `${orgPrefix}/roles`,
      data => (roles = (data ?? []).filter(r => r.kind === 'reporting' && !r.departmentId)),
    );
  });
</script>

<section class="mt-8 space-y-6" aria-labelledby="org-scim-title" data-testid="org-scim-settings">
  <div>
    <h2 id="org-scim-title" class="flex items-center gap-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      <RefreshCw class="h-6 w-6" aria-hidden="true" />
      {$LL.scimTitle()}
    </h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.scimDescription()}</p>
  </div>

  {#if status}
    {#if !status.ready}
      <p class="text-sm text-amber-700 dark:text-amber-400" data-testid="org-scim-not-ready">{$LL.scimNotReady()}</p>
    {/if}

    {#if status.ready || config}
      <div>
        <label for="org-scim-url" class="block text-sm font-medium mb-1 dark:text-gray-300">{$LL.scimBaseUrl()}</label>
        <TextInput id="org-scim-url" data-testid="org-scim-url" readonly value={status.baseUrl} />
      </div>

      {#if token}
        <div role="status">
          <label for="org-scim-token" class="block text-sm font-medium mb-1 dark:text-gray-300">{$LL.scimToken()}</label>
          <TextInput id="org-scim-token" data-testid="org-scim-token" readonly value={token} />
          <p class="mt-1 text-sm text-amber-700 dark:text-amber-400">{$LL.scimTokenShownOnce()}</p>
        </div>
      {/if}

      {#if config}
        <p class="text-sm text-gray-600 dark:text-gray-400">
          {config.lastUsedDate
            ? $LL.scimLastUsed({ date: new Date(config.lastUsedDate).toLocaleString() })
            : $LL.scimNeverUsed()}
        </p>
      {/if}

      <div class="flex flex-wrap gap-2">
        <SolidButton
          onClick={() => (config ? (confirmRotate = true) : createToken())}
          disabled={busy || !status.ready}
          testid="org-scim-token-create"
        >
          {config ? $LL.scimTokenRotate() : $LL.scimTokenCreate()}
        </SolidButton>
        {#if config}
          <HollowButton onClick={() => (confirmOff = true)} color="red" testid="org-scim-off">
            {$LL.scimTurnOff()}
          </HollowButton>
        {/if}
      </div>
    {/if}

    {#if config}
      <div class="space-y-2">
        <label for="org-scim-role" class="block text-sm font-medium dark:text-gray-300">{$LL.scimReportingRole()}</label>
        <SelectInput id="org-scim-role" data-testid="org-scim-role" bind:value={reportingRoleId} onchange={saveRole}>
          <option value="">{$LL.scimReportingRoleNone()}</option>
          {#each roles as r (r.id)}
            <option value={r.id}>{r.name}</option>
          {/each}
        </SelectInput>
        <p class="text-xs text-gray-500 dark:text-gray-400">{$LL.scimReportingRoleHelp()}</p>
        {#if role}
          <dl
            class="text-sm grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 dark:text-gray-300"
            data-testid="org-scim-role-access"
          >
            <dt class="font-medium">{$LL.orgRoleReviewAccess()}</dt>
            <dd>{accessLabel(role.reviewAccess)}</dd>
            <dt class="font-medium">{$LL.orgRoleWriteReviews()}</dt>
            <dd>{role.canWriteReviews ? $LL.yes() : $LL.no()}</dd>
            <dt class="font-medium">{$LL.orgRoleRequestFeedback()}</dt>
            <dd>{role.canRequestFeedback ? $LL.yes() : $LL.no()}</dd>
          </dl>
          <p class="text-sm text-amber-700 dark:text-amber-400">{$LL.scimRoleAccessWarning()}</p>
        {/if}
      </div>

      {#if !config.appliedDate}
        <div class="space-y-3">
          <h3 class="text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.scimPreviewTitle()}</h3>
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.scimPreviewHelp()}</p>
          <HollowButton onClick={loadPreview} testid="org-scim-preview">{$LL.scimPreviewLoad()}</HollowButton>
          {#if preview}
            {#if preview.overLimit}
              <p class="text-sm text-amber-700 dark:text-amber-400" role="alert" data-testid="org-scim-over-limit">
                {$LL.scimOverLimit()}
              </p>
            {/if}
            {#if preview.unmatchedDepartments.length > 0}
              <p class="text-sm text-amber-700 dark:text-amber-400" data-testid="org-scim-unmatched">
                {$LL.scimUnmatched({ names: preview.unmatchedDepartments.join(', ') })}
              </p>
            {/if}
            {#if preview.actions.length === 0}
              <p class="text-sm dark:text-gray-300">{$LL.scimPreviewEmpty()}</p>
            {:else}
              <ul
                class="text-sm divide-y divide-gray-200 dark:divide-gray-700 dark:text-gray-300 max-h-96 overflow-y-auto"
                data-testid="org-scim-actions"
              >
                {#each preview.actions as action, i (i)}
                  <li class="py-2 flex flex-wrap gap-x-4">
                    <span class="font-medium break-all">{action.name}</span>
                    <span class="text-gray-500 dark:text-gray-400 break-all">{action.email}</span>
                    <span>{actionLabel(action)}</span>
                    {#if action.kind === 'manager'}
                      <span class="w-full text-amber-700 dark:text-amber-400">{leadAccess(action)}</span>
                    {/if}
                  </li>
                {/each}
              </ul>
            {/if}
            <SolidButton onClick={applySync} disabled={busy} testid="org-scim-apply">{$LL.scimApply()}</SolidButton>
          {/if}
        </div>
      {/if}

      {#if held.length > 0}
        <fieldset class="space-y-2" data-testid="org-scim-held">
          <legend class="text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.scimHeldTitle()}</legend>
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.scimHeldHelp()}</p>
          <ul class="text-sm space-y-1 dark:text-gray-300">
            {#each held as user (user.id)}
              <li>
                <label class="flex flex-wrap items-center gap-2">
                  <input type="checkbox" value={user.id} bind:group={approved} />
                  <span class="font-medium break-all">{user.name || user.userName}</span>
                  <span>{user.deleted ? $LL.scimActionDelete() : $LL.scimActionDisable()}</span>
                </label>
              </li>
            {/each}
          </ul>
          <div class="flex flex-wrap gap-2">
            <HollowButton onClick={() => (approved = held.map(u => u.id))} testid="org-scim-select-all">
              {$LL.scimSelectAll()}
            </HollowButton>
            <SolidButton onClick={approve} disabled={busy || approved.length === 0} testid="org-scim-approve">
              {$LL.scimApprove()}
            </SolidButton>
          </div>
        </fieldset>
      {/if}

      {#if issues.length > 0}
        <div class="space-y-2">
          <h3 class="text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.scimIssuesTitle()}</h3>
          <ul class="text-sm dark:text-gray-300" data-testid="org-scim-issues">
            {#each issues as user (user.id)}
              <li class="py-1 flex flex-wrap gap-x-4">
                <span class="font-medium break-all">{user.name || user.userName}</span>
                <span>{reasonLabel(user.issue)}</span>
              </li>
            {/each}
          </ul>
        </div>
      {/if}

      {#if log.length > 0}
        <div class="space-y-2">
          <h3 class="text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.scimLog()}</h3>
          <ul
            class="text-sm divide-y divide-gray-200 dark:divide-gray-700 dark:text-gray-300 max-h-96 overflow-y-auto"
            data-testid="org-scim-log"
          >
            {#each log as event (event.id)}
              <li class="py-2 flex flex-wrap gap-x-4">
                <time datetime={event.createdDate}>{new Date(event.createdDate).toLocaleString()}</time>
                <span class="font-medium">{eventLabel(event.event)}</span>
                {#if event.email}<span class="break-all">{event.email}</span>{/if}
                {#if event.actor}<span>{event.actor}</span>{/if}
              </li>
            {/each}
          </ul>
        </div>
      {/if}
    {/if}
  {/if}
</section>

{#if confirmRotate}
  <DeleteConfirmation
    toggleDelete={() => (confirmRotate = false)}
    handleDelete={createToken}
    confirmText={$LL.scimTokenRotateConfirm()}
    confirmBtnText={$LL.scimTokenRotate()}
  />
{/if}

{#if confirmOff}
  <DeleteConfirmation
    toggleDelete={() => (confirmOff = false)}
    handleDelete={turnOff}
    confirmText={$LL.scimTurnOffConfirm()}
    confirmBtnText={$LL.scimTurnOff()}
  />
{/if}
