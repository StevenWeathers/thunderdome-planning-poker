<script lang="ts">
  import { onMount } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import ItemTemplateForm from './ItemTemplateForm.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemLookup, ItemTemplate } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** false for a project without a subscription, which can look after its templates but not add or change them */
    paid?: boolean;
  }

  let { xfetch, notifications, projectId, paid = true }: Props = $props();

  let templates = $state<ItemTemplate[]>([]);
  let types = $state<ItemLookup[]>([]);
  let priorities = $state<ItemLookup[]>([]);
  let loaded = $state(false);
  let adding = $state(false);
  let editing = $state<ItemTemplate | undefined>();
  let removing = $state<ItemTemplate | undefined>();

  const url = $derived(`/api/projects/${projectId}/item-templates`);

  function load() {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        templates = Array.isArray(result.data) ? result.data : [];
        loaded = true;
      })
      .catch(() => notifications.danger($LL.itemTemplateLoadError()));
  }

  function saved() {
    adding = false;
    editing = undefined;
    load();
  }

  function remove() {
    const template = removing;
    removing = undefined;
    if (!template) {
      return;
    }

    xfetch(`${url}/${template.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.itemTemplateDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.itemTemplateDeleteError()));
  }

  onMount(() => {
    load();
    xfetch(`/api/projects/${projectId}/item-options`)
      .then(res => res.json())
      .then(options => {
        types = options.data?.types ?? [];
        priorities = options.data?.priorities ?? [];
      })
      .catch(() => {
        // the form offers none to choose from
      });
  });
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="item-templates">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.itemTemplatesTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.itemTemplatesDescription()}</p>

  {#if !paid}
    <FeatureSubscribeBanner salesPitch={$LL.itemTemplatesSubscribe()} />
  {/if}

  {#if loaded}
    {#if templates.length === 0}
      <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.itemTemplatesNone()}</p>
    {/if}

    <ul class="mb-4 divide-y divide-gray-200 dark:divide-gray-700">
      {#each templates as template (template.id)}
        <li class="flex flex-wrap items-center justify-between gap-3 py-3" data-testid="item-template-row">
          <div class="min-w-0">
            <div class="font-semibold dark:text-white" data-testid="item-template-name">{template.name}</div>
            {#if template.isForm}
              <div class="text-sm text-gray-600 dark:text-gray-400" data-testid="item-template-form-badge">
                {$LL.itemTemplateFormBadge()} ·
                <a
                  class="font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href="{appRoutes.projects}/{projectId}/forms/{template.id}"
                  data-testid="item-template-form-link">{$LL.itemFormOpen()}</a
                >
              </div>
            {/if}
            {#if template.checklist?.length}
              <div class="text-sm text-gray-600 dark:text-gray-400">
                {$LL.workItemTemplateChecklist({ count: template.checklist.length })}
              </div>
            {/if}
            {#if template.acceptanceCriteria?.length}
              <div class="text-sm text-gray-600 dark:text-gray-400">
                {$LL.workItemTemplateAcceptance({ count: template.acceptanceCriteria.length })}
              </div>
            {/if}
            {#if template.subItems.length}
              <div class="text-sm text-gray-600 dark:text-gray-400">
                {$LL.workItemTemplateSubItems({ count: template.subItems.length })}
              </div>
            {/if}
          </div>
          <div class="flex gap-2">
            {#if paid}
              <HollowButton onClick={() => (editing = template)} testid="item-template-edit">{$LL.edit()}</HollowButton>
            {/if}
            <HollowButton color="red" onClick={() => (removing = template)} testid="item-template-delete">
              {$LL.delete()}
            </HollowButton>
          </div>
        </li>
      {/each}
    </ul>

    {#if paid}
      <SolidButton onClick={() => (adding = true)} testid="item-template-add">{$LL.itemTemplateAdd()}</SolidButton>
    {/if}
  {/if}
</div>

{#if adding || editing}
  <ItemTemplateForm
    {xfetch}
    {notifications}
    {projectId}
    template={editing}
    {types}
    {priorities}
    onSaved={saved}
    onClose={() => {
      adding = false;
      editing = undefined;
    }}
  />
{/if}

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = undefined)}
    handleDelete={remove}
    confirmText={$LL.itemTemplateDeleteConfirm({ name: removing.name })}
    confirmBtnText={$LL.delete()}
  />
{/if}
