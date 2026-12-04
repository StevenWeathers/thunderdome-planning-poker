<script lang="ts">
  import { untrack } from 'svelte';
  import { GitCommitHorizontal, GitPullRequest } from '@lucide/svelte';
  import { formatAge } from '../../dateUtils';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemCodeLink } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads the commits and pull requests again */
    version?: string;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '' }: Props = $props();

  let links = $state<ItemCodeLink[]>([]);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;

    xfetch(`${projectPrefix}/items/${itemId}/code-links`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          links = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemCodeLinkLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  const statusNames = $derived<Record<string, string>>({
    open: $LL.workItemCodeLinkOpen(),
    merged: $LL.workItemCodeLinkMerged(),
    closed: $LL.workItemCodeLinkClosed(),
  });

  const statusColors: Record<string, string> = {
    open: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    merged: 'bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-200',
    closed: 'bg-gray-200 text-gray-800 dark:bg-gray-700 dark:text-gray-200',
  };

  // a commit is told by the start of its hash, a pull request by its number
  function reference(link: ItemCodeLink) {
    return link.kind === 'commit' ? link.reference.slice(0, 7) : `#${link.reference}`;
  }
</script>

{#if links.length}
  <section class="mt-8" aria-labelledby="item-code-links" data-testid="item-code-links">
    <h2 id="item-code-links" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.workItemCodeLinks()}
    </h2>

    <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
      {#each links as link (link.id)}
        <li class="flex items-center gap-3 py-2" data-testid="item-code-link">
          {#if link.kind === 'commit'}
            <GitCommitHorizontal class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
          {:else}
            <GitPullRequest class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
          {/if}
          <div class="min-w-0 flex-1 break-words">
            <!-- a new tab that can't reach this page, and doesn't tell the host where it was followed from -->
            <a
              class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href={link.url}
              target="_blank"
              rel="noopener noreferrer nofollow"
              dir="auto"
            >
              {link.title}
            </a>
            <div class="text-sm text-gray-500 dark:text-gray-400">
              <span class="sr-only">
                {link.kind === 'commit' ? $LL.workItemCodeLinkCommit() : $LL.workItemCodeLinkPullRequest()}
              </span>
              {#if link.repository}
                <span class="break-all" dir="ltr">{link.repository}</span>
              {/if}
              <span class="font-mono" dir="ltr">{reference(link)}</span>
              {#if link.author}
                <span aria-hidden="true">·</span>
                <span dir="auto">{link.author}</span>
              {/if}
              <span aria-hidden="true">·</span>
              <time datetime={link.updatedAt} title={new Date(link.updatedAt).toLocaleString()}>
                {formatAge(link.updatedAt, $locale)}
              </time>
            </div>
          </div>
          {#if link.status}
            <span
              class="shrink-0 rounded px-2 py-0.5 text-xs font-semibold uppercase {statusColors[link.status] ?? ''}"
              data-testid="item-code-link-status"
            >
              {statusNames[link.status] ?? link.status}
            </span>
          {/if}
        </li>
      {/each}
    </ul>
  </section>
{/if}
