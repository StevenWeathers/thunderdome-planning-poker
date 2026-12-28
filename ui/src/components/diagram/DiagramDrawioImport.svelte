<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  // Makes diagrams of the pages of a draw.io file
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of what owns the diagrams */
    apiPrefix: string;
    /** the one diagram made */
    onDone: (diagramId: string) => void;
    /** several were made, or some before one failed */
    onImported: () => void;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, onDone, onImported, onClose }: Props = $props();

  type Reason =
    'shape' | 'image' | 'unjoined' | 'self_link' | 'hidden' | 'link' | 'rotation' | 'bends' | 'arrowhead' | 'truncated';
  type Page = {
    name: string;
    shapes: number;
    connectors: number;
    tooLarge: boolean;
    skipped: { reason: Reason; count: number }[];
  };

  // the server's limit
  const MAX_BYTES = 5 * 1024 * 1024;
  const MAX_NAME = 200;

  let text = '';
  let pages = $state.raw<Page[]>([]);
  let chosen = $state<number[]>([]);
  let made = $state<number[]>([]);
  let name = $state('');
  let busy = $state(false);

  const usable = (page: Page) => page.shapes > 0 && !page.tooLarge;

  function left({ reason, count }: Page['skipped'][number]) {
    return {
      shape: $LL.diagramDrawioShape,
      image: $LL.diagramDrawioImage,
      unjoined: $LL.diagramDrawioUnjoined,
      self_link: $LL.diagramDrawioSelfLink,
      hidden: $LL.diagramDrawioHidden,
      link: $LL.diagramDrawioLink,
      rotation: $LL.diagramDrawioRotation,
      bends: $LL.diagramDrawioBends,
      arrowhead: $LL.diagramDrawioArrowhead,
      truncated: $LL.diagramDrawioTruncated,
    }[reason]({ count });
  }

  async function failure(error: unknown) {
    switch (await apiErrorCode(error)) {
      case 'DRAWIO_UNREADABLE':
        return $LL.diagramDrawioUnreadable();
      case 'DRAWIO_TOO_LARGE':
      case 'REQUEST_TOO_LARGE':
        return $LL.diagramDrawioTooLarge();
      case 'DRAWIO_EMPTY':
        return $LL.diagramDrawioEmpty();
      case 'DIAGRAM_LIMIT_REACHED':
        return $LL.diagramLimit();
      default:
        return $LL.diagramDrawioError();
    }
  }

  async function send(body: Record<string, unknown>) {
    const res = await xfetch(`${apiPrefix}/diagram-drawio`, { body: { drawio: text, ...body } });

    return (await res.json()).data;
  }

  async function open(event: Event & { currentTarget: HTMLInputElement }) {
    const input = event.currentTarget;
    const file = input.files?.[0];
    // so that the same file can be chosen again once it is corrected
    input.value = '';
    if (!file) return;
    pages = [];
    chosen = [];
    made = [];
    if (file.size > MAX_BYTES) {
      notifications.danger($LL.diagramDrawioTooLarge());
      return;
    }
    busy = true;
    try {
      text = await file.text();
      name = file.name.replace(/\.(drawio|xml)$/i, '').slice(0, MAX_NAME);
      pages = (await send({ preview: true })).pages;
      chosen = pages.flatMap((page, number) => (usable(page) ? [number] : []));
    } catch (error) {
      notifications.danger(await failure(error));
    } finally {
      busy = false;
    }
  }

  const pageName = (number: number) => pages[number].name || $LL.diagramDrawioPageName({ number: number + 1 });

  /** a diagram of one of several pages is named for both the file and the page */
  function diagramName(number: number) {
    const full = pages.length > 1 ? `${name.trim()} - ${pageName(number)}` : name.trim();

    return Array.from(full).slice(0, MAX_NAME).join('');
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy || !chosen.length || !name.trim()) return;
    busy = true;
    let diagramId = '';
    try {
      for (const number of [...chosen].sort((a, b) => a - b)) {
        diagramId = (await send({ page: number, name: diagramName(number) })).diagram.id;
        made.push(number);
        chosen = chosen.filter(each => each !== number);
      }
    } catch (error) {
      notifications.danger(await failure(error));
      if (made.length) onImported();
      return;
    } finally {
      busy = false;
    }
    if (made.length === 1) {
      onDone(diagramId);
      return;
    }
    notifications.success($LL.diagramDrawioImported({ count: made.length }));
    onImported();
    onClose();
  }

  const field =
    'w-full rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramDrawioTitle()} widthClasses="md:w-2/3 lg:w-1/2">
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={submit} data-testid="diagram-drawio">
    <h2 class="text-2xl font-semibold">{$LL.diagramDrawioTitle()}</h2>
    <p>{$LL.diagramDrawioHelp()}</p>
    <label class="block">
      <span class="mb-1 block font-semibold">{$LL.diagramDrawioFile()}</span>
      <input
        type="file"
        accept=".drawio,.xml"
        disabled={busy}
        onchange={open}
        data-testid="diagram-drawio-file"
      />
    </label>

    {#if pages.length}
      <ul class="max-h-64 space-y-3 overflow-y-auto" data-testid="diagram-drawio-preview">
        {#each pages as page, number}
          <li>
            <label class="flex items-center gap-2 font-semibold">
              <input
                type="checkbox"
                value={number}
                bind:group={chosen}
                disabled={busy || !usable(page) || made.includes(number)}
              />
              <span dir="auto">{pageName(number)}</span>
            </label>
            <div class="ps-6 text-sm">
              {#if page.tooLarge}
                <p>{$LL.diagramDrawioPageTooLarge()}</p>
              {:else if !page.shapes}
                <p>{$LL.diagramDrawioPageEmpty()}</p>
              {:else}
                <p>{$LL.diagramDrawioCounts({ shapes: page.shapes, connectors: page.connectors })}</p>
              {/if}
              {#each page.skipped as entry}
                <p class="text-gray-600 dark:text-gray-400">{left(entry)}</p>
              {/each}
            </div>
          </li>
        {/each}
      </ul>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.name()}</span>
        <input type="text" class={field} maxlength={MAX_NAME} bind:value={name} data-testid="diagram-drawio-name" />
      </label>
    {/if}

    <div class="flex justify-end">
      <SolidButton type="submit" disabled={busy || !chosen.length || !name.trim()} testid="diagram-drawio-submit">
        {$LL.diagramImport()}
      </SolidButton>
    </div>
  </form>
</Modal>
