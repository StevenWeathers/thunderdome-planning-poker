<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { OrganizationRole } from '../../types/team';

  interface Props {
    role: OrganizationRole;
    roles: OrganizationRole[];
    toggleClose: () => void;
    handleDelete: (replacementRoleId: string) => void;
  }

  let { role, roles, toggleClose, handleDelete }: Props = $props();

  let replacementRoleId = $state('');
</script>

{#if role.memberCount === 0}
  <DeleteConfirmation
    toggleDelete={toggleClose}
    handleDelete={() => handleDelete('')}
    permanent={true}
    confirmText={$LL.orgRoleDeleteConfirm()}
    confirmBtnText={$LL.orgRoleDelete()}
  />
{:else}
  <Modal closeModal={toggleClose} ariaLabel={$LL.orgRoleDelete()}>
    <form
      class="space-y-4"
      onsubmit={event => {
        event.preventDefault();
        handleDelete(replacementRoleId);
      }}
    >
      <p class="font-semibold text-gray-800 dark:text-gray-100">{$LL.orgRoleDeleteConfirm()}</p>
      <p class="text-gray-700 dark:text-gray-300">{$LL.orgRoleHeldBy({ count: role.memberCount })}</p>
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="orgRoleReplacement">
          {$LL.orgRoleReplaceWith()}
        </label>
        <SelectInput bind:value={replacementRoleId} id="orgRoleReplacement" name="orgRoleReplacement">
          <option value="">{$LL.orgRoleNoReplacement()}</option>
          {#each roles.filter(r => r.id !== role.id) as other (other.id)}
            <option value={other.id}>{other.name}</option>
          {/each}
        </SelectInput>
      </div>
      <div class="text-right">
        <button
          type="submit"
          class="rounded-lg bg-red-600 px-3 py-2 text-sm font-medium text-white hover:bg-red-700 focus:outline-none focus:ring-4 focus:ring-red-300"
          data-testid="org-role-delete-confirm"
        >
          {$LL.orgRoleDelete()}
        </button>
      </div>
    </form>
  </Modal>
{/if}
