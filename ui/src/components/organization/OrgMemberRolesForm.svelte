<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationRole, OrganizationUserRole } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    member: { id: string; name: string; title?: string };
    held?: OrganizationUserRole[];
    /** changes only the department's own roles */
    departmentId?: string;
    toggleClose?: () => void;
    handleSaved?: () => void;
  }

  let {
    xfetch,
    notifications,
    apiPrefix,
    member,
    held = [],
    departmentId = '',
    toggleClose = () => {},
    handleSaved = () => {},
  }: Props = $props();

  let roles = $state<OrganizationRole[]>([]);
  let loaded = $state(false);
  let roleIds = $state<string[]>(untrack(() => held.map(r => r.roleId)));
  let primaryRoleId = $state(untrack(() => held.find(r => r.isPrimary)?.roleId ?? ''));
  let fillTitle = $state(false);
  let saving = $state(false);

  const selected = $derived(roles.filter(r => roleIds.includes(r.id)));
  // the first selected role is primary until another is chosen
  const primary = $derived(roleIds.includes(primaryRoleId) ? primaryRoleId : (selected[0]?.id ?? ''));
  // department roles are listed under the name of their department
  const groupOf = (role: OrganizationRole) => role.departmentName || role.group;
  const groups = $derived([...new Set(roles.map(groupOf))]);

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(`${apiPrefix}/users/${member.id}/roles`, {
      method: 'PUT',
      body: departmentId
        ? { roleIds: selected.map(r => r.id) }
        : { roleIds, primaryRoleId: primary, fillTitle: fillTitle && primary !== '' },
    })
      .then(() => {
        notifications.success($LL.orgMemberRolesSaveSuccess());
        handleSaved();
      })
      .catch(() => {
        notifications.danger($LL.orgMemberRolesSaveError());
      })
      .finally(() => {
        saving = false;
      });
  }

  onMount(() => {
    xfetch(`${apiPrefix}/roles${departmentId ? '' : `?userId=${member.id}`}`)
      .then(res => res.json())
      .then(result => {
        roles = departmentId
          ? result.data.filter((r: OrganizationRole) => r.departmentId === departmentId)
          : result.data;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.orgRolesGetError());
      });
  });
</script>

<Modal closeModal={toggleClose} ariaLabel="{$LL.orgRoles()}: {member.name}">
  <form onsubmit={onSubmit} name="orgMemberRolesForm" class="space-y-4">
    <div>
      <h3 class="text-lg font-bold text-gray-800 dark:text-gray-100">{member.name}</h3>
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.orgMemberRolesHelp()}</p>
    </div>

    <div class="max-h-72 space-y-3 overflow-y-auto">
      {#each groups as group (group)}
        <fieldset>
          {#if group}
            <legend class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{group}</legend>
          {/if}
          {#each roles.filter(r => groupOf(r) === group) as role (role.id)}
            <label class="flex cursor-pointer items-center gap-2 py-0.5 text-gray-700 dark:text-gray-300">
              <input type="checkbox" value={role.id} bind:group={roleIds} class="rounded border-indigo-400" />
              {role.name}
            </label>
          {/each}
        </fieldset>
      {/each}
    </div>

    {#if selected.length > 0 && !departmentId}
      <fieldset>
        <legend class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.orgMemberRolePrimary()}</legend>
        {#each selected as role (role.id)}
          <label class="me-4 inline-flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
            <input
              type="radio"
              name="orgPrimaryRole"
              value={role.id}
              checked={primary === role.id}
              onchange={() => (primaryRoleId = role.id)}
            />
            {role.name}
          </label>
        {/each}
      </fieldset>

      {#if !member.title}
        <label class="flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
          <input type="checkbox" bind:checked={fillTitle} class="rounded border-indigo-400" />
          {$LL.orgMemberRoleFillTitle()}
        </label>
      {/if}
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={!loaded || saving} testid="org-member-roles-save">
        {$LL.orgMemberRolesSave()}
      </SolidButton>
    </div>
  </form>
</Modal>
