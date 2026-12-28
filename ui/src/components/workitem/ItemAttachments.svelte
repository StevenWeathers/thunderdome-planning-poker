<script lang="ts">
  import { untrack } from 'svelte';
  import { Paperclip, X } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import { apiErrorCode } from './itemLookups';
  import { attachmentTypeNames, formatFileSize, hasAttachmentExtension } from './fileSize';
  import { formatAge } from '../../dateUtils';
  import { AppConfig, PathPrefix } from '../../config';
  import { user } from '../../stores';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemAttachment, ItemAttachmentList } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix?: string;
    itemId?: string;
    /** the API path of the files where they are not an item's, such as a storyboard story's */
    basePath?: string;
    /** whether files can be attached here, the Projects setting unless given */
    available?: boolean;
    /** changes when the item does, which reads the files again */
    version?: string;
    /** project admins may remove files that others attached */
    isAdmin?: boolean;
    /** an archived item's files stay as they are */
    readOnly?: boolean;
    /** under a smaller heading, as a section of a dialog */
    compact?: boolean;
    /** says how much room is used, where it isn't a project's */
    usage?: (sizes: { used: string; limit: string }) => string;
    /** after a file is attached or removed */
    onChange?: () => void;
  }

  let {
    xfetch,
    notifications,
    projectPrefix = '',
    itemId = '',
    basePath = '',
    available,
    version = '',
    isAdmin = false,
    readOnly = false,
    compact = false,
    usage,
    onChange = () => {},
  }: Props = $props();

  // files can only be attached where the server keeps them outside the database
  const enabled = $derived(available ?? AppConfig.FeatureProjectAttachments);

  let list = $state<ItemAttachmentList | null>(null);
  let uploading = $state(false);
  let dragging = $state(false);
  let input = $state<HTMLInputElement>();
  // only the answer to the latest request is used
  let latest = 0;

  const attachments = $derived(list?.attachments ?? []);
  // what is attached stays, but new files need a subscribed project where subscriptions are on
  const canAttach = $derived(!readOnly && !!list?.canUpload);
  const maxFileBytes = $derived(list?.maxFileBytes ?? AppConfig.AttachmentMaxBytes ?? 0);
  const usageText = $derived(usage ?? $LL.workItemAttachmentUsage);
  const base = $derived(basePath || `${projectPrefix}/items/${itemId}/attachments`);

  function load() {
    const request = ++latest;

    xfetch(base)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          list = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemAttachmentLoadError());
      });
  }

  $effect(() => {
    version;
    if (enabled) {
      untrack(load);
    }
  });

  const messages: Record<string, () => string> = {
    ATTACHMENT_INVALID: () => $LL.workItemAttachmentInvalid({ types: attachmentTypeNames }),
    ATTACHMENT_TOO_LARGE: () => $LL.workItemAttachmentTooLarge({ size: formatFileSize(maxFileBytes, $locale) }),
    ATTACHMENT_QUOTA_REACHED: () => $LL.workItemAttachmentQuota(),
    ATTACHMENT_FORBIDDEN: () => $LL.workItemAttachmentForbidden(),
    ITEM_ARCHIVED: () => $LL.workItemArchivedNotice(),
    ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED: () => $LL.workItemAttachmentSubscribe(),
  };

  async function attach(files: File[]) {
    if (uploading || !canAttach) {
      return;
    }
    uploading = true;

    // one at a time, so that each is checked against what the earlier ones used
    for (const file of files) {
      if (!hasAttachmentExtension(file.name)) {
        notifications.danger($LL.workItemAttachmentInvalid({ types: attachmentTypeNames }));
        continue;
      }
      if (maxFileBytes && file.size > maxFileBytes) {
        notifications.danger($LL.workItemAttachmentTooLarge({ size: formatFileSize(maxFileBytes, $locale) }));
        continue;
      }

      try {
        // not the file's own type, which a page on another site could send without being asked about
        await xfetch(`${base}?name=${encodeURIComponent(file.name)}`, {
          method: 'POST',
          body: file,
          headers: { 'content-type': 'application/octet-stream' },
        });
        notifications.success($LL.workItemAttachmentAdded());
        onChange();
      } catch (error) {
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.workItemAttachmentUploadError());
      }
    }

    uploading = false;
    load();
  }

  function pick(event: Event) {
    const target = event.currentTarget as HTMLInputElement;
    const files = Array.from(target.files ?? []);
    // so that the same file can be picked again
    target.value = '';
    attach(files);
  }

  function drop(event: DragEvent) {
    event.preventDefault();
    dragging = false;
    attach(Array.from(event.dataTransfer?.files ?? []));
  }

  function remove(attachment: ItemAttachment) {
    xfetch(`${base}/${attachment.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.workItemAttachmentRemoved());
        onChange();
        load();
      })
      .catch(async error => {
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.workItemAttachmentRemoveError());
        load();
      });
  }

  const canRemove = (attachment: ItemAttachment) =>
    !readOnly && (isAdmin || (attachment.createdBy !== null && attachment.createdBy.id === $user.id));
</script>

{#if enabled && list && (!readOnly || attachments.length)}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <section
    class="{compact ? '' : 'mt-8'} rounded-lg {dragging ? 'ring-2 ring-indigo-500' : ''}"
    aria-labelledby="item-attachments"
    data-testid="item-attachments"
    ondragover={event => {
      if (canAttach) {
        event.preventDefault();
        dragging = true;
      }
    }}
    ondragleave={() => (dragging = false)}
    ondrop={drop}
  >
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2
        id="item-attachments"
        class={compact
          ? 'text-sm font-semibold uppercase text-gray-500 dark:text-gray-400'
          : 'text-2xl font-semibold font-rajdhani uppercase dark:text-white'}
      >
        {$LL.workItemAttachments()}
      </h2>
      {#if canAttach}
        <input
          bind:this={input}
          type="file"
          multiple
          class="hidden"
          data-testid="item-attachment-input"
          tabindex="-1"
          onchange={pick}
        />
        <HollowButton onClick={() => input?.click()} disabled={uploading} testid="item-add-attachment">
          {$LL.workItemAttachmentAdd()}
        </HollowButton>
      {/if}
    </div>

    {#if attachments.length}
      <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
        {#each attachments as attachment (attachment.id)}
          <li class="flex items-center gap-3 py-2" data-testid="item-attachment">
            <Paperclip class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
            <div class="min-w-0 flex-1 break-words">
              <!-- always a download, the server sends it so. A target keeps the app's router and the item dialog from taking the click. -->
              <a
                class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                href="{PathPrefix}{base}/{attachment.id}"
                download={attachment.name}
                target="_blank"
                rel="noopener"
                dir="auto"
              >
                {attachment.name}
              </a>
              <div class="text-sm text-gray-500 dark:text-gray-400">
                <span dir="ltr">{formatFileSize(attachment.size, $locale)}</span>
                {#if attachment.createdBy}
                  <span aria-hidden="true">·</span>
                  <span>{attachment.createdBy.name}</span>
                {/if}
                <span aria-hidden="true">·</span>
                <time datetime={attachment.createdAt} title={new Date(attachment.createdAt).toLocaleString()}>
                  {formatAge(attachment.createdAt, $locale)}
                </time>
              </div>
            </div>
            {#if canRemove(attachment)}
              {@const label = $LL.workItemAttachmentRemove({ name: attachment.name })}
              <button
                type="button"
                class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700 dark:hover:text-red-300"
                aria-label={label}
                title={label}
                onclick={() => remove(attachment)}
              >
                <X class="h-4 w-4" aria-hidden="true" />
              </button>
            {/if}
          </li>
        {/each}
      </ul>
    {:else if canAttach}
      <p class="rounded-lg border border-dashed border-gray-300 px-4 py-3 text-gray-600 dark:border-gray-600 dark:text-gray-400">
        {$LL.workItemAttachmentDrop()}
      </p>
    {/if}

    {#if !readOnly && !list.canUpload}
      <div data-testid="item-attachments-subscribe">
        <FeatureSubscribeBanner salesPitch={$LL.workItemAttachmentSubscribe()} />
      </div>
    {:else if !readOnly}
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
        {$LL.workItemAttachmentTypes({ types: attachmentTypeNames, size: formatFileSize(maxFileBytes, $locale) })}
        <span dir="auto">
          {usageText({
            used: formatFileSize(list.usedBytes, $locale),
            limit: formatFileSize(list.limitBytes, $locale),
          })}
        </span>
      </p>
    {/if}
  </section>
{/if}
