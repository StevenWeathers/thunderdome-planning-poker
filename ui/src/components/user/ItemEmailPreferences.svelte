<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { AppConfig } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    userId: string;
  }

  type Preferences = {
    assigned: boolean;
    mentioned: boolean;
    watched: boolean;
    replies: boolean;
    roadmaps: boolean;
    wiki: boolean;
    wikiAutoWatch: boolean;
    retros: boolean;
    sprintReviews: boolean;
    digests: boolean;
  };

  let { xfetch, notifications, userId }: Props = $props();

  let preferences = $state<Preferences | null>(null);

  // the work item emails can be off while the team digests are on, which only need email
  const showItemChoices = $derived(AppConfig.ItemEmailNotifications !== false);

  // the order they are listed in, by the feature they are about
  const groups = [
    {
      title: () => $LL.itemEmailGroupWork(),
      choices: [
        { key: 'assigned', label: () => $LL.itemEmailAssigned() },
        { key: 'mentioned', label: () => $LL.itemEmailMentioned() },
        { key: 'replies', label: () => $LL.itemEmailReplies() },
        { key: 'watched', label: () => $LL.itemEmailWatched() },
        { key: 'roadmaps', label: () => $LL.itemEmailRoadmaps() },
      ],
    },
    {
      title: () => $LL.itemEmailGroupWiki(),
      choices: [
        { key: 'wiki', label: () => $LL.itemEmailWiki() },
        { key: 'wikiAutoWatch', label: () => $LL.itemEmailWikiAutoWatch() },
      ],
    },
    {
      title: () => $LL.itemEmailGroupRetros(),
      choices: [{ key: 'retros', label: () => $LL.itemEmailRetros() }],
    },
    {
      title: () => $LL.itemEmailGroupSprintReviews(),
      choices: [{ key: 'sprintReviews', label: () => $LL.itemEmailSprintReviews() }],
    },
    {
      title: () => $LL.itemEmailGroupDigests(),
      choices: [{ key: 'digests', label: () => $LL.itemEmailDigests() }],
    },
  ] as const;
  const visibleGroups = $derived(
    groups.filter(group =>
      group.choices.some(choice => choice.key === 'digests') ? AppConfig.TeamDigests : showItemChoices,
    ),
  );

  function save(key: keyof Preferences, checked: boolean) {
    if (!preferences) {
      return;
    }
    const previous = preferences;
    const body = { ...previous, [key]: checked };
    preferences = body;

    xfetch(`/api/users/${userId}/notifications/email-preferences`, { method: 'PUT', body })
      .then(res => res.json())
      .then(() => {
        notifications.success($LL.itemEmailSaved());
      })
      .catch(() => {
        preferences = previous;
        notifications.danger($LL.itemEmailSaveError());
      });
  }

  onMount(() => {
    xfetch(`/api/users/${userId}/notifications/email-preferences`)
      .then(res => res.json())
      .then(result => {
        preferences = result.data;
      })
      .catch(() => {
        notifications.danger($LL.itemEmailLoadError());
      });
  });
</script>

<div class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4 md:p-6 mb-4" data-testid="item-email-preferences">
  <h2 class="font-semibold font-rajdhani uppercase text-xl mb-2 dark:text-white">{$LL.itemEmailTitle()}</h2>
  <p class="text-sm text-gray-600 dark:text-gray-400 mb-4">{$LL.itemEmailDescription()}</p>

  {#if preferences}
    <div class="space-y-5">
      {#each visibleGroups as group (group.title())}
        <fieldset class="space-y-3">
          <legend class="font-semibold text-gray-800 dark:text-gray-200 mb-2">{group.title()}</legend>
          {#each group.choices as choice (choice.key)}  
          <label class="flex items-center cursor-pointer select-none" for={`item-email-${choice.key}`}>
            <input
              type="checkbox"
              id={`item-email-${choice.key}`}
              name={`item-email-${choice.key}`}
              class="w-5 h-5 rounded border-2 border-indigo-400 accent-indigo-600 dark:bg-gray-800"
              checked={preferences[choice.key]}
              onchange={event => save(choice.key, event.currentTarget.checked)}
            />
            <span class="ms-2 font-medium text-gray-700 dark:text-gray-300">{choice.label()}</span>
          </label>
          {/each}
        </fieldset>
      {/each}
    </div>
  {/if}
</div>
