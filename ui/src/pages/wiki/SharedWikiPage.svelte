<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import RichText from '../../components/workitem/RichText.svelte';
  import PageContents from '../../components/wiki/PageContents.svelte';
  import { hasBlock, renderWikiBlocks } from '../../components/wiki/wikiBlocks';
  import { embedFrames } from '../../components/wiki/embeds';
  import type { WikiEmbed } from '../../types/wiki';
  import { COVER_COLORS } from '../../components/wiki/covers';
  import { appRoutes } from '../../config';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';

  interface SharedPage {
    id: string;
    rootId: string;
    title: string;
    icon: string;
    cover: string;
    bodyHtml: string;
    /** where each embed of content from another service is shown from, those the instance allows */
    embeds?: WikiEmbed[];
    updatedAt: string;
    /** the pages a link with sub pages covers, the page of the link first; empty for a link to one page */
    tree: { id: string; parentId: string | null; title: string; icon: string }[];
  }

  interface Props {
    xfetch: ApiClient;
    /** the share token, from the link */
    token: string;
    /** the sub page being read, none for the page of the link */
    pageId?: string;
  }

  let { xfetch, token, pageId = undefined }: Props = $props();

  let shared = $state.raw<SharedPage | null>(null);
  let missing = $state(false);
  let body = $state<HTMLDivElement>();
  // the blocks of the page laid out as it is shown, and put back with it
  $effect(() => {
    if (body && shared?.bodyHtml) {
      const stopBlocks = renderWikiBlocks(body);
      const stopFrames = embedFrames(body, shared.embeds ?? []);

      return () => {
        stopFrames();
        stopBlocks();
      };
    }
  });

  // what is read again when the link moves to another page of the tree
  $effect(() => {
    const url = `/api/shared/wiki-pages/${encodeURIComponent(token)}${pageId ? `/pages/${encodeURIComponent(pageId)}` : ''}`;
    let current = true;
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        if (current) {
          shared = result.data;
          missing = false;
        }
      })
      .catch(() => {
        if (current) {
          shared = null;
          missing = true;
        }
      });

    return () => (current = false);
  });

  const pageHref = (page: { id: string }) =>
    `${appRoutes.sharedWikiPage}/${encodeURIComponent(token)}${page.id === shared?.rootId ? '' : `/${page.id}`}`;

  // the pages in the order of the tree, each with how far in it is
  const outline = $derived.by(() => {
    const tree = shared?.tree ?? [];
    const children = new Map<string | null, SharedPage['tree']>();
    for (const page of tree) {
      const key = page.id === shared?.rootId ? null : page.parentId;
      children.set(key, [...(children.get(key) ?? []), page]);
    }
    const rows: { page: SharedPage['tree'][number]; depth: number }[] = [];
    const walk = (parent: string | null, depth: number) => {
      for (const page of children.get(parent) ?? []) {
        rows.push({ page, depth });
        walk(page.id, depth + 1);
      }
    };
    walk(null, 0);

    return rows;
  });
</script>

<svelte:head>
  <title>{shared?.title ?? $LL.wiki()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PageLayout>
  {#if shared}
    <div class="mx-auto flex max-w-6xl flex-col gap-6 md:flex-row">
      {#if outline.length > 1}
        <nav
          class="shrink-0 text-sm text-gray-800 md:w-64 dark:text-gray-200"
          aria-label={$LL.wikiSharePages()}
          data-testid="shared-wiki-tree"
        >
          <ul class="space-y-1">
            {#each outline as { page, depth } (page.id)}
              <li style="padding-inline-start: {depth}rem">
                <a
                  href={pageHref(page)}
                  class="block break-words rounded px-2 py-1 hover:bg-gray-100 dark:hover:bg-gray-700 {page.id === shared.id
                    ? 'bg-gray-100 font-semibold dark:bg-gray-700'
                    : 'text-blue-600 dark:text-sky-400'}"
                  aria-current={page.id === shared.id ? 'page' : undefined}
                >
                  {#if page.icon}<span class="me-1" aria-hidden="true">{page.icon}</span>{/if}{page.title}
                </a>
              </li>
            {/each}
          </ul>
        </nav>
      {/if}
      <article class="min-w-0 max-w-4xl flex-1 text-gray-800 dark:text-gray-200" data-testid="shared-wiki-page">
        {#if shared.cover.startsWith('color:')}
          <div
            class="mb-4 h-32 w-full rounded-lg"
            style="background: {COVER_COLORS[shared.cover.slice('color:'.length)]}"
          ></div>
        {:else if shared.cover}
          <img src={shared.cover} alt="" class="mb-4 h-48 w-full rounded-lg object-cover" />
        {/if}
        <h1 class="mb-1 break-words text-3xl font-semibold dark:text-white">
          {#if shared.icon}<span class="me-2" aria-hidden="true">{shared.icon}</span>{/if}{shared.title}
        </h1>
        <p class="mb-6 text-sm text-gray-500 dark:text-gray-400">
          {$LL.wikiShareUpdated({ date: new Date(shared.updatedAt).toLocaleDateString($locale) })}
        </p>
        {#if !hasBlock(shared.bodyHtml, 'toc')}
          <PageContents root={body} html={shared.bodyHtml} />
        {/if}
        <div bind:this={body}>
          <RichText html={shared.bodyHtml} testid="shared-wiki-body" />
        </div>
      </article>
    </div>
  {:else if missing}
    <p class="text-center text-gray-600 dark:text-gray-400" data-testid="shared-wiki-missing">
      {$LL.wikiShareMissing()}
    </p>
  {/if}
</PageLayout>
