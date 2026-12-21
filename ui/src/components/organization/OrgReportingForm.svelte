<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationRole, OrganizationUserRole } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    members: { id: string; name: string; disabled?: boolean }[];
    memberRoles: OrganizationUserRole[];
    roles: OrganizationRole[];
    userIds: string[];
    toggleClose?: () => void;
    handleSaved?: () => void;
  }

  let {
    xfetch,
    notifications,
    apiPrefix,
    members,
    memberRoles,
    roles,
    userIds,
    toggleClose = () => {},
    handleSaved = () => {},
  }: Props = $props();

  const selectClasses =
    'w-full rounded-lg border border-gray-300 px-3 py-2 dark:border-gray-600 dark:bg-gray-700 dark:text-white';

  let leadId = $state('');
  let chosenRoleId = $state('');
  let primary = $state(true);
  let saving = $state(false);

  // people are led by those who hold a role, never by themselves
  const leads = $derived(members.filter(m => !m.disabled && !userIds.includes(m.id) && memberRoles.some(r => r.userId === m.id)),
  );
  const leadRoles = $derived(memberRoles.filter(r => r.userId === leadId));
  const roleId = $derived(
    leadRoles.some(r => r.roleId === chosenRoleId) ? chosenRoleId : (leadRoles[0]?.roleId ?? ''),
  );
  const reporting = $derived(roles.find(r => r.id === roleId)?.kind !== 'support');

  function errorText(code: string) {
    if (code === 'ORGANIZATION_REPORTING_LOOP') return $LL.orgReportingLoopError();
    if (code === 'ORGANIZATION_REPORTING_EXISTS') return $LL.orgReportingExistsError();
    if (code === 'SCIM_MANAGED_FIELD') return $LL.scimManagedField();
    return $LL.orgReportingSaveError();
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(`${apiPrefix}/reporting-links`, {
      body: { userIds, leadId, roleId, primary: reporting && primary },
    })
      .then(() => {
        notifications.success($LL.orgReportingSaveSuccess());
        handleSaved();
      })
      .catch(async error => {
        notifications.danger(errorText(await apiErrorCode(error)));
      })
      .finally(() => {
        saving = false;
      });
  }
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.orgReportingSetLead()}>
  <form onsubmit={onSubmit} name="orgReportingForm" class="space-y-4">
    <div>
      <h3 class="text-lg font-bold text-gray-800 dark:text-gray-100">{$LL.orgReportingSetLead()}</h3>
      <p class="text-sm text-gray-500 dark:text-gray-400">
        {members
          .filter(m => userIds.includes(m.id))
          .map(m => m.name)
          .join(', ')}
      </p>
    </div>

    {#if leads.length === 0}
      <p class="text-gray-700 dark:text-gray-300">{$LL.orgReportingNoLeads()}</p>
    {:else}
      <label class="block font-bold text-gray-700 dark:text-gray-400">
        {$LL.orgReportingLead()}
        <select bind:value={leadId} class="{selectClasses} mt-2 font-normal" required>
          <option value="" disabled>{$LL.orgReportingChooseLead()}</option>
          {#each leads as lead (lead.id)}
            <option value={lead.id}>{lead.name}</option>
          {/each}
        </select>
      </label>

      {#if leadId}
        <label class="block font-bold text-gray-700 dark:text-gray-400">
          {$LL.orgReportingUnderRole()}
          <select
            value={roleId}
            onchange={event => (chosenRoleId = event.currentTarget.value)}
            class="{selectClasses} mt-2 font-normal"
          >
            {#each leadRoles as held (held.roleId)}
              <option value={held.roleId}>{held.name}</option>
            {/each}
          </select>
        </label>

        {#if reporting}
          <label class="flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
            <input type="checkbox" bind:checked={primary} class="rounded border-indigo-400" />
            {$LL.orgReportingMakePrimary()}
          </label>
        {:else}
          <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.orgReportingSupportHelp()}</p>
        {/if}
      {/if}

      <div class="text-right">
        <SolidButton type="submit" disabled={!leadId || saving} testid="org-reporting-save">
          {$LL.save()}
        </SolidButton>
      </div>
    {/if}
  </form>
</Modal>
