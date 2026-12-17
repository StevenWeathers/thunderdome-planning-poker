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
  import type {
    OrganizationRole,
    OrganizationRoleKind,
    OrganizationRoleMerge,
    OrganizationRoleReviewAccess,
  } from '../../types/team';

  interface Props {
    role?: OrganizationRole | null;
    groups?: string[];
    /** review permissions are for organization admins to give */
    reviewsLocked?: boolean;
    /** an organization role may take over department roles of its name */
    canMerge?: boolean;
    apiPrefix: string;
    toggleClose?: () => void;
    handleSaved?: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    role = null,
    groups = [],
    reviewsLocked = false,
    canMerge = false,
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
  let merge = $state<OrganizationRoleMerge>();

  const heading = $derived(role ? $LL.orgRoleEdit() : $LL.orgRoleAdd());

  // a support role never reaches everyone below
  function onKindChange() {
    if (kind === 'support' && reviewAccess === 'all') {
      reviewAccess = 'direct';
    }
  }

  const body = () => ({ name, group, kind, canRequestFeedback, canWriteReviews, reviewAccess });

  function sendMerge(preview: boolean) {
    xfetch(`${apiPrefix}/roles/merge${preview ? '?preview=true' : ''}`, { method: 'POST', body: body() })
      .then(res => res.json())
      .then(result => {
        if (preview) {
          merge = result.data;
          return;
        }
        notifications.success($LL.orgRoleSaveSuccess());
        handleSaved();
      })
      .catch(async error => {
        const inUse = (await apiErrorCode(error)) === 'ORGANIZATION_ROLE_IN_USE';
        notifications.danger(inUse ? $LL.orgRoleMergeKind() : $LL.orgRoleSaveError());
      });
  }

  function onSubmit(event: Event) {
    event.preventDefault();

    xfetch(role ? `${apiPrefix}/roles/${role.id}` : `${apiPrefix}/roles`, {
      method: role ? 'PUT' : 'POST',
      body: body(),
    })
      .then(() => {
        notifications.success($LL.orgRoleSaveSuccess());
        handleSaved();
      })
      .catch(async error => {
        // apiclient rejects with [error, response]
        if (error?.[1]?.status === 409) {
          const code = await apiErrorCode(error);
          if (code === 'ORGANIZATION_ROLE_USED_BY_DEPARTMENT') {
            if (canMerge && !role) {
              sendMerge(true);
            } else {
              notifications.danger($LL.orgRoleUsedByDepartment());
            }
            return;
          }
          notifications.danger(code === 'ORGANIZATION_ROLE_IN_USE' ? $LL.orgRoleInUse() : $LL.orgRoleDuplicateError());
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
        oninput={() => (merge = undefined)}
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
      disabled={reviewsLocked}
    />

    <div>
      <label class={labelClasses} for="orgRoleReviewAccess">{$LL.orgRoleReviewAccess()}</label>
      <SelectInput
        bind:value={reviewAccess}
        id="orgRoleReviewAccess"
        name="orgRoleReviewAccess"
        disabled={reviewsLocked}
      >
        <option value="none">{$LL.orgRoleAccessNone()}</option>
        <option value="direct">{$LL.orgRoleAccessDirect()}</option>
        {#if kind !== 'support'}
          <option value="all">{$LL.orgRoleAccessAll()}</option>
        {/if}
      </SelectInput>
      {#if reviewsLocked}
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.orgRoleReviewsLocked()}</p>
      {/if}
    </div>

    {#if merge}
      <div class="space-y-2 rounded-lg border border-yellow-400 p-3 text-sm text-gray-700 dark:text-gray-300" role="alert">
        <p class="font-semibold">
          {$LL.orgRoleMergeSummary({ departments: merge.departments.join(', '), members: merge.members })}
        </p>
        {#if merge.gains.length > 0}
          <p>{$LL.orgRoleMergeGains()}</p>
          <ul class="max-h-32 list-disc overflow-y-auto ps-5">
            {#each merge.gains as gain, i (i)}
              <li data-testid="org-role-merge-gain">
                {gain.userName} ({gain.departmentName}):
                {[
                  gain.writeReviews ? $LL.orgRoleWriteReviews() : '',
                  gain.reviewAccess
                    ? `${$LL.orgRoleReviewAccess()}: ${gain.reviewAccess === 'all' ? $LL.orgRoleAccessAll() : $LL.orgRoleAccessDirect()}`
                    : '',
                ]
                  .filter(Boolean)
                  .join(', ')}
              </li>
            {/each}
          </ul>
        {:else}
          <p>{$LL.orgRoleMergeNoGains()}</p>
        {/if}
        <div class="text-right">
          <SolidButton onClick={() => sendMerge(false)} testid="org-role-merge">{$LL.orgRoleMerge()}</SolidButton>
        </div>
      </div>
    {/if}

    <div class="text-right">
      <SolidButton type="submit" disabled={name.trim() === ''} testid="org-role-save">
        {$LL.orgRoleSave()}
      </SolidButton>
    </div>
  </form>
</Modal>
