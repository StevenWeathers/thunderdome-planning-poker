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
  import LL from '../../i18n/i18n-svelte';

  import { validateUserIsAdmin } from '../../validationUtils';
  import { user } from '../../stores';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { StoryboardTemplate } from '../../types/storyboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    isEntityAdmin?: boolean;
    apiPrefix?: string;
  }

  let { xfetch, notifications, isEntityAdmin = false, apiPrefix = '/api' }: Props = $props();

  let templates = $state<StoryboardTemplate[]>([]);
  let removeTemplateId = $state<string | null>(null);

  const canManage = $derived(validateUserIsAdmin($user) || isEntityAdmin);

  const summary = (template: StoryboardTemplate) =>
    $LL.storyboardTemplateSummary({
      goals: template.data.goals.length,
      columns: template.data.goals.reduce((count, goal) => count + goal.columns.length, 0),
      personas: template.data.personas.length,
    });

  function getTemplates() {
    xfetch(`${apiPrefix}/storyboard-templates`)
      .then(res => res.json())
      .then(result => {
        templates = result.data;
      })
      .catch(() => {
        notifications.danger($LL.storyboardTemplatesError());
      });
  }

  function handleRemove() {
    xfetch(`${apiPrefix}/storyboard-templates/${removeTemplateId}`, { method: 'DELETE' })
      .then(() => {
        removeTemplateId = null;
        notifications.success($LL.storyboardTemplateRemoved());
        getTemplates();
      })
      .catch(() => {
        notifications.danger($LL.storyboardTemplateRemoveFailed());
      });
  }

  onMount(getTemplates);
</script>

<div class="w-full">
  <TableContainer>
    <TableNav title={$LL.storyboardTemplates()} createBtnEnabled={false} />
    <p class="px-4 pb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.storyboardTemplatesHelp()}</p>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.name()}</HeadCol>
          <HeadCol>{$LL.storyboardTemplateDescription()}</HeadCol>
          <HeadCol>{$LL.storyboardTemplateContents()}</HeadCol>
          <HeadCol type="action"><span class="sr-only">{$LL.actions()}</span></HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each templates as template, i (template.id)}
            <TableRow itemIndex={i}>
              <RowCol>
                <div class="font-medium text-gray-900 dark:text-gray-200" data-testid="storyboard-template-name">
                  {template.name}
                </div>
              </RowCol>
              <RowCol>{template.description}</RowCol>
              <RowCol>{summary(template)}</RowCol>
              <RowCol type="action">
                {#if canManage}
                  <CrudActions editBtnEnabled={false} deleteBtnClickHandler={() => (removeTemplateId = template.id)} />
                {/if}
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
  </TableContainer>

  {#if removeTemplateId}
    <DeleteConfirmation
      toggleDelete={() => (removeTemplateId = null)}
      handleDelete={handleRemove}
      permanent={true}
      confirmText={$LL.storyboardTemplateRemoveConfirm()}
      confirmBtnText={$LL.storyboardTemplateRemove()}
    />
  {/if}
</div>
