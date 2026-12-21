<script lang="ts">
  import { onMount } from 'svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { labelColorClasses } from '../workitem/labelColors';
  import { formatDuration, parseDuration } from '../workitem/worklogTime';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { PendingCeremonyOccurrence } from '../../types/timeentry';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** called once time was logged, so the list of time can be read again */
    onconfirmed?: () => void;
  }

  let { xfetch, notifications, projectId, onconfirmed }: Props = $props();

  const maxMinutes = 1440;

  let pending = $state<PendingCeremonyOccurrence[]>([]);
  // what is typed for each occurrence, by ceremony and day, when it isn't the length of the ceremony
  let typed = $state<Record<string, string>>({});
  let busy = $state(false);

  const key = (item: PendingCeremonyOccurrence) => `${item.ceremonyId}/${item.date}`;
  const duration = (item: PendingCeremonyOccurrence) => typed[key(item)] ?? formatDuration(item.durationMinutes);
  const valid = (item: PendingCeremonyOccurrence) => {
    const minutes = parseDuration(duration(item));
    return minutes !== null && minutes <= maxMinutes;
  };
  const moment = (item: PendingCeremonyOccurrence) =>
    new Date(item.startsAt).toLocaleString($locale, { dateStyle: 'full', timeStyle: 'short' });

  function load() {
    xfetch(`/api/projects/${projectId}/ceremony-occurrences/pending`)
      .then(res => res.json())
      .then(result => {
        pending = Array.isArray(result.data) ? result.data : [];
      })
      .catch(() => notifications.danger($LL.ceremonyPendingLoadError()));
  }

  function answer(item: PendingCeremonyOccurrence, action: 'confirm' | 'skip') {
    busy = true;
    const body = action === 'confirm' ? { minutes: parseDuration(duration(item)) } : undefined;

    xfetch(`/api/projects/${projectId}/ceremonies/${item.ceremonyId}/occurrences/${item.date}/${action}`, {
      method: 'POST',
      body,
    })
      .then(() => {
        pending = pending.filter(other => key(other) !== key(item));
        notifications.success(action === 'confirm' ? $LL.ceremonyConfirmed() : $LL.ceremonySkipped());
        if (action === 'confirm') {
          onconfirmed?.();
        }
      })
      .catch(async error => {
        // answered somewhere else, or no longer asked about
        if ((await apiErrorCode(error)) === 'CEREMONY_OCCURRENCE_NOT_PENDING') {
          notifications.danger($LL.ceremonyNotPending());
          load();
        } else {
          notifications.danger($LL.ceremonyAnswerError());
        }
      })
      .finally(() => (busy = false));
  }

  onMount(load);
</script>

{#if pending.length}
  <section class="mb-6 rounded-lg bg-white dark:bg-gray-800 shadow p-4" data-testid="pending-ceremonies">
    <h2 class="mb-1 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.ceremonyPendingTitle()}</h2>
    <p class="mb-3 text-gray-700 dark:text-gray-300">{$LL.ceremonyPendingDescription()}</p>
    <ul class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each pending as item (key(item))}
        <li class="flex flex-wrap items-center justify-between gap-3 py-3" data-testid="pending-ceremony">
          <div class="min-w-0">
            <span class="font-semibold dark:text-white">{item.title}</span>
            <span
              class="ms-2 rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[item.categoryColor] ??
                labelColorClasses.gray}">{item.categoryName}</span
            >
            <p class="text-sm text-gray-600 dark:text-gray-400">{moment(item)}</p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <label class="sr-only" for="pending-{key(item)}">{$LL.ceremonyPendingMinutes()}</label>
            <TextInput
              id="pending-{key(item)}"
              class="w-24"
              value={duration(item)}
              oninput={(event: Event) => (typed[key(item)] = (event.target as HTMLInputElement).value)}
            />
            <SolidButton onClick={() => answer(item, 'confirm')} disabled={busy || !valid(item)} testid="pending-confirm">
              {$LL.ceremonyConfirm()}
            </SolidButton>
            <HollowButton onClick={() => answer(item, 'skip')} disabled={busy} testid="pending-skip">
              {$LL.ceremonySkip()}
            </HollowButton>
          </div>
        </li>
      {/each}
    </ul>
  </section>
{/if}
