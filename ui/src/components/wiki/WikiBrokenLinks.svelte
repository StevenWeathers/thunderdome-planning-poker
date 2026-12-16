<script lang="ts">
  import { onMount } from 'svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiBrokenLink } from '../../types/wiki';

  // The links in a wiki's pages whose page, work item, retro, storyboard or poker game was deleted, so that they can
  // be fixed. A link to something the reader can't open isn't broken, and isn't listed.
  interface Props {
    /** the API of the wiki, such as /api/projects/{id}/wiki */
    wikiPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { wikiPath, basePath, xfetch, notifications }: Props = $props();

  let rows = $state<WikiBrokenLink[] | null>(null);

  onMount(() => {
    xfetch(`${wikiPath}/links/broken`)
      .then(res => res.json())
      .then(result => (rows = result.data))
      .catch(() => notifications.danger($LL.wikiBrokenLinksError()));
  });

  const kindNames = $derived({
    page: $LL.wikiBrokenColPage(),
    item: $LL.linkKindItem(),
    retro: $LL.linkKindRetro(),
    storyboard: $LL.linkKindStoryboard(),
    game: $LL.linkKindGame(),
  } as Record<string, string>);
</script>

<section data-testid="wiki-broken-links" aria-label={$LL.wikiBrokenLinks()}>
  <h2 class="mb-1 text-2xl font-semibold dark:text-white">{$LL.wikiBrokenLinks()}</h2>
  <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.wikiBrokenLinksHint()}</p>

  {#if rows === null}
    <p class="text-gray-500 dark:text-gray-400">…</p>
  {:else if rows.length === 0}
    <p class="text-gray-500 dark:text-gray-400" data-testid="wiki-broken-none">{$LL.wikiBrokenLinksNone()}</p>
  {:else}
    <div class="overflow-x-auto">
      <table class="w-full text-start">
        <thead>
          <tr class="border-b border-gray-300 text-start dark:border-gray-700">
            <th class="px-2 py-1 text-start">{$LL.wikiBrokenColPage()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiBrokenColLink()}</th>
            <th class="px-2 py-1 text-start">{$LL.wikiBrokenColTarget()}</th>
          </tr>
        </thead>
        <tbody>
          {#each rows as row (`${row.pageId}-${row.kind}-${row.id}`)}
            <tr class="border-b border-gray-200 dark:border-gray-800" data-testid="wiki-broken-row">
              <td class="px-2 py-1">
                <a class="text-blue-600 hover:underline dark:text-sky-400" href="{basePath}/{row.pageId}">
                  {row.pageTitle}
                </a>
              </td>
              <td class="px-2 py-1">{row.text}</td>
              <td class="px-2 py-1">{kindNames[row.kind] ?? row.kind}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</section>
