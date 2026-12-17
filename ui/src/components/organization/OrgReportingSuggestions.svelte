<script lang="ts">
  import { onMount } from 'svelte';
  import { SvelteSet } from 'svelte/reactivity';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationReportingSuggestion, OrganizationRole, OrganizationUserRole } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    memberRoles: OrganizationUserRole[];
    roles: OrganizationRole[];
    toggleClose?: () => void;
    handleSaved?: () => void;
  }

  let {
    xfetch,
    notifications,
    apiPrefix,
    memberRoles,
    roles,
    toggleClose = () => {},
    handleSaved = () => {},
  }: Props = $props();

  // the most members given a lead at once
  const maxBatch = 200;

  let suggestions = $state<OrganizationReportingSuggestion[]>();
  let chosenRoles = $state<Record<string, string>>({});
  let saving = $state(false);
  const skipped = new SvelteSet<string>();

  const leads = $derived(
    [...new Map((suggestions ?? []).map(s => [s.leadId, s.leadName])).entries()].map(([id, name]) => ({
      id,
      name,
      members: (suggestions ?? []).filter(s => s.leadId === id),
    })),
  );

  const reportingRoles = $derived(roles.filter(r => r.kind === 'reporting' && !r.departmentId));

  // a lead is offered the reporting roles they hold, or any of them to be given one
  function roleChoices(leadId: string) {
    const held = reportingRoles.filter(r => memberRoles.some(m => m.userId === leadId && m.roleId === r.id));
    return held.length > 0 ? held : reportingRoles;
  }

  const roleFor = (leadId: string) => chosenRoles[leadId] ?? roleChoices(leadId)[0]?.id ?? '';
  const holds = (leadId: string, roleId: string) => memberRoles.some(m => m.userId === leadId && m.roleId === roleId);
  const key = (s: OrganizationReportingSuggestion) => `${s.leadId}/${s.userId}`;

  function load() {
    xfetch(`${apiPrefix}/reporting-links/suggestions`)
      .then(res => res.json())
      .then(result => (suggestions = result.data))
      .catch(() => notifications.danger($LL.orgReportingGetError()));
  }

  async function accept(leadId: string, userIds: string[]) {
    const roleId = roleFor(leadId);
    saving = true;

    try {
      if (!holds(leadId, roleId)) {
        const held = memberRoles.filter(m => m.userId === leadId);
        await xfetch(`${apiPrefix}/users/${leadId}/roles`, {
          method: 'PUT',
          body: {
            roleIds: [...held.map(m => m.roleId), roleId],
            primaryRoleId: held.find(m => m.isPrimary)?.roleId ?? roleId,
          },
        });
      }
      await xfetch(`${apiPrefix}/reporting-links`, {
        body: { userIds: userIds.slice(0, maxBatch), leadId, roleId, primary: false },
      });
      notifications.success($LL.orgReportingSaveSuccess());
      handleSaved();
      load();
    } catch (error) {
      const code = await apiErrorCode(error);
      notifications.danger(
        code === 'ORGANIZATION_REPORTING_LOOP' ? $LL.orgReportingLoopError() : $LL.orgReportingSaveError(),
      );
    } finally {
      saving = false;
    }
  }

  onMount(load);
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.orgSuggestionsTitle()}>
  <div class="space-y-4" data-testid="org-reporting-suggestions">
    <div>
      <h3 class="text-lg font-bold text-gray-800 dark:text-gray-100">{$LL.orgSuggestionsTitle()}</h3>
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.orgSuggestionsHelp()}</p>
    </div>

    {#if suggestions && leads.length === 0}
      <p class="text-gray-700 dark:text-gray-300">{$LL.orgSuggestionsNone()}</p>
    {/if}

    <div class="max-h-96 space-y-4 overflow-y-auto">
      {#each leads as lead (lead.id)}
        {@const chosen = lead.members.filter(s => !skipped.has(key(s))).map(s => s.userId)}
        <fieldset class="rounded-lg border border-gray-200 p-3 dark:border-gray-700">
          <legend class="px-1 font-semibold text-gray-800 dark:text-gray-100">{lead.name}</legend>
          {#each lead.members as suggestion (suggestion.userId)}
            <label class="flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
              <input
                type="checkbox"
                checked={!skipped.has(key(suggestion))}
                onchange={() =>
                  skipped.has(key(suggestion)) ? skipped.delete(key(suggestion)) : skipped.add(key(suggestion))}
                class="rounded border-indigo-400"
              />
              {suggestion.userName}
              <span class="text-gray-500 dark:text-gray-400">({suggestion.teamName})</span>
            </label>
          {/each}
          <div class="mt-2 flex flex-wrap items-center justify-between gap-2">
            <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
              {$LL.orgReportingUnderRole()}
              <select
                value={roleFor(lead.id)}
                onchange={event => (chosenRoles[lead.id] = event.currentTarget.value)}
                class="rounded-lg border border-gray-300 py-1 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
              >
                {#each roleChoices(lead.id) as role (role.id)}
                  <option value={role.id}>{role.name}</option>
                {/each}
              </select>
            </label>
            <SolidButton
              onClick={() => accept(lead.id, chosen)}
              disabled={saving || chosen.length === 0 || !roleFor(lead.id)}
              testid="org-suggestion-accept"
            >
              {$LL.orgSuggestionsAccept()}
            </SolidButton>
          </div>
          {#if roleFor(lead.id) && !holds(lead.id, roleFor(lead.id))}
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{$LL.orgSuggestionsGivesRole()}</p>
          {/if}
        </fieldset>
      {/each}
    </div>
  </div>
</Modal>
