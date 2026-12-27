<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import { builtInTemplates, type DiagramTemplate } from './diagramTemplates';
  import { diagramSvg } from './diagramRender';
  import { withImages } from './diagramImages';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { diagramFilesPrefix } from './diagramScope';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramData } from '../../types/diagram';

  // Starts a new diagram from a built-in template or one of the project's
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of what owns the diagrams */
    apiPrefix: string;
    /** project admins rename and remove the project's templates */
    isAdmin: boolean;
    onDone: (diagramId: string) => void;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, isAdmin, onDone, onClose }: Props = $props();

  let saved = $state<DiagramTemplate[]>([]);
  let needsSubscription = $state(false);
  let busy = $state(false);
  let renaming = $state('');
  let name = $state('');
  let deleting = $state('');

  const thumbnail = (data: DiagramData) => `data:image/svg+xml;charset=utf-8,${encodeURIComponent(diagramSvg(data).svg)}`;

  function load() {
    xfetch(`${apiPrefix}/diagram-templates`)
      .then(res => res.json())
      .then(result => {
        saved = result.data.templates;
        needsSubscription = result.data.needsSubscription;
      })
      .catch(() => notifications.danger($LL.diagramLoadError()));
  }

  async function failed(error: any) {
    const code = await apiErrorCode(error);
    notifications.danger(
      code === 'DIAGRAM_LIMIT_REACHED'
        ? $LL.diagramLimit()
        : code === 'DIAGRAM_TEMPLATE_EXISTS'
          ? $LL.diagramTemplateExists()
          : $LL.diagramSaveError(),
    );
  }

  async function use(template: DiagramTemplate) {
    busy = true;
    try {
      const res = await xfetch(`${apiPrefix}/diagrams`, { body: { name: template.name, data: template.data } });
      onDone((await res.json()).data.id);
    } catch (error) {
      busy = false;
      await failed(error);
    }
  }

  async function change(templateId: string, options: { method: string; body?: Record<string, unknown> }) {
    busy = true;
    try {
      await xfetch(`${apiPrefix}/diagram-templates/${templateId}`, options);
      renaming = '';
      deleting = '';
      load();
    } catch (error) {
      await failed(error);
    } finally {
      busy = false;
    }
  }

  function rename(event: SubmitEvent) {
    event.preventDefault();
    if (name.trim()) void change(renaming, { method: 'PUT', body: { name: name.trim() } });
  }

  onMount(load);

  const link = 'text-sm text-blue-600 hover:underline dark:text-sky-400';
</script>

{#snippet card(template: DiagramTemplate)}
  <button
    type="button"
    class="block w-full rounded border border-gray-300 text-start hover:border-blue-500 disabled:opacity-50 dark:border-gray-600 dark:hover:border-sky-400"
    disabled={busy}
    onclick={() => use(template)}
    data-testid="diagram-template"
  >
    <span class="flex h-28 items-center justify-center rounded-t bg-white p-2">
      {#await withImages(diagramFilesPrefix(apiPrefix), template.data) then drawing}
        <img src={thumbnail(drawing)} alt="" class="max-h-full max-w-full" />
      {/await}
    </span>
    <span class="block break-words p-2 font-semibold">{template.name}</span>
  </button>
{/snippet}

<Modal closeModal={onClose} ariaLabel={$LL.diagramTemplates()} widthClasses="md:w-3/4 lg:w-2/3">
  <div class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" data-testid="diagram-templates">
    <h2 class="text-2xl font-semibold">{$LL.diagramTemplates()}</h2>
    <ul class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      {#each builtInTemplates($LL) as template (template.id)}
        <li>{@render card(template)}</li>
      {/each}
    </ul>

    <h3 class="text-lg font-semibold">{$LL.diagramTemplatesSaved()}</h3>
    {#if !saved.length}
      <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="diagram-templates-none">
        {needsSubscription ? $LL.diagramTemplateNeedsSubscription() : $LL.diagramTemplatesNone()}
      </p>
    {/if}
    <ul class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      {#each saved as template (template.id)}
        <li class="space-y-1">
          {@render card(template)}
          {#if renaming === template.id}
            <form class="flex flex-wrap gap-2" onsubmit={rename}>
              <input
                type="text"
                class="w-full rounded border border-gray-300 bg-white p-1 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
                maxlength="200"
                aria-label={$LL.name()}
                bind:value={name}
                data-testid="diagram-template-name"
              />
              <button type="submit" class={link} disabled={busy}>{$LL.save()}</button>
              <button type="button" class={link} onclick={() => (renaming = '')}>{$LL.cancel()}</button>
            </form>
          {:else if isAdmin}
            <div class="flex flex-wrap gap-3">
              {#if deleting === template.id}
                <button
                  type="button"
                  class="text-sm text-red-600 hover:underline dark:text-red-400"
                  disabled={busy}
                  onclick={() => change(template.id, { method: 'DELETE' })}
                  data-testid="diagram-template-delete-confirm"
                >
                  {$LL.diagramTemplateDeleteConfirm()}
                </button>
                <button type="button" class={link} onclick={() => (deleting = '')}>{$LL.cancel()}</button>
              {:else}
                {#if !needsSubscription}
                  <button
                    type="button"
                    class={link}
                    onclick={() => {
                      renaming = template.id;
                      name = template.name;
                    }}
                    data-testid="diagram-template-rename"
                  >
                    {$LL.diagramTemplateRename()}
                  </button>
                {/if}
                <button
                  type="button"
                  class="text-sm text-red-600 hover:underline dark:text-red-400"
                  onclick={() => (deleting = template.id)}
                  data-testid="diagram-template-delete"
                >
                  {$LL.delete()}
                </button>
              {/if}
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  </div>
</Modal>
