<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';

  import type { AffinityTurn, PokerUser } from '../../types/poker';

  interface Props {
    turn: AffinityTurn;
    users: Array<PokerUser>;
    userId: string;
    isFacilitator: boolean;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { turn, users, userId, isFacilitator, sendSocketEvent }: Props = $props();

  let mine = $derived(turn.userId === userId);
  let name = $derived(users.find(u => u.id === turn.userId)?.name ?? '');
</script>

<div
  class="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800"
>
  <p class="text-lg font-semibold dark:text-white" role="status" data-testid="affinity-turn">
    {#if turn.userId === ''}
      {$LL.affinityNobodysTurn()}
    {:else if mine}
      {$LL.affinityYourTurn()}
    {:else}
      {$LL.affinityTurnOf({ name })}
    {/if}
  </p>
  <div class="flex gap-2">
    {#if mine}
      <HollowButton color="blue" onClick={() => sendSocketEvent('affinity_pass', '')} testid="affinity-pass">
        {$LL.affinityPass()}
      </HollowButton>
    {/if}
    {#if isFacilitator && turn.userId !== ''}
      <HollowButton color="orange" onClick={() => sendSocketEvent('affinity_skip', JSON.stringify({ userId: turn.userId }))} testid="affinity-skip">
        {$LL.affinitySkip()}
      </HollowButton>
    {/if}
  </div>
</div>
