<script lang="ts">
  import { untrack } from 'svelte';
  import { BookOpen, Paperclip, PencilRuler, Workflow, X } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { AttachmentKind, AttachmentTarget, SessionAttachment } from '../../types/attachment';

  interface Props {
    /** the API path of what the attachments are on */
    basePath: string;
    /** facilitators attach and detach */
    canManage?: boolean;
    /** changes when the attachments have, so that they are read again */
    version?: number;
    xfetch: ApiClient;
    notifications: NotificationService;
    class?: string;
  }

  let { basePath, canManage = false, version = 0, xfetch, notifications, class: classes = '' }: Props = $props();

  const icons = { wiki_page: BookOpen, diagram: Workflow, sketchboard: PencilRuler };
  const kindName = (kind: AttachmentKind) =>
    ({
      wiki_page: $LL.sessionAttachmentWikiPage,
      diagram: $LL.sessionAttachmentDiagram,
      sketchboard: $LL.sessionAttachmentSketchboard,
    })[kind]();

  let attachments = $state<SessionAttachment[]>([]);
  let restricted = $state(0);
  let picking = $state(false);
  let search = $state('');
  let targets = $state<AttachmentTarget[] | null>(null);
  // only the answer to the latest request is used
  let latestList = 0;
  let latestSearch = 0;

  const show = (request: number) => (result: { data: { attachments: SessionAttachment[]; restricted: number } }) => {
    if (request === latestList) {
      attachments = result.data.attachments;
      restricted = result.data.restricted;
    }
  };

  function load() {
    const request = ++latestList;

    xfetch(`${basePath}/attachments`)
      .then(res => res.json())
      .then(show(request))
      .catch(() => {
        notifications.danger($LL.sessionAttachmentLoadError());
      });
  }

  function find() {
    const request = ++latestSearch;

    xfetch(`${basePath}/attachments/targets?search=${encodeURIComponent(search.trim())}`)
      .then(res => res.json())
      .then(result => {
        if (request === latestSearch) {
          targets = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.sessionAttachmentLoadError());
      });
  }

  function openPicker() {
    search = '';
    targets = null;
    picking = true;
    find();
  }

  function attach(target: AttachmentTarget) {
    picking = false;
    const request = ++latestList;

    xfetch(`${basePath}/attachments`, { body: { kind: target.kind, id: target.id } })
      .then(res => res.json())
      .then(show(request))
      .catch(err => {
        notifications.danger(err?.[1]?.status === 409 ? $LL.sessionAttachmentLimit() : $LL.sessionAttachmentError());
        load();
      });
  }

  function detach(attachment: SessionAttachment) {
    xfetch(`${basePath}/attachments/${attachment.id}`, { method: 'DELETE' })
      .then(load)
      .catch(() => {
        notifications.danger($LL.sessionAttachmentRemoveError());
        load();
      });
  }

  // another session's, or story's, are never shown while its own are read
  $effect(() => {
    basePath;
    untrack(() => {
      attachments = [];
      restricted = 0;
      picking = false;
    });
  });

  $effect(() => {
    basePath;
    version;
    untrack(load);
  });
</script>

{#if canManage || attachments.length > 0 || restricted > 0}
  <section
    class="flex flex-wrap items-center gap-2 text-sm dark:text-gray-300 {classes}"
    data-testid="session-attachments"
    aria-label={$LL.sessionAttachments()}
  >
    <h2 class="flex items-center gap-1 font-semibold">
      <Paperclip class="h-4 w-4" aria-hidden="true" />
      {$LL.sessionAttachments()}
    </h2>
    <ul class="contents">
      {#each attachments as attachment (attachment.kind + attachment.targetId)}
        {@const Icon = icons[attachment.kind]}
        <li
          class="flex min-w-0 items-center gap-1 rounded border border-gray-300 bg-white px-2 py-1 dark:border-gray-600 dark:bg-gray-800"
        >
          <Icon class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
          <a
            class="min-w-0 break-words text-blue-600 hover:underline dark:text-sky-400"
            href="{AppConfig.PathPrefix}{attachment.path}"
            title="{kindName(attachment.kind)} · {attachment.ownerName}"
            target="_blank"
            rel="noopener"
          >
            {attachment.title}
          </a>
          {#if canManage && attachment.id}
            <button
              type="button"
              class="text-gray-500 hover:text-red-700 dark:text-gray-400 dark:hover:text-red-400"
              aria-label={$LL.sessionAttachmentRemove({ name: attachment.title })}
              onclick={() => detach(attachment)}
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
    {#if restricted > 0}
      <span class="italic text-gray-600 dark:text-gray-400">
        {$LL.sessionAttachmentsRestricted({ count: restricted })}
      </span>
    {/if}
    {#if canManage}
      <HollowButton color="blue" onClick={openPicker} testid="session-attach">{$LL.sessionAttach()}</HollowButton>
    {/if}
  </section>
{/if}

{#if picking}
  <Modal closeModal={() => (picking = false)} ariaLabel={$LL.sessionAttach()}>
    <div class="space-y-3 dark:text-gray-300">
      <h3 class="pe-8 text-xl font-semibold dark:text-white">{$LL.sessionAttach()}</h3>
      <TextInput
        type="search"
        aria-label={$LL.sessionAttachSearch()}
        placeholder={$LL.sessionAttachSearch()}
        bind:value={search}
        oninput={find}
        maxlength={100}
      />
      {#if targets?.length}
        <ul class="max-h-80 space-y-1 overflow-y-auto">
          {#each targets as target (target.kind + target.id)}
            {@const Icon = icons[target.kind]}
            <li>
              <button
                type="button"
                class="flex w-full items-center gap-2 rounded p-2 text-start hover:bg-gray-100 dark:hover:bg-gray-700"
                onclick={() => attach(target)}
              >
                <Icon class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
                <span class="min-w-0 grow break-words">{target.title}</span>
                <span class="text-xs text-gray-500 dark:text-gray-400">
                  {kindName(target.kind)} · {target.ownerName}
                </span>
              </button>
            </li>
          {/each}
        </ul>
      {:else if targets}
        <p>{$LL.sessionAttachNone()}</p>
      {/if}
    </div>
  </Modal>
{/if}
