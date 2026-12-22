<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from './projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectTemplate } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** the organization, department or team that owns the project, which keeps its templates */
    ownerPrefix: string;
    /** false for a project without a subscription, which can't save templates */
    paid?: boolean;
  }

  /** how many sample work items a template holds, as the server limits them */
  const MAX_ITEMS = 100;

  let { xfetch, notifications, projectId, ownerPrefix, paid = true }: Props = $props();

  type Pick = { id: string; itemKey: string; title: string };
  /** what is being saved: a new template, or one of the owner's replaced */
  type Target = { name: string } | { template: ProjectTemplate };

  let templates = $state<ProjectTemplate[]>([]);
  let name = $state('');
  let saving = $state(false);
  // set while the person chooses which work items to keep, for a project with more than a template holds
  let choosing = $state<Target | undefined>();
  let items = $state<Pick[]>([]);
  let kept = $state<string[]>([]);

  const url = $derived(`/api/projects/${projectId}/project-templates`);

  function load() {
    xfetch(`${ownerPrefix}/project-templates`)
      .then(res => res.json())
      .then(result => {
        templates = (Array.isArray(result.data) ? result.data : []).filter((t: ProjectTemplate) => !t.inherited);
      })
      .catch(() => notifications.danger($LL.projectTemplateLoadError()));
  }

  async function save(target: Target, itemIds?: string[]) {
    saving = true;
    const replacing = 'template' in target;
    try {
      await xfetch(replacing ? `${url}/${target.template.id}` : url, {
        method: replacing ? 'PUT' : 'POST',
        body: { ...(replacing ? {} : { name: target.name }), ...(itemIds ? { itemIds } : {}) },
      });
      notifications.success(replacing ? $LL.projectTemplateReplaced() : $LL.projectTemplateSaved());
      choosing = undefined;
      name = '';
      load();
    } catch (error) {
      const code = await apiErrorCode(error);
      if (code === 'PROJECT_TEMPLATE_TOO_MANY_ITEMS') {
        await chooseItems(target);
      } else if (code === 'PROJECT_TEMPLATE_EXISTS') {
        notifications.danger($LL.projectTemplateNameExists());
      } else if (code === 'ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED') {
        notifications.danger($LL.projectTemplateSubscribe());
      } else {
        notifications.danger($LL.projectTemplateSaveError());
      }
    } finally {
      saving = false;
    }
  }

  async function chooseItems(target: Target) {
    try {
      const result = await (await xfetch(`/api/projects/${projectId}/items?limit=1000`)).json();
      items = Array.isArray(result.data) ? result.data : [];
      kept = [];
      choosing = target;
    } catch {
      notifications.danger($LL.projectTemplateSaveError());
    }
  }

  function toggle(id: string, on: boolean) {
    kept = on ? [...kept, id] : kept.filter(other => other !== id);
  }

  function submit(event: Event) {
    event.preventDefault();
    save({ name: name.trim() });
  }

  onMount(load);
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="project-template-save">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectTemplateSaveTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$PL.projectTemplateSaveHint()}</p>

  {#if paid}
    <form onsubmit={submit} class="mb-4 flex flex-wrap items-end gap-3" name="saveProjectTemplate">
      <div class="grow">
        <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="saveTemplateName">
          {$LL.projectTemplateName()}
        </label>
        <TextInput bind:value={name} id="saveTemplateName" name="saveTemplateName" required maxlength="60" />
      </div>
      <SolidButton type="submit" disabled={name.trim() === '' || saving} testid="project-template-save-button">
        {$LL.projectTemplateSave()}
      </SolidButton>
    </form>

    {#if templates.length}
      <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">{$LL.projectTemplateReplaceHint()}</p>
      <ul class="divide-y divide-gray-200 dark:divide-gray-700">
        {#each templates as template (template.id)}
          <li class="flex flex-wrap items-center justify-between gap-3 py-2" data-testid="project-template-replace-row">
            <span class="font-semibold dark:text-white">{template.name}</span>
            <HollowButton onClick={() => save({ template })} disabled={saving} testid="project-template-replace">
              {$LL.projectTemplateReplace()}
            </HollowButton>
          </li>
        {/each}
      </ul>
    {/if}
  {:else}
    <FeatureSubscribeBanner salesPitch={$LL.projectTemplateSubscribe()} />
  {/if}
</div>

{#if choosing}
  <Modal closeModal={() => (choosing = undefined)} ariaLabel={$LL.projectTemplateChooseItems()}>
    <div data-testid="project-template-items">
      <h3 class="mb-2 text-lg font-bold dark:text-white">{$LL.projectTemplateChooseItems()}</h3>
      <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.projectTemplateChooseItemsHint({ max: MAX_ITEMS })}</p>
      <ul class="mb-3 max-h-80 overflow-y-auto divide-y divide-gray-200 dark:divide-gray-700">
        {#each items as item (item.id)}
          <li>
            <label class="flex cursor-pointer items-center gap-2 py-1 dark:text-gray-200">
              <input
                type="checkbox"
                class="h-4 w-4"
                checked={kept.includes(item.id)}
                disabled={!kept.includes(item.id) && kept.length >= MAX_ITEMS}
                onchange={event => toggle(item.id, event.currentTarget.checked)}
              />
              <span class="font-mono text-sm">{item.itemKey}</span>
              <span class="truncate">{item.title}</span>
            </label>
          </li>
        {/each}
      </ul>
      <div class="flex items-center justify-between gap-3">
        <span class="text-sm text-gray-600 dark:text-gray-400" data-testid="project-template-kept">
          {$LL.projectTemplateKept({ count: kept.length, max: MAX_ITEMS })}
        </span>
        <SolidButton
          disabled={kept.length === 0 || saving}
          onClick={() => choosing && save(choosing, kept)}
          testid="project-template-items-save"
        >
          {$LL.projectTemplateSave()}
        </SolidButton>
      </div>
    </div>
  </Modal>
{/if}
