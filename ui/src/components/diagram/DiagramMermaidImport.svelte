<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramOp } from '../../types/diagram';

  // Makes a diagram of a Mermaid flowchart, entity relationship, class or state diagram, or adds it to one
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of what owns the diagrams */
    apiPrefix: string;
    onDone?: (diagramId: string) => void;
    /** the open diagram to add to, in place of making one */
    into?: {
      diagramId: string;
      /** waits for what is drawn to be saved, as the server works from that */
      save: () => Promise<boolean>;
      apply: (ops: DiagramOp[]) => void;
    };
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, onDone = () => {}, into, onClose }: Props = $props();

  type Skipped = { line: number; reason: string };
  type Preview = {
    shapes: number;
    connectors: number;
    kept?: number;
    ops?: DiagramOp[];
    skipped: Skipped[];
  };

  // the server's limit
  const MAX_BYTES = 200_000;

  let text = $state('');
  let preview = $state.raw<Preview | null>(null);
  let name = $state($LL.diagramMermaidDefaultName());
  let busy = $state(false);

  const nothing = $derived(!!into && preview?.ops?.length === 0);

  function reason({ line, reason }: Skipped) {
    switch (reason) {
      case 'styling':
        return $LL.diagramMermaidLineStyling({ line });
      case 'self_link':
        return $LL.diagramMermaidLineSelf({ line });
      case 'comment':
        return $LL.diagramMermaidLineComment({ line });
      case 'truncated':
        return $LL.diagramMermaidLineTruncated({ line });
      default:
        return $LL.diagramMermaidLineUnreadable({ line });
    }
  }

  function failure(code: string) {
    switch (code) {
      case 'MERMAID_UNSUPPORTED_TYPE':
        return $LL.diagramMermaidType();
      case 'MERMAID_EMPTY':
        return $LL.diagramMermaidEmpty();
      case 'MERMAID_TOO_LARGE':
      case 'REQUEST_TOO_LARGE':
        return $LL.diagramMermaidTooLarge();
      case 'DIAGRAM_FULL':
        return $LL.diagramMermaidFull();
      case 'DIAGRAM_LIMIT_REACHED':
        return $LL.diagramLimit();
      default:
        return $LL.diagramMermaidError();
    }
  }

  async function open(event: Event & { currentTarget: HTMLInputElement }) {
    const file = event.currentTarget.files?.[0];
    if (!file) return;
    if (file.size > MAX_BYTES) {
      notifications.danger($LL.diagramMermaidTooLarge());
      return;
    }
    text = await file.text();
    preview = null;
  }

  /** sends the text, saying why when it can't be done */
  async function send(url: string, body: Record<string, unknown>) {
    if (new Blob([text]).size > MAX_BYTES) {
      notifications.danger($LL.diagramMermaidTooLarge());
      return null;
    }
    busy = true;
    try {
      const res = await xfetch(url, { body });

      return (await res.json()).data;
    } catch (error: any) {
      notifications.danger(failure(await apiErrorCode(error)));

      return null;
    } finally {
      busy = false;
    }
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy || !text.trim()) return;
    const path = `${apiPrefix}/diagram-mermaid`;

    if (into) {
      if (preview) {
        into.apply(preview.ops!);
        onClose();
        return;
      }
      busy = true;
      if (!(await into.save())) {
        busy = false;
        notifications.danger($LL.diagramSaveError());
        return;
      }
      preview = await send(`${apiPrefix}/diagrams/${into.diagramId}/mermaid`, { mermaid: text });
      return;
    }
    if (!preview) {
      preview = await send(path, { mermaid: text, preview: true });
      return;
    }
    if (!name.trim()) return;
    const made = await send(path, { mermaid: text, name: name.trim() });
    if (made) onDone(made.diagram.id);
  }

  const field =
    'w-full rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

<Modal
  closeModal={onClose}
  ariaLabel={into ? $LL.diagramMermaidAdd() : $LL.diagramMermaidTitle()}
  widthClasses="md:w-2/3 lg:w-1/2"
>
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={submit} data-testid="diagram-mermaid">
    <h2 class="text-2xl font-semibold">{into ? $LL.diagramMermaidAdd() : $LL.diagramMermaidTitle()}</h2>

    {#if !preview}
      <p>{$LL.diagramMermaidHelp()}</p>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.diagramMermaidText()}</span>
        <textarea
          class="{field} h-64 font-mono text-sm"
          dir="ltr"
          spellcheck="false"
          bind:value={text}
          data-testid="diagram-mermaid-text"></textarea>
      </label>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.diagramSqlFile()}</span>
        <input type="file" accept=".mmd,.mermaid,.md,.txt" onchange={open} data-testid="diagram-mermaid-file" />
      </label>
    {:else}
      <div class="space-y-2" role="status" data-testid="diagram-mermaid-preview">
        {#if nothing}
          <p>{$LL.diagramSqlNoChanges()}</p>
        {/if}
        {#if preview.shapes}
          <p>{$LL.diagramMermaidShapes({ count: preview.shapes })}</p>
        {/if}
        {#if preview.connectors}
          <p>{$LL.diagramSqlConnectors({ count: preview.connectors })}</p>
        {/if}
        {#if preview.kept}
          <p>{$LL.diagramMermaidKept({ count: preview.kept })}</p>
        {/if}
      </div>
      {#if preview.skipped.length}
        <div class="text-sm" data-testid="diagram-mermaid-skipped">
          <p class="font-semibold">{$LL.diagramSqlSkipped({ count: preview.skipped.length })}</p>
          <ul class="max-h-40 list-disc overflow-y-auto ps-5">
            {#each preview.skipped as entry}
              <li>{reason(entry)}</li>
            {/each}
          </ul>
        </div>
      {/if}
      {#if !into}
        <label class="block">
          <span class="mb-1 block font-semibold">{$LL.name()}</span>
          <input type="text" class={field} maxlength="200" bind:value={name} data-testid="diagram-mermaid-name" />
        </label>
      {/if}
    {/if}

    <div class="flex justify-end gap-2">
      {#if preview}
        <HollowButton onClick={() => (preview = null)} disabled={busy}>{$LL.diagramSqlBack()}</HollowButton>
      {/if}
      <SolidButton
        type="submit"
        disabled={busy || !text.trim() || nothing || (!!preview && !into && !name.trim())}
        testid="diagram-mermaid-submit"
      >
        {!preview ? $LL.diagramSqlPreview() : into ? $LL.diagramSqlApply() : $LL.diagramCreate()}
      </SolidButton>
    </div>
  </form>
</Modal>
