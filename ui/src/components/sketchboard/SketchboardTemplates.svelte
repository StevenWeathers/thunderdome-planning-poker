<script lang="ts">
  // renames and removes an owner's saved templates
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SketchboardTemplate, SketchboardTemplates } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner */
    apiPrefix: string;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, onClose }: Props = $props();

  let found = $state.raw<SketchboardTemplates>();
  let deleting = $state<SketchboardTemplate | null>(null);

  const path = $derived(`${apiPrefix}/sketchboard-templates`);
  const own = $derived((found?.templates ?? []).filter(template => !template.inherited));

  const load = () =>
    xfetch(path)
      .then(res => res.json())
      .then(result => (found = result.data))
      .catch(() => notifications.danger($LL.sketchTemplateError()));

  onMount(() => void load());

  function change(template: SketchboardTemplate, config: Parameters<ApiClient>[1]) {
    xfetch(`${path}/${template.id}`, config)
      .catch(error =>
        notifications.danger(error?.[1]?.status === 409 ? $LL.sketchTemplateExists() : $LL.sketchTemplateError()),
      )
      .finally(() => {
        deleting = null;
        void load();
      });
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.sketchTemplates()} widthClasses="md:w-1/2">
  <div class="space-y-3 pt-8 text-gray-800 dark:text-gray-200">
    <h2 class="text-xl font-semibold">{$LL.sketchTemplates()}</h2>
    {#if found && !own.length}
      <p>{$LL.sketchTemplatesNone()}</p>
    {/if}
    <ul class="max-h-96 space-y-2 overflow-y-auto">
      {#each own as template (template.id)}
        <li class="flex flex-wrap items-center gap-2" data-testid="sketchboard-template-row">
          <input
            class="min-w-0 flex-1 rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
            maxlength="100"
            aria-label={$LL.sketchTemplateName()}
            disabled={!found?.canSave}
            value={template.name}
            onchange={event => {
              const name = event.currentTarget.value.trim();
              if (name && name !== template.name) change(template, { method: 'PUT', body: { name } });
            }}
          />
          {#if found?.canDelete}
            <HollowButton color="red" onClick={() => (deleting = template)} testid="sketchboard-template-delete">
              {$LL.delete()}
            </HollowButton>
          {/if}
        </li>
      {/each}
    </ul>
  </div>
</Modal>

{#if deleting}
  <DeleteConfirmation
    confirmText={$LL.sketchTemplateDeleteConfirm({ name: deleting.name })}
    confirmBtnText={$LL.delete()}
    toggleDelete={() => (deleting = null)}
    handleDelete={() => change(deleting!, { method: 'DELETE' })}
  />
{/if}
