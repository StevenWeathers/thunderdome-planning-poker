<script lang="ts">
  import { onMount } from 'svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { formatDuration, parseDuration } from '../workitem/worklogTime';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TimeCategory, TimeSuggestion } from '../../types/timeentry';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** the categories that take time, to log it against */
    categories: TimeCategory[];
    /** called once time was logged, so the list of time can be read again */
    onconfirmed?: () => void;
  }

  let { xfetch, notifications, projectId, categories, onconfirmed }: Props = $props();

  const maxMinutes = 1440;

  let suggestions = $state<TimeSuggestion[]>([]);
  // what is chosen or typed for each source, when it isn't what was suggested
  let chosenCategory = $state<Record<string, string>>({});
  let typedMinutes = $state<Record<string, string>>({});
  let busy = $state(false);

  const key = (item: TimeSuggestion) => `${item.sourceType}/${item.sourceId}`;
  const category = (item: TimeSuggestion) => chosenCategory[key(item)] ?? item.categoryId;
  const typed = (item: TimeSuggestion) =>
    typedMinutes[key(item)] ?? (item.minutes === null ? '' : formatDuration(item.minutes));
  const minutes = (item: TimeSuggestion) => parseDuration(typed(item));
  const ready = (item: TimeSuggestion) => {
    const value = minutes(item);
    return value !== null && value <= maxMinutes && categories.some(other => other.id === category(item));
  };
  const sourceLabel = (item: TimeSuggestion) =>
    ({ POKER: $LL.timeSourcePoker(), RETRO: $LL.timeSourceRetro(), STORYBOARD: $LL.timeSourceStoryboard() })[
      item.sourceType
    ];
  const ended = (item: TimeSuggestion) =>
    new Date(item.endedAt).toLocaleString($locale, { dateStyle: 'medium', timeStyle: 'short' });

  function load() {
    xfetch(`/api/projects/${projectId}/time-suggestions`)
      .then(res => res.json())
      .then(result => {
        suggestions = Array.isArray(result.data) ? result.data : [];
      })
      .catch(() => notifications.danger($LL.timeSuggestionsLoadError()));
  }

  function answer(item: TimeSuggestion, action: 'confirm' | 'dismiss') {
    busy = true;
    const body = action === 'confirm' ? { categoryId: category(item), minutes: minutes(item) } : undefined;

    xfetch(`/api/projects/${projectId}/time-suggestions/${item.sourceType.toLowerCase()}/${item.sourceId}/${action}`, {
      method: 'POST',
      body,
    })
      .then(() => {
        suggestions = suggestions.filter(other => key(other) !== key(item));
        notifications.success(action === 'confirm' ? $LL.ceremonyConfirmed() : $LL.timeSuggestionDismissed());
        if (action === 'confirm') {
          onconfirmed?.();
        }
      })
      .catch(async error => {
        const code = await apiErrorCode(error);
        if (code === 'TIME_SUGGESTION_NOT_FOUND') {
          notifications.danger($LL.timeSuggestionGone());
          load();
        } else if (code === 'TIME_CATEGORY_ARCHIVED') {
          notifications.danger($LL.projectTimeCategoryArchivedError());
        } else {
          notifications.danger($LL.ceremonyAnswerError());
        }
      })
      .finally(() => (busy = false));
  }

  onMount(load);
</script>

{#if suggestions.length}
  <section class="mb-6 rounded-lg bg-white dark:bg-gray-800 shadow p-4" data-testid="time-suggestions">
    <h2 class="mb-1 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.timeSuggestionsTitle()}</h2>
    <p class="mb-3 text-gray-700 dark:text-gray-300">{$LL.timeSuggestionsDescription()}</p>
    <ul class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each suggestions as item (key(item))}
        <li class="flex flex-wrap items-center justify-between gap-3 py-3" data-testid="time-suggestion">
          <div class="min-w-0">
            <span class="font-semibold dark:text-white">{item.name || sourceLabel(item)}</span>
            <p class="text-sm text-gray-600 dark:text-gray-400">{sourceLabel(item)} · {ended(item)}</p>
            {#if item.ceremonyId}
              <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="suggestion-ceremony">
                {$LL.timeSuggestionCeremony({ title: item.ceremonyTitle })}
              </p>
            {/if}
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <label class="sr-only" for="suggestion-category-{key(item)}">{$LL.projectTimeCategory()}</label>
            <SelectInput
              id="suggestion-category-{key(item)}"
              value={category(item)}
              onchange={(event: Event) => (chosenCategory[key(item)] = (event.target as HTMLSelectElement).value)}
            >
              <option value="" disabled>{$LL.projectTimeCategory()}</option>
              {#each categories as option (option.id)}
                <option value={option.id}>{option.name}</option>
              {/each}
            </SelectInput>
            <label class="sr-only" for="suggestion-minutes-{key(item)}">{$LL.ceremonyPendingMinutes()}</label>
            <TextInput
              id="suggestion-minutes-{key(item)}"
              class="w-24"
              placeholder="30m"
              value={typed(item)}
              oninput={(event: Event) => (typedMinutes[key(item)] = (event.target as HTMLInputElement).value)}
            />
            <SolidButton onClick={() => answer(item, 'confirm')} disabled={busy || !ready(item)} testid="suggestion-confirm">
              {$LL.ceremonyConfirm()}
            </SolidButton>
            <HollowButton onClick={() => answer(item, 'dismiss')} disabled={busy} testid="suggestion-dismiss">
              {$LL.timeSuggestionDismiss()}
            </HollowButton>
          </div>
        </li>
      {/each}
    </ul>
  </section>
{/if}
