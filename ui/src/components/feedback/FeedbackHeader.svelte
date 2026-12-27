<script lang="ts">
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import type { FeedbackPublicPortal } from '../../types/feedback';

  interface Props {
    portal: FeedbackPublicPortal;
    active: 'ideas' | 'whats-new';
  }

  let { portal, active }: Props = $props();

  const base = $derived(`${appRoutes.feedbackPortal}/${encodeURIComponent(portal.slug)}`);
  const tabs = $derived([
    { key: 'ideas', label: $LL.feedbackIdeas(), href: base },
    { key: 'whats-new', label: $LL.feedbackWhatsNew(), href: `${base}/whats-new` },
  ]);
</script>

<header class="mb-6">
  <h1 class="break-words font-rajdhani text-3xl font-semibold dark:text-white" dir="auto">
    {portal.title || portal.projectName}
  </h1>
  {#if portal.title}
    <p class="text-gray-500 dark:text-gray-400" dir="auto">{portal.projectName}</p>
  {/if}
  {#if portal.description}
    <p class="mt-2 whitespace-pre-line break-words" dir="auto">{portal.description}</p>
  {/if}
  <!-- there is nothing new to tell until release notes are published -->
  {#if portal.hasReleaseNotes || active === 'whats-new'}
    <nav class="mt-4 flex gap-4 border-b border-gray-300 dark:border-gray-700" data-testid="feedback-tabs">
      {#each tabs as tab (tab.key)}
        <a
          href={tab.href}
          aria-current={tab.key === active ? 'page' : undefined}
          class="-mb-px rounded-t border-b-4 px-1 pb-2 font-semibold {tab.key === active
            ? 'border-indigo-600 text-indigo-700 dark:border-yellow-thunder dark:text-yellow-thunder'
            : 'border-transparent text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-200'}"
        >
          {tab.label}
        </a>
      {/each}
    </nav>
  {/if}
</header>
