<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import WikiEditor from './WikiEditor.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { UploadedFile, WikiContent } from '../../types/wiki';

  interface Props {
    /** the wiki's templates API */
    path: string;
    template: { id: string; name: string };
    /** the API of whose wiki it is, which the editor is given */
    apiPrefix: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    uploadImage?: (file: File) => Promise<string>;
    uploadFile?: (file: File) => Promise<UploadedFile>;
    onSaved: () => void;
    onClose: () => void;
  }

  let { path, template, apiPrefix, xfetch, notifications, uploadImage, uploadFile, onSaved, onClose }: Props = $props();

  // null until the template has arrived, as the editor starts from what it is given
  let start = $state.raw<WikiContent | null>(null);
  let content = $state.raw<WikiContent | null>(null);
  let name = $state(untrack(() => template.name));
  let uploading = $state(false);
  let saving = $state(false);

  onMount(() => {
    xfetch(`${path}/${template.id}`)
      .then(res => res.json())
      .then((result: any) => {
        const { format, bodyHtml, markdown } = result.data;
        start = content = { format, bodyHtml, markdown };
      })
      .catch(() => {
        notifications.danger($LL.wikiTemplateLoadError());
        onClose();
      });
  });

  async function save(event: SubmitEvent) {
    event.preventDefault();
    if (!content || !name.trim() || saving || uploading) {
      return;
    }
    saving = true;
    try {
      await xfetch(`${path}/${template.id}`, { method: 'PUT', body: { name, ...content } });
      notifications.success($LL.wikiTemplateUpdated());
      onSaved();
      onClose();
    } catch (error: any) {
      const status = error?.[1]?.status;
      notifications.danger(
        status === 403
          ? $LL.wikiTemplateSubscription()
          : status === 409
            ? $LL.wikiTemplateNameTaken()
            : $LL.wikiTemplateUpdateError(),
      );
    }
    saving = false;
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.wikiTemplateEditTitle()} widthClasses="md:w-3/4">
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={save}>
    <h2 class="text-xl font-semibold">{$LL.wikiTemplateEditTitle()}</h2>
    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiTemplateEditName">
        {$LL.wikiTemplateName()}
      </label>
      <TextInput id="wikiTemplateEditName" bind:value={name} maxlength="60" required />
    </div>

    {#if start}
      <WikiEditor
        content={start}
        {apiPrefix}
        {xfetch}
        {notifications}
        {uploadImage}
        {uploadFile}
        onBusy={(busy: boolean) => (uploading = busy)}
        onChange={(next: WikiContent) => (content = next)}
      />
    {:else}
      <p class="text-gray-500 dark:text-gray-400">{$LL.wikiTransferLoading()}</p>
    {/if}

    <div class="flex justify-end gap-2">
      <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving || uploading || !start || !name.trim()} testid="wiki-template-edit-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
