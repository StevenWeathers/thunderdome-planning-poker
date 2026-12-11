<script lang="ts">
  import { onMount } from 'svelte';
  import Table from '../table/Table.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import CrudActions from '../table/CrudActions.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import CustomFieldForm from './CustomFieldForm.svelte';
  import { customFieldTypeName } from './customFields';
  import LL from '../../i18n/i18n-svelte';
  import { validateUserIsAdmin } from '../../validationUtils';
  import { user } from '../../stores';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { CustomField } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    isEntityAdmin?: boolean;
    /** the API prefix of the organization or team that defines the fields */
    apiPrefix: string;
    /** the fields are those of a team outside an organization, not of an organization */
    forTeam?: boolean;
  }

  let { xfetch, notifications, isEntityAdmin = false, apiPrefix, forTeam = false }: Props = $props();

  let fields = $state<CustomField[]>([]);
  let form = $state<{ field: CustomField | null } | null>(null);
  let removal = $state<CustomField | null>(null);

  const canManage = $derived(validateUserIsAdmin($user) || isEntityAdmin);
  // new fields go after the others
  const nextOrder = $derived(Math.max(0, ...fields.map(field => field.sortOrder)) + 10);

  function getFields() {
    xfetch(`${apiPrefix}/custom-fields`)
      .then(res => res.json())
      .then(result => {
        fields = result.data;
      })
      .catch(() => {
        notifications.danger($LL.customFieldsError());
      });
  }

  function handleSaved() {
    form = null;
    getFields();
  }

  function handleRemove() {
    if (!removal) {
      return;
    }
    const { id } = removal;
    removal = null;

    xfetch(`${apiPrefix}/custom-fields/${id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.customFieldRemoved());
        getFields();
      })
      .catch(() => {
        notifications.danger($LL.customFieldRemoveError());
      });
  }

  onMount(getFields);
</script>

<div class="w-full" data-testid="custom-field-settings">
  <TableContainer>
    <TableNav
      title={$LL.customFields()}
      createBtnEnabled={canManage}
      createBtnText={$LL.customFieldCreate()}
      createButtonHandler={() => (form = { field: null })}
      createBtnTestId="custom-field-create"
    />
    <p class="px-6 pb-3 text-sm text-gray-500 dark:text-gray-400">{forTeam ? $LL.customFieldsIntroTeam() : $LL.customFieldsIntro()}</p>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.name()}</HeadCol>
          <HeadCol>{$LL.type()}</HeadCol>
          <HeadCol type="action"><span class="sr-only">{$LL.actions()}</span></HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each fields as field, i (field.id)}
            <TableRow itemIndex={i}>
              <RowCol>
                <div class="font-medium text-gray-900 dark:text-gray-200" data-testid="custom-field-name">
                  {field.name}
                </div>
                {#if field.type === 'select'}
                  <div class="text-sm text-gray-500 dark:text-gray-400">{field.options.join(', ')}</div>
                {/if}
              </RowCol>
              <RowCol>{customFieldTypeName(field.type, $LL)}</RowCol>
              <RowCol type="action">
                {#if canManage}
                  <CrudActions
                    editBtnClickHandler={() => (form = { field })}
                    editBtnTestId="custom-field-edit"
                    deleteBtnClickHandler={() => (removal = field)}
                    deleteBtnTestId="custom-field-delete"
                  />
                {/if}
              </RowCol>
            </TableRow>
          {:else}
            <TableRow itemIndex={0}>
              <RowCol colspan={3}>{$LL.customFieldsEmpty()}</RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
  </TableContainer>

  {#if form}
    <CustomFieldForm
      field={form.field}
      {nextOrder}
      {apiPrefix}
      toggleClose={() => (form = null)}
      {handleSaved}
      {xfetch}
      {notifications}
    />
  {/if}

  {#if removal}
    <DeleteConfirmation
      toggleDelete={() => (removal = null)}
      handleDelete={handleRemove}
      confirmText={$LL.customFieldRemoveConfirm({ name: removal.name })}
      confirmBtnText={$LL.remove()}
    />
  {/if}
</div>
