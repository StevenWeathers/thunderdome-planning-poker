<script lang="ts">
  import { untrack } from 'svelte';
  import { Pencil, Trash2 } from '@lucide/svelte';
  import WikiTemplateEdit from './WikiTemplateEdit.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { UploadedFile } from '../../types/wiki';

  interface Template {
    id: string;
    name: string;
  }

  interface Props {
    // the wiki's templates API
    path: string;
    // the page shown, which can be saved as a template
    page: { id: string; title: string } | null;
    isAdmin: boolean;
    // while something is being written there is no starting another
    disabled: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    onUse: (template: any) => void;
    /** starts a decision record, which every wiki offers as a template */
    onDecision?: () => void;
    /** starts a runbook, which every wiki offers as a template */
    onRunbook?: () => void;
    /** what editing a template needs, which is what writing a page does */
    apiPrefix?: string;
    uploadImage?: (file: File) => Promise<string>;
    uploadFile?: (file: File) => Promise<UploadedFile>;
  }

  let {
    path,
    page,
    isAdmin,
    disabled,
    xfetch,
    notifications,
    onUse,
    onDecision,
    onRunbook,
    apiPrefix = '',
    uploadImage,
    uploadFile,
  }: Props = $props();

  // the template every wiki has, which isn't one of its own
  const DECISION = 'decision-record';
  const RUNBOOK = 'runbook';

  let templates = $state.raw<Template[]>([]);
  let name = $state('');
  let saving = $state(false);
  let deleting = $state.raw<Template | null>(null);
  let editing = $state.raw<Template | null>(null);

  const data = (url: string, options?: Parameters<ApiClient>[1]) =>
    xfetch(url, options).then(res => res.json().then((result: any) => result.data));

  function load() {
    const url = path;
    data(url)
      .then(result => {
        // another wiki may have been opened since
        if (url === path) {
          templates = result ?? [];
        }
      })
      // pages are still written without them
      .catch(() => {});
  }

  $effect(() => {
    path;
    untrack(() => {
      templates = [];
      load();
    });
  });

  // a page's title is what its template is most likely to be called
  $effect(() => {
    page?.id;
    untrack(() => (name = [...(page?.title ?? '')].slice(0, 60).join('')));
  });

  function use(event: Event) {
    const select = event.currentTarget as HTMLSelectElement;
    const id = select.value;
    select.value = '';
    if (id === DECISION) {
      onDecision?.();
      return;
    }
    if (id === RUNBOOK) {
      onRunbook?.();
      return;
    }
    data(`${path}/${id}`)
      .then(onUse)
      .catch(() => notifications.danger($LL.wikiTemplateLoadError()));
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    if (!page || !name.trim() || saving) {
      return;
    }
    saving = true;
    try {
      await data(path, { body: { pageId: page.id, name } });
      notifications.success($LL.wikiTemplateSaved());
      load();
    } catch (error: any) {
      const status = error?.[1]?.status;
      notifications.danger(
        status === 403
          ? $LL.wikiTemplateSubscription()
          : status === 409
            ? $LL.wikiTemplateTaken()
            : $LL.wikiTemplateSaveError(),
      );
    }
    saving = false;
  }

  function remove() {
    const { id } = deleting!;
    deleting = null;
    xfetch(`${path}/${id}`, { method: 'DELETE' })
      .then(load)
      .catch(() => notifications.danger($LL.wikiTemplateDeleteError()));
  }

  const fieldClass = 'w-full rounded border border-gray-300 bg-white px-2 py-1 dark:border-gray-600 dark:bg-gray-800';
</script>

{#if templates.length || onDecision || onRunbook}
  <select
    class="{fieldClass} mb-2"
    aria-label={$LL.wikiTemplateNewPage()}
    {disabled}
    onchange={use}
    data-testid="wiki-template-select"
  >
    <option value="">{$LL.wikiTemplateNewPage()}</option>
    {#if onDecision}
      <option value={DECISION}>{$LL.wikiDecisionTemplate()}</option>
    {/if}
    {#if onRunbook}
      <option value={RUNBOOK}>{$LL.wikiRunbookTemplate()}</option>
    {/if}
    {#each templates as template (template.id)}
      <option value={template.id}>{template.name}</option>
    {/each}
  </select>
{/if}
{#if isAdmin && (page || templates.length)}
  <details class="mb-2 px-2" data-testid="wiki-templates">
    <summary class="cursor-pointer text-blue-600 hover:underline dark:text-sky-400">{$LL.wikiTemplates()}</summary>
    {#if templates.length}
      <ul class="mt-1">
        {#each templates as template (template.id)}
          <li class="flex items-center justify-between gap-2 py-0.5">
            <span class="min-w-0 break-words">{template.name}</span>
            <span class="flex shrink-0 items-center">
              <button
                type="button"
                class="rounded p-1 text-gray-500 hover:text-blue-600 disabled:opacity-40 dark:text-gray-400 dark:hover:text-sky-400"
                aria-label={$LL.wikiTemplateEdit({ name: template.name })}
                title={$LL.edit()}
                onclick={() => (editing = template)}
              >
                <Pencil class="h-4 w-4" aria-hidden="true" />
              </button>
            <button
              type="button"
              class="rounded p-1 text-gray-500 hover:text-red-600 dark:text-gray-400 dark:hover:text-red-400"
              aria-label={$LL.wikiTemplateDelete({ name: template.name })}
              title={$LL.delete()}
              onclick={() => (deleting = template)}
            >
              <Trash2 class="h-4 w-4" aria-hidden="true" />
            </button>
            </span>
          </li>
        {/each}
      </ul>
    {/if}
    {#if page}
      <form class="mt-2" onsubmit={save}>
        <label class="block text-sm text-gray-500 dark:text-gray-400" for="wiki-template-name">
          {$LL.wikiTemplateName()}
        </label>
        <input id="wiki-template-name" class={fieldClass} maxlength="60" required bind:value={name} />
        <button
          type="submit"
          class="mt-1 text-blue-600 hover:underline disabled:opacity-50 dark:text-sky-400"
          disabled={saving}
        >
          {$LL.wikiTemplateSave()}
        </button>
      </form>
    {/if}
  </details>
{/if}

{#if editing}
  <WikiTemplateEdit
    {path}
    template={editing}
    {apiPrefix}
    {xfetch}
    {notifications}
    {uploadImage}
    {uploadFile}
    onSaved={load}
    onClose={() => (editing = null)}
  />
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = null)}
    handleDelete={remove}
    confirmText={$LL.wikiTemplateDeleteConfirm()}
    confirmBtnText={$LL.delete()}
  />
{/if}
