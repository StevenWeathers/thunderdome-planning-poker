<script lang="ts">
  import { onDestroy, untrack } from 'svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { EstimateField, StoryEstimate } from '../../types/integration';

  interface Props {
    gameId: string;
    /** the game's stories and their points, which also says when to look again */
    stories: { id: string; points: string }[];
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { gameId, stories, xfetch, notifications }: Props = $props();

  const nonEstimates = ['', '?', '☕️', '☕'];
  const pollMs = 3000;

  let enabled = $state(false);
  let estimates = $state<StoryEstimate[]>([]);
  // the story whose field is being chosen
  let choosing = $state('');
  let fields = $state<EstimateField[]>([]);
  let fieldId = $state('');
  let timer: ReturnType<typeof setTimeout> | undefined;
  let destroyed = false;

  const pointsOf = $derived(new Map(stories.map(story => [story.id, story.points])));
  const changes = $derived(stories.map(story => `${story.id}:${story.points}`).join(','));
  const path = () => `/api/battles/${gameId}/estimate-sync`;
  const sending = (estimate: StoryEstimate) => estimate.state === 'pending' || estimate.state === 'running';

  function load() {
    clearTimeout(timer);
    xfetch(path())
      .then(res => res.json())
      .then(result => {
        if (destroyed) {
          return;
        }
        enabled = result.data.enabled;
        estimates = result.data.stories ?? [];
        clearTimeout(timer);
        if (estimates.some(sending)) {
          timer = setTimeout(load, pollMs);
        }
      })
      .catch(() => notifications.danger($LL.estimateSyncError()));
  }

  const fail = async (error: unknown) => notifications.danger(await connectionErrorMessage(error, $LL));

  function setEnabled(value: boolean) {
    xfetch(path(), { method: 'PUT', body: { enabled: value } })
      .catch(fail)
      .finally(load);
  }

  function send(storyId: string) {
    return xfetch(`${path()}/stories/${storyId}/send`, { method: 'POST' })
      .catch(fail)
      .finally(load);
  }

  function chooseField(storyId: string) {
    xfetch(`${path()}/stories/${storyId}/fields`)
      .then(res => res.json())
      .then(result => {
        fields = result.data.fields;
        fieldId = result.data.chosen || (fields.find(f => f.recommended) ?? fields[0])?.id || '';
        choosing = storyId;
      })
      .catch(fail);
  }

  function useField(storyId: string) {
    xfetch(`${path()}/stories/${storyId}/field`, { method: 'PUT', body: { fieldId } })
      .then(() => {
        choosing = '';
        return send(storyId);
      })
      .catch(fail);
  }

  // a story is listed once it has points to send, or something has been recorded about sending it
  const listed = $derived(
    estimates.filter(
      estimate => estimate.state !== '' || !nonEstimates.includes(pointsOf.get(estimate.storyId) ?? ''),
    ),
  );

  // whether there are points the issue doesn't have yet
  function canSend(estimate: StoryEstimate) {
    const points = pointsOf.get(estimate.storyId) ?? '';
    if (!enabled || nonEstimates.includes(points) || sending(estimate)) {
      return false;
    }
    return estimate.state !== 'sent' || estimate.value !== points;
  }

  function describe(estimate: StoryEstimate): string {
    if (sending(estimate)) {
      return $LL.estimateStateSending();
    }
    if (estimate.state === 'sent') {
      return $LL.estimateStateSent({ value: estimate.value });
    }
    switch (estimate.reason) {
      case '':
        return $LL.estimateStateNotSent();
      case 'no_connection':
        return $LL.estimateReasonNoConnection();
      case 'read_only':
        return $LL.estimateReasonReadOnly();
      case 'reconnect':
        return $LL.estimateReasonReconnect();
      case 'subscription':
        return $LL.connectionErrorSubscription();
      case 'unsupported_value':
        return $LL.estimateReasonValue();
      case 'needs_field':
        return $LL.estimateReasonNeedsField();
      case 'no_field':
        return $LL.estimateReasonNoField();
      case 'refused':
        return $LL.estimateReasonRefused({ message: estimate.detail });
      case 'disabled':
        return $LL.estimateReasonDisabled();
      case 'discarded':
        return $LL.estimateReasonDiscarded();
      case 'address_not_allowed':
        return $LL.connectionErrorAddressNotAllowed();
      default:
        return $LL.estimateReasonFailed();
    }
  }

  $effect(() => {
    changes;
    untrack(load);
  });

  onDestroy(() => {
    destroyed = true;
    clearTimeout(timer);
  });
</script>

{#if estimates.length > 0}
  <div class="bg-white dark:bg-gray-800 shadow-lg rounded-lg mb-4 p-4 text-start" data-testid="estimate-sync">
    <h3 class="text-xl font-semibold font-rajdhani uppercase mb-2 dark:text-white">{$LL.estimateSyncTitle()}</h3>
    <label class="flex items-start gap-2 cursor-pointer font-medium text-gray-700 dark:text-gray-300">
      <input
        type="checkbox"
        class="mt-1 w-5 h-5 rounded border-indigo-400"
        checked={enabled}
        onchange={event => setEnabled(event.currentTarget.checked)}
      />
      <span>{$LL.estimateSyncToggle()}</span>
    </label>
    <p class="text-sm text-gray-600 dark:text-gray-400 mb-2">
      {$LL.estimateSyncHint()}
      <a href="{appRoutes.profile}?tab=connections" target="_blank" class="text-blue-700 dark:text-sky-400 underline">
        {$LL.jiraImportProfileLink()}
      </a>
    </p>

    {#if enabled && listed.length === 0}
      <p class="text-sm dark:text-gray-300">{$LL.estimateSyncNonePointed()}</p>
    {:else if enabled}
      <ul class="space-y-2">
        {#each listed as estimate (estimate.storyId)}
          <li class="border-t border-gray-200 dark:border-gray-700 pt-2" data-testid="estimate-story">
            <a
              href={estimate.url}
              target="_blank"
              rel="noopener noreferrer"
              class="font-bold text-blue-700 dark:text-sky-400">{estimate.externalKey}</a
            >
            <span
              class="text-sm dark:text-gray-300"
              class:text-red-700={estimate.state === 'failed'}
              class:dark:text-red-300={estimate.state === 'failed'}
              data-testid="estimate-state"
            >
              {describe(estimate)}
            </span>
            {#if choosing === estimate.storyId}
              <div class="mt-2 space-y-2">
                <SelectInput bind:value={fieldId} aria-label={$LL.estimateFieldLabel()}>
                  {#each fields as field (field.id)}
                    <option value={field.id}>{field.name} ({field.id})</option>
                  {/each}
                </SelectInput>
                <HollowButton onClick={() => useField(estimate.storyId)} testid="estimate-use-field">
                  {$LL.estimateUseField()}
                </HollowButton>
              </div>
            {:else if canSend(estimate)}
              <div class="mt-1 flex flex-wrap gap-2">
                {#if estimate.reason === 'needs_field' || estimate.reason === 'refused'}
                  <HollowButton color="teal" onClick={() => chooseField(estimate.storyId)} testid="estimate-field">
                    {$LL.estimateChooseField()}
                  </HollowButton>
                {/if}
                <HollowButton onClick={() => send(estimate.storyId)} testid="estimate-send">
                  {$LL.estimateSend()}
                </HollowButton>
              </div>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </div>
{/if}
