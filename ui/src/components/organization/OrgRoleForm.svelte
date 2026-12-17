<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationRole, OrganizationRoleKind, OrganizationRoleReviewAccess } from '../../types/team';

  interface Props {
    role?: OrganizationRole | null;
    groups?: string[];
    apiPrefix: string;
    toggleClose?: () => void;
    handleSaved?: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    role = null,
    groups = [],
    apiPrefix,
    toggleClose = () => {},
    handleSaved = () => {},
    xfetch,
    notifications,
  }: Props = $props();

  let name = $state(untrack(() => role?.name ?? ''));
  let group = $state(untrack(() => role?.group ?? ''));
  let kind = $state<OrganizationRoleKind>(untrack(() => role?.kind ?? 'reporting'));
  let canRequestFeedback = $state(untrack(() => role?.canRequestFeedback ?? false));
  let canWriteReviews = $state(untrack(() => role?.canWriteReviews ?? false));
  let reviewAccess = $state<OrganizationRoleReviewAccess>(untrack(() => role?.reviewAccess ?? 'none'));
  let focusInput: any;

  const heading = $derived(role ? $LL.orgRoleEdit() : $LL.orgRoleAdd());

  // a support role never reaches everyone below
  function onKindChange() {
    if (kind === 'support' && reviewAccess === 'all') {
      reviewAccess = 'direct';
    }
  }

  function onSubmit(event: Event) {
    event.preventDefault();

    xfetch(role ? `${apiPrefix}/roles/${role.id}` : `${apiPrefix}/roles`, {
      method: role ? 'PUT' : 'POST',
      body: { name, group, kind, canRequestFeedback, canWriteReviews, reviewAccess },
    })
      .then(() => {
        notifications.success($LL.orgRoleSaveSuccess());
        handleSaved();
      })
      .catch(async error => {
        // apiclient rejects with [error, response]
        if (error?.[1]?.status === 409) {
          const inUse = (await apiErrorCode(error)) === 'ORGANIZATION_ROLE_IN_USE';
          notifications.danger(inUse ? $LL.orgRoleInUse() : $LL.orgRoleDuplicateError());
        } else {
          notifications.danger($LL.orgRoleSaveError());
        }
      });
  }

  onMount(() => {
    focusInput?.focus();
  });

  const labelClasses = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

<Modal closeModal={toggleClose} ariaLabel={heading}>
  <form onsubmit={onSubmit} name="orgRoleForm" class="space-y-4">
    <div>
      <label class={labelClasses} for="orgRoleName">{$LL.orgRoleName()}</label>
      <TextInput
        bind:value={name}
        bind:this={focusInput}
        id="orgRoleName"
        name="orgRoleName"
        maxlength={128}
        autocomplete="off"
        required
      />
    </div>

    <div>
      <label class={labelClasses} for="orgRoleGroup">{$LL.orgRoleGroup()}</label>
      <TextInput
        bind:value={group}
        id="orgRoleGroup"
        name="orgRoleGroup"
        maxlength={64}
        list="orgRoleGroups"
        autocomplete="off"
      />
      <datalist id="orgRoleGroups">
        {#each groups as option}
          <option value={option}></option>
        {/each}
      </datalist>
    </div>

    <div>
      <label class={labelClasses} for="orgRoleKind">{$LL.orgRoleKind()}</label>
      <SelectInput bind:value={kind} id="orgRoleKind" name="orgRoleKind" onchange={onKindChange}>
        <option value="reporting">{$LL.orgRoleKindReporting()}</option>
        <option value="support">{$LL.orgRoleKindSupport()}</option>
      </SelectInput>
    </div>

    <Checkbox
      bind:checked={canRequestFeedback}
      id="orgRoleRequestFeedback"
      name="orgRoleRequestFeedback"
      label={$LL.orgRoleRequestFeedback()}
    />
    <Checkbox
      bind:checked={canWriteReviews}
      id="orgRoleWriteReviews"
      name="orgRoleWriteReviews"
      label={$LL.orgRoleWriteReviews()}
    />

    <div>
      <label class={labelClasses} for="orgRoleReviewAccess">{$LL.orgRoleReviewAccess()}</label>
      <SelectInput bind:value={reviewAccess} id="orgRoleReviewAccess" name="orgRoleReviewAccess">
        <option value="none">{$LL.orgRoleAccessNone()}</option>
        <option value="direct">{$LL.orgRoleAccessDirect()}</option>
        {#if kind !== 'support'}
          <option value="all">{$LL.orgRoleAccessAll()}</option>
        {/if}
      </SelectInput>
    </div>

    <div class="text-right">
      <SolidButton type="submit" disabled={name.trim() === ''} testid="org-role-save">
        {$LL.orgRoleSave()}
      </SolidButton>
    </div>
  </form>
</Modal>
