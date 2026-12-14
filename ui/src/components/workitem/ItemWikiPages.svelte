<script lang="ts">
  import { untrack } from 'svelte';
  import { BookOpen } from '@lucide/svelte';
  import { wikiPagePath } from '../wiki/wikiPath';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiItemPage } from '../../types/wiki';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
  }

  let { xfetch, notifications, projectPrefix, itemId }: Props = $props();

  let pages = $state<WikiItemPage[]>([]);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;
    pages = [];

    xfetch(`${projectPrefix}/items/${itemId}/wiki-pages`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          pages = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.wikiLoadError());
      });
  }

  $effect(() => {
    itemId;
    untrack(load);
  });
</script>

<!-- nothing is shown for an item no page names, which most are -->
{#if pages.length}
  <section class="mt-8" data-testid="item-wiki-pages" aria-labelledby="item-wiki-pages-heading">
    <h2 id="item-wiki-pages-heading" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.workItemWikiPages()}
    </h2>
    <ul class="space-y-1">
      {#each pages as page (page.id)}
        <li class="flex items-center gap-2">
          <BookOpen class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
          <a
            class="min-w-0 break-words text-blue-600 hover:underline dark:text-sky-400"
            href={wikiPagePath(page, page.id)}
          >
            {page.title}
          </a>
        </li>
      {/each}
    </ul>
  </section>
{/if}
