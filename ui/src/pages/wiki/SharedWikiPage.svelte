<script lang="ts">
  import { onMount } from 'svelte';
  import PageLayout from '../../components/PageLayout.svelte';
  import RichText from '../../components/workitem/RichText.svelte';
  import PageContents from '../../components/wiki/PageContents.svelte';
  import { COVER_COLORS } from '../../components/wiki/covers';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';

  interface SharedPage {
    title: string;
    icon: string;
    cover: string;
    bodyHtml: string;
    updatedAt: string;
  }

  interface Props {
    xfetch: ApiClient;
    /** the share token, from the link */
    token: string;
  }

  let { xfetch, token }: Props = $props();

  let shared = $state.raw<SharedPage | null>(null);
  let missing = $state(false);
  let body = $state<HTMLDivElement>();

  onMount(() => {
    xfetch(`/api/shared/wiki-pages/${encodeURIComponent(token)}`)
      .then(res => res.json())
      .then(result => (shared = result.data))
      .catch(() => (missing = true));
  });
</script>

<svelte:head>
  <title>{shared?.title ?? $LL.wiki()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PageLayout>
  {#if shared}
    <article class="mx-auto max-w-4xl text-gray-800 dark:text-gray-200" data-testid="shared-wiki-page">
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
      <PageContents root={body} html={shared.bodyHtml} />
      <div bind:this={body}>
        <RichText html={shared.bodyHtml} testid="shared-wiki-body" />
      </div>
    </article>
  {:else if missing}
    <p class="text-center text-gray-600 dark:text-gray-400" data-testid="shared-wiki-missing">
      {$LL.wikiShareMissing()}
    </p>
  {/if}
</PageLayout>
