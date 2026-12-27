<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  // Keeps the open diagram as a template of its project
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of what owns the diagrams */
    apiPrefix: string;
    diagramId: string;
    diagramName: string;
    /** waits for what is drawn to be saved, as the server copies that */
    save: () => Promise<boolean>;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, diagramId, diagramName, save, onClose }: Props = $props();

  const path = $derived(`${apiPrefix}/diagram-templates`);
  let name = $state(untrack(() => diagramName));
  let needsSubscription = $state(false);
  let ready = $state(false);
  let busy = $state(false);

  onMount(() => {
    xfetch(path)
      .then(res => res.json())
      .then(result => {
        needsSubscription = result.data.needsSubscription;
        ready = true;
      })
      .catch(() => notifications.danger($LL.diagramLoadError()));
  });

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy || !name.trim()) return;
    busy = true;
    try {
      if (!(await save())) {
        notifications.danger($LL.diagramSaveError());
        return;
      }
      await xfetch(path, { body: { name: name.trim(), diagramId } });
      notifications.success($LL.diagramTemplateSaved());
      onClose();
    } catch (error: any) {
      const code = await apiErrorCode(error);
      notifications.danger(
        code === 'DIAGRAM_TEMPLATE_EXISTS'
          ? $LL.diagramTemplateExists()
          : code === 'DIAGRAM_TEMPLATE_LIMIT_REACHED'
            ? $LL.diagramTemplateLimit()
            : $LL.diagramSaveError(),
      );
    } finally {
      busy = false;
    }
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramTemplateSave()} widthClasses="md:w-1/2">
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={submit} data-testid="diagram-save-template">
    <h2 class="text-xl font-semibold">{$LL.diagramTemplateSave()}</h2>
    {#if ready && needsSubscription}
      <p class="text-sm" data-testid="diagram-template-subscription">{$LL.diagramTemplateNeedsSubscription()}</p>
    {:else if ready}
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.name()}</span>
        <input
          type="text"
          class="w-full rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          maxlength="200"
          bind:value={name}
          data-testid="diagram-save-template-name"
        />
      </label>
      <div class="flex justify-end">
        <SolidButton type="submit" disabled={busy || !name.trim()} testid="diagram-save-template-submit">
          {$LL.save()}
        </SolidButton>
      </div>
    {/if}
  </form>
</Modal>
