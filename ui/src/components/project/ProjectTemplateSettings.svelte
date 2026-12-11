<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectTemplate } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the organization, department or team whose templates are looked after */
    apiPrefix: string;
    isEntityAdmin?: boolean;
    /** false without a subscription, which can still look after its templates but not rename them */
    canRename?: boolean;
  }

  let { xfetch, notifications, apiPrefix, isEntityAdmin = false, canRename = true }: Props = $props();

  let templates = $state<ProjectTemplate[]>([]);
  let loaded = $state(false);
  let renaming = $state<ProjectTemplate | undefined>();
  let newName = $state('');
  let removing = $state<ProjectTemplate | undefined>();

  const url = $derived(`${apiPrefix}/project-templates`);

  function load() {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        templates = Array.isArray(result.data) ? result.data : [];
        loaded = true;
      })
      .catch(() => notifications.danger($LL.projectTemplateLoadError()));
  }

  function startRename(template: ProjectTemplate) {
    renaming = template;
    newName = template.name;
  }

  function rename(event: Event) {
    event.preventDefault();
    const template = renaming;
    if (!template) {
      return;
    }

    xfetch(`${url}/${template.id}`, { method: 'PUT', body: { name: newName } })
      .then(() => {
        renaming = undefined;
        notifications.success($LL.projectTemplateRenamed());
        load();
      })
      .catch(error => {
        notifications.danger(
          error?.[1]?.status === 409 ? $LL.projectTemplateNameExists() : $LL.projectTemplateRenameError(),
        );
      });
  }

  function remove() {
    const template = removing;
    removing = undefined;
    if (!template) {
      return;
    }

    xfetch(`${url}/${template.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.projectTemplateDeleted());
        load();
      })
      .catch(() => notifications.danger($LL.projectTemplateDeleteError()));
  }

  onMount(load);
</script>

<div data-testid="project-templates">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectTemplatesTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectTemplatesScopeHint()}</p>

  {#if loaded}
    {#if templates.length === 0}
      <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.projectTemplatesNone()}</p>
    {/if}

    <ul class="mb-4 divide-y divide-gray-200 dark:divide-gray-700">
      {#each templates as template (template.id)}
        <li class="flex flex-wrap items-center justify-between gap-3 py-3" data-testid="project-template-row">
          <div class="min-w-0">
            <div class="font-semibold dark:text-white" data-testid="project-template-name">{template.name}</div>
            <div class="text-sm text-gray-600 dark:text-gray-400">
              {$LL.projectTemplateItems({ count: template.itemCount })}
              {#if template.inherited}
                · <span data-testid="project-template-inherited">{$LL.projectTemplateInherited()}</span>
              {/if}
            </div>
          </div>
          {#if isEntityAdmin && !template.inherited}
            <div class="flex gap-2">
              {#if canRename}
                <HollowButton onClick={() => startRename(template)} testid="project-template-rename">
                  {$LL.projectTemplateRename()}
                </HollowButton>
              {/if}
              <HollowButton color="red" onClick={() => (removing = template)} testid="project-template-delete">
                {$LL.delete()}
              </HollowButton>
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>

{#if renaming}
  <Modal closeModal={() => (renaming = undefined)} ariaLabel={$LL.projectTemplateRename()}>
    <form onsubmit={rename} name="renameProjectTemplate">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="projectTemplateName">
        {$LL.name()}
      </label>
      <TextInput bind:value={newName} id="projectTemplateName" name="projectTemplateName" required maxlength="60" />
      <div class="mt-4 text-right">
        <SolidButton type="submit" disabled={newName.trim() === ''}>{$LL.save()}</SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if removing}
  <DeleteConfirmation
    toggleDelete={() => (removing = undefined)}
    handleDelete={remove}
    confirmText={$LL.projectTemplateDeleteConfirm({ name: removing.name })}
    confirmBtnText={$LL.delete()}
  />
{/if}
