<script lang="ts">
  import { onMount, tick } from 'svelte';
  import RichText from '../workitem/RichText.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { embedWorkItems } from './workItemEmbeds';
  import { embedFrames } from './embeds';
  import { blockReaders, renderWikiBlocks } from './wikiBlocks';
  import { linkPrintedPages, openFolds, printAnchor, type PrintComment, type PrintPage } from './wikiPrint';
  import LL from '../../i18n/i18n-svelte';

  // Pages laid out to be printed, or saved as PDF by the browser's own print. It covers the app while it is shown, and
  // printing leaves out everything but it, so that a page comes out without the sidebar, menus and comments.
  interface Props {
    /** the page printed first */
    title: string;
    /** a page, or a page followed by those below it */
    pages: PrintPage[];
    /** where the wiki is in the API, and how to ask it for the items of a table in a page */
    apiPrefix?: string;
    xfetch?: (path: string, options?: any) => Promise<any>;
    /** the comments of a page, asked for only when they are to be printed */
    loadComments: (pageId: string) => Promise<PrintComment[]>;
    onClose: () => void;
    /** says why the comments couldn't be had */
    onCommentsError: () => void;
  }

  let { title, pages, apiPrefix = '', xfetch, loadComments, onClose, onCommentsError }: Props = $props();

  // tables of work items still being read, which paper would otherwise get empty
  let loadingItems = $state(0);

  // cards and tables of work items, read once for the pages shown, and put back if the pages change
  $effect(() => {
    pages;
    if (!root || !xfetch) {
      return;
    }
    const stops: (() => void)[] = [];
    let current = true;
    tick().then(() => {
      if (!current) {
        return;
      }
      root!.querySelectorAll<HTMLElement>('[data-print-body]').forEach(body => {
        const shown = pages.find(page => page.id === body.dataset.printBody);
        const track = (loaded: Promise<unknown>) => {
          loadingItems += 1;
          loaded.finally(() => (loadingItems -= 1));
        };
        stops.push(renderWikiBlocks(body, { pages: [], pageId: shown?.id, ...blockReaders(apiPrefix, xfetch), track }));
        // a frame doesn't print, so an embed is its link
        stops.push(embedFrames(body, [], { frames: false }));
        stops.push(
          embedWorkItems(body, shown?.items ?? [], {
            apiPrefix,
            xfetch,
            track: loaded => {
              loadingItems += 1;
              loaded.finally(() => (loadingItems -= 1));
            },
          }),
        );
      });
    });

    return () => {
      current = false;
      stops.forEach(stop => stop());
    };
  });

  const multiple = $derived(pages.length > 1);
  let includeContents = $state(true);
  let includeComments = $state(false);
  let comments = $state.raw<Record<string, PrintComment[]> | null>(null);
  let loadingComments = $state(false);
  let root: HTMLElement | undefined = $state();

  const ids = $derived(new Set(pages.map(page => page.id)));

  // what paper can't do: follow a link to another page, or open a fold
  function prepare() {
    if (root) {
      openFolds(root);
      linkPrintedPages(root, ids);
    }
  }

  $effect(() => {
    pages;
    comments;
    includeComments;
    tick().then(prepare);
  });

  $effect(() => {
    if (!includeComments || comments || loadingComments) {
      return;
    }
    loadingComments = true;
    Promise.all(pages.map(page => loadComments(page.id).then(found => [page.id, found] as const)))
      .then(found => (comments = Object.fromEntries(found)))
      .catch(() => {
        includeComments = false;
        onCommentsError();
      })
      .finally(() => (loadingComments = false));
  });

  onMount(() => {
    // the app is hidden by this class when printing, and its dark colors would make the pages print light on light
    document.body.classList.add('wiki-printing');
    const dark = document.documentElement.classList.contains('dark');
    document.documentElement.classList.remove('dark');
    window.addEventListener('beforeprint', prepare);
    root?.querySelector<HTMLElement>('[data-testid="wiki-print-now"]')?.focus();

    return () => {
      document.body.classList.remove('wiki-printing');
      if (dark) {
        document.documentElement.classList.add('dark');
      }
      window.removeEventListener('beforeprint', prepare);
    };
  });

  // the view is moved to the page's body, so that what is hidden for printing is every other thing in it
  function portal(node: HTMLElement) {
    document.body.appendChild(node);

    return { destroy: () => node.remove() };
  }

  const heading = (depth: number) => `h${Math.min(depth + 1, 6)}`;
  const when = (time: string) => new Date(time).toLocaleString();
</script>

<svelte:window onkeydown={event => event.key === 'Escape' && onClose()} />

<div
  use:portal
  bind:this={root}
  class="wiki-print-root fixed inset-0 z-50 overflow-auto bg-white text-black"
  role="dialog"
  aria-modal="true"
  aria-label={multiple ? $LL.wikiPrintSubpages() : $LL.wikiPrint()}
  data-testid="wiki-print"
>
  <div
    class="wiki-print-toolbar sticky top-0 z-10 flex flex-wrap items-center gap-4 border-b border-gray-300 bg-gray-100 px-4 py-3"
  >
    {#if multiple}
      <label class="flex items-center gap-2">
        <input type="checkbox" bind:checked={includeContents} data-testid="wiki-print-contents-option" />
        {$LL.wikiPrintContents()}
      </label>
    {/if}
    <label class="flex items-center gap-2">
      <input type="checkbox" bind:checked={includeComments} data-testid="wiki-print-comments-option" />
      {$LL.wikiPrintComments()}
    </label>
    <span class="ms-auto flex gap-2">
      <SolidButton
        onClick={() => window.print()}
        disabled={loadingComments || loadingItems > 0}
        testid="wiki-print-now"
      >
        {$LL.wikiPrintNow()}
      </SolidButton>
      <HollowButton onClick={onClose} testid="wiki-print-close">{$LL.close()}</HollowButton>
    </span>
  </div>

  <div class="wiki-print-document mx-auto max-w-3xl px-6 py-8" class:wiki-print-multi={multiple}>
    {#if multiple}
      <h1 class="mb-4 break-words text-3xl font-bold">{title}</h1>
      {#if includeContents}
        <nav class="wiki-print-contents mb-6" aria-label={$LL.wikiPrintContents()}>
          <ul>
            {#each pages as page (page.id)}
              <li style="padding-inline-start: {page.depth * 1.25}rem">
                <a href="#{printAnchor(page.id)}" class="text-blue-700 underline">
                  {#if page.icon}<span class="me-1" aria-hidden="true">{page.icon}</span>{/if}{page.title}
                </a>
              </li>
            {/each}
          </ul>
        </nav>
      {/if}
    {/if}
    {#each pages as page (page.id)}
      <section class="wiki-print-page mb-8" id={printAnchor(page.id)}>
        <svelte:element this={heading(multiple ? page.depth + 1 : 0)} class="mb-3 break-words text-2xl font-bold">
          {#if page.icon}<span class="me-1" aria-hidden="true">{page.icon}</span>{/if}{page.title}
        </svelte:element>
        {#if page.bodyHtml}
          <div data-print-body={page.id}>
            <RichText html={page.bodyHtml} />
          </div>
        {/if}
        {#if includeComments && comments?.[page.id]?.length}
          <section class="wiki-print-comments mt-6 border-t border-gray-400 pt-3" data-testid="wiki-print-comments">
            <h3 class="mb-2 font-semibold">{$LL.comments()}</h3>
            {#each comments[page.id] as comment (comment.id)}
              <div class="mb-3 {comment.reply ? 'ms-6' : ''}">
                <p class="text-sm text-gray-600">
                  {comment.userName} · {when(comment.createdAt)}{comment.resolved ? ` · ${$LL.wikiPrintResolved()}` : ''}
                </p>
                <RichText html={comment.html} />
              </div>
            {/each}
          </section>
        {/if}
      </section>
    {/each}
  </div>
</div>
