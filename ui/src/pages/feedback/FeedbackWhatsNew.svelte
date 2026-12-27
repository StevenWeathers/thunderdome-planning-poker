<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import FeedbackHeader from '../../components/feedback/FeedbackHeader.svelte';
  import FeedbackStatusBadge from '../../components/feedback/FeedbackStatusBadge.svelte';
  import RichText from '../../components/workitem/RichText.svelte';
  import { appRoutes } from '../../config';
  import { untrack } from 'svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { FeedbackPublicPortal, FeedbackReleaseNotes } from '../../types/feedback';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the address of the portal, from the link */
    slug: string;
    /** the one release to show, all of them when not given */
    releaseId?: string;
  }

  let { xfetch, notifications, slug, releaseId = '' }: Props = $props();

  const pageSize = 10;
  const prefix = $derived(`/api/shared/feedback/${encodeURIComponent(slug)}`);
  const listLink = $derived(`${appRoutes.feedbackPortal}/${encodeURIComponent(slug)}/whats-new`);

  let portal = $state<FeedbackPublicPortal | null>(null);
  let entries = $state<FeedbackReleaseNotes[]>([]);
  let total = $state(0);
  let loading = $state(true);
  let missing = $state(false);

  // a slower, older response must not replace a newer one
  let request = 0;

  const dateText = (iso: string) => new Intl.DateTimeFormat($locale, { dateStyle: 'medium' }).format(new Date(iso));
  const data = (path: string) =>
    xfetch(path)
      .then(res => res.json())
      .then(result => result.data);

  function loadMore() {
    const current = request;
    loading = true;
    data(`${prefix}/release-notes?limit=${pageSize}&offset=${entries.length}`)
      .then(page => {
        if (current === request) {
          // notes published in the meantime shift the pages, which would repeat an entry
          const shown = new Set(entries.map(entry => entry.releaseId));
          entries = [...entries, ...page.entries.filter((entry: (typeof entries)[number]) => !shown.has(entry.releaseId))];
          total = page.total;
        }
      })
      .catch(() => notifications.danger($LL.releaseNotesLoadError()))
      .finally(() => {
        if (current === request) {
          loading = false;
        }
      });
  }

  function load() {
    const current = ++request;
    loading = true;
    missing = false;
    entries = [];

    data(prefix)
      .then(async result => {
        const found = releaseId
          ? { entries: [await data(`${prefix}/release-notes/${releaseId}`)], total: 1 }
          : await data(`${prefix}/release-notes?limit=${pageSize}&offset=0`);
        if (current === request) {
          portal = result;
          ({ entries, total } = found);
        }
      })
      .catch(() => {
        if (current === request) {
          missing = true;
        }
      })
      .finally(() => {
        if (current === request) {
          loading = false;
        }
      });
  }

  // the router keeps the page when going between the list and one entry
  $effect(() => {
    void prefix;
    void releaseId;
    untrack(load);
  });

  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
</script>

<svelte:head>
  <title>{releaseId && entries[0] ? entries[0].title : $LL.feedbackWhatsNew()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PageLayout>
  <div class="mx-auto max-w-4xl text-gray-800 dark:text-gray-200">
    {#if missing}
      <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="feedback-notes-missing">
        {$LL.feedbackReleaseNotesNotFound()}
      </p>
      <p class="text-center"><a class={linkClass} href={listLink}>{$LL.feedbackWhatsNew()}</a></p>
    {:else if portal}
      <FeedbackHeader {portal} active="whats-new" />

      {#if releaseId}
        <p class="mb-4"><a class={linkClass} href={listLink}>{$LL.feedbackAllReleases()}</a></p>
      {/if}
      {#if !entries.length && !loading}
        <p class="py-6 text-center text-gray-600 dark:text-gray-400">{$LL.feedbackNoReleaseNotes()}</p>
      {/if}

      {#each entries as entry (entry.releaseId)}
        <article class="mb-4 rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="feedback-release">
          <h2 class="break-words font-rajdhani text-2xl font-semibold dark:text-white" dir="auto">
            <a class="hover:underline" href="{listLink}/{entry.releaseId}">{entry.title}</a>
          </h2>
          <p class="mb-3 text-sm text-gray-500 dark:text-gray-400">{dateText(entry.releasedAt)}</p>
          <RichText html={entry.body} />
          {#if entry.ideas.length}
            <h3 class="mb-2 mt-4 font-semibold dark:text-white">{$LL.feedbackReleaseIdeas()}</h3>
            <ul class="space-y-1">
              {#each entry.ideas as idea (idea.id)}
                <li class="flex flex-wrap items-center gap-2">
                  <span class="break-words" dir="auto">{idea.title}</span>
                  <FeedbackStatusBadge status={idea.status} />
                </li>
              {/each}
            </ul>
          {/if}
        </article>
      {/each}

      {#if entries.length < total}
        <div class="mt-4 text-center">
          <SolidButton color="blue" disabled={loading} testid="feedback-more" onClick={loadMore}>
            {$LL.feedbackLoadMore()}
          </SolidButton>
        </div>
      {/if}
    {/if}
  </div>
</PageLayout>
