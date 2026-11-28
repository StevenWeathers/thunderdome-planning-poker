<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { parseDeadline, voterProgress } from './asyncVoting';

  import type { PokerStory, PokerUser } from '../../types/poker';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    phase: string;
    plans: Array<PokerStory>;
    users: Array<PokerUser>;
    sendSocketEvent: (type: string, value: string) => void;
    notifications: NotificationService;
  }

  let { phase, plans, users, sendSocketEvent, notifications }: Props = $props();

  let deadlineInput = $state('');
  let progress = $derived(voterProgress(plans, users));
  let finished = $derived(progress.filter(p => plans.length > 0 && p.voted === plans.length).length);

  function sendDeadline(type: 'start_async_voting' | 'update_voting_deadline') {
    const deadline = parseDeadline(deadlineInput);
    if (deadline === undefined) {
      notifications.danger($LL.asyncDeadlineInPast());
      return;
    }
    sendSocketEvent(type, JSON.stringify({ deadline }));
    deadlineInput = '';
  }
</script>

<div class="p-4 space-y-3 dark:text-gray-300" data-testid="async-controls">
  {#if phase === 'voting'}
    <div data-testid="async-progress">
      <h4 class="font-bold">{$LL.asyncProgress()}</h4>
      <p>{$LL.asyncParticipantsFinished({ finished, total: progress.length })}</p>
      <ul>
        {#each progress as voter (voter.id)}
          <li class="flex justify-between gap-2" data-testid="async-progress-user" data-userid={voter.id}>
            <span class="truncate">{voter.name}</span>
            <span>{voter.voted} / {plans.length}</span>
          </li>
        {/each}
      </ul>
    </div>
  {/if}

  <div>
    <label class="block text-sm font-bold mb-1" for="votingDeadline">{$LL.asyncDeadlineOptional()}</label>
    <TextInput type="datetime-local" id="votingDeadline" name="votingDeadline" bind:value={deadlineInput} />
  </div>

  {#if phase === 'voting'}
    <HollowButton color="blue" fullWidth onClick={() => sendDeadline('update_voting_deadline')} testid="async-deadline">
      {$LL.asyncDeadlineUpdate()}
    </HollowButton>
    <SolidButton
      additionalClasses="w-full"
      onClick={() => sendSocketEvent('end_async_voting', '')}
      testid="async-close"
    >
      {$LL.asyncCloseVoting()}
    </SolidButton>
  {:else}
    <SolidButton
      additionalClasses="w-full"
      color={phase === 'setup' ? 'green' : 'blue'}
      disabled={plans.length === 0}
      onClick={() => sendDeadline('start_async_voting')}
      testid="async-open"
    >
      {phase === 'setup' ? $LL.asyncOpenVoting() : $LL.asyncReopenVoting()}
    </SolidButton>
    {#if plans.length === 0}
      <p class="text-sm">{$LL.asyncNoStories()}</p>
    {/if}
  {/if}
</div>
