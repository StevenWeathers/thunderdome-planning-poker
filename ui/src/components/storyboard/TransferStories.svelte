<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { StoryboardTransferTarget } from '../../types/storyboard';

  interface Props {
    storyboardId: string;
    storyIds: string[];
    xfetch: any;
    notifications: any;
    closeModal: () => void;
    /** called once stories are copied or moved, with whether they were moved */
    onTransferred?: (moved: boolean) => void;
  }

  let { storyboardId, storyIds, xfetch, notifications, closeModal, onTransferred = () => {} }: Props = $props();

  let targets: StoryboardTransferTarget[] = $state([]);
  let loaded = $state(false);
  let failed = $state(false);
  let working = $state(false);
  let move = $state(false);
  let targetId = $state('');
  let goalId = $state('');
  let columnId = $state('');

  const target = $derived(targets.find(t => t.id === targetId));
  const goal = $derived(target?.goals.find(g => g.id === goalId));
  // a move has to leave the storyboard, a copy may stay
  const choices = $derived(move ? targets.filter(t => t.id !== storyboardId) : targets);

  onMount(async () => {
    try {
      const res = await xfetch(`/api/storyboards/${storyboardId}/transfer-targets`);
      targets = (await res.json()).data ?? [];
    } catch {
      failed = true;
    } finally {
      loaded = true;
    }
  });

  // what was chosen is dropped when it isn't there any more, and the first place of a board is the default
  $effect(() => {
    if (!choices.some(t => t.id === targetId)) {
      targetId = choices[0]?.id ?? '';
    }
  });
  $effect(() => {
    if (target && !target.goals.some(g => g.id === goalId)) {
      goalId = target.goals[0]?.id ?? '';
    }
  });
  $effect(() => {
    if (goal && !goal.columns.some(c => c.id === columnId)) {
      columnId = goal.columns[0]?.id ?? '';
    }
  });

  async function handleSubmit(event: Event) {
    event.preventDefault();
    working = true;
    try {
      await xfetch(`/api/storyboards/${storyboardId}/stories/transfer`, {
        method: 'POST',
        body: { targetStoryboardId: targetId, goalId, columnId, storyIds, move },
      });
      notifications.success(move ? $LL.storyboardTransferMoved() : $LL.storyboardTransferCopied());
      onTransferred(move);
      closeModal();
    } catch {
      notifications.danger($LL.storyboardTransferFailed());
      working = false;
    }
  }

  const radio = 'flex items-center gap-2 text-gray-700 dark:text-gray-300';
  const label = 'block font-semibold mb-1 text-gray-700 dark:text-gray-300';
</script>

<Modal {closeModal} ariaLabel={$LL.storyboardTransferTitle()}>
  <form onsubmit={handleSubmit} class="space-y-4" data-testid="transfer-modal">
    <h2 class="text-2xl font-rajdhani text-gray-900 dark:text-white">{$LL.storyboardTransferTitle()}</h2>
    <p class="text-gray-600 dark:text-gray-300">{$LL.storyboardTransferDescription({ count: storyIds.length })}</p>

    {#if failed}
      <p class="text-red-600 dark:text-red-400" role="alert" data-testid="transfer-problem">
        {$LL.storyboardTransferFailed()}
      </p>
    {:else if loaded && choices.length === 0}
      <p class="text-gray-700 dark:text-gray-300" data-testid="transfer-none">{$LL.storyboardTransferNoTargets()}</p>
    {/if}

    <fieldset class="space-y-1">
      <legend class={label}>{$LL.storyboardTransferAction()}</legend>
      <label class={radio}>
        <input type="radio" name="transfer-kind" checked={!move} onchange={() => (move = false)} data-testid="transfer-copy" />
        {$LL.storyboardTransferCopy()}
      </label>
      <label class={radio}>
        <input type="radio" name="transfer-kind" checked={move} onchange={() => (move = true)} data-testid="transfer-move" />
        {$LL.storyboardTransferMove()}
      </label>
    </fieldset>
    {#if move}
      <p class="text-sm text-gray-600 dark:text-gray-300" data-testid="transfer-move-note">
        {$LL.storyboardTransferMoveNote()}
      </p>
    {:else}
      <p class="text-sm text-gray-600 dark:text-gray-300">{$LL.storyboardTransferCopyNote()}</p>
    {/if}

    <div>
      <label for="transfer-board" class={label}>{$LL.storyboardTransferBoard()}</label>
      <SelectInput id="transfer-board" bind:value={targetId} disabled={choices.length === 0} data-testid="transfer-board">
        {#each choices as choice (choice.id)}
          <option value={choice.id}>{choice.name}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label for="transfer-goal" class={label}>{$LL.storyboardTransferGoal()}</label>
      <SelectInput id="transfer-goal" bind:value={goalId} disabled={!target || target.goals.length === 0} data-testid="transfer-goal">
        {#each target?.goals ?? [] as g (g.id)}
          <option value={g.id}>{g.name}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label for="transfer-column" class={label}>{$LL.storyboardTransferColumn()}</label>
      <SelectInput id="transfer-column" bind:value={columnId} disabled={!goal || goal.columns.length === 0} data-testid="transfer-column">
        {#each goal?.columns ?? [] as c (c.id)}
          <option value={c.id}>{c.activity ? `${c.activity} › ${c.name}` : c.name}</option>
        {/each}
      </SelectInput>
    </div>
    {#if target && (target.goals.length === 0 || (goal && goal.columns.length === 0))}
      <p class="text-sm text-gray-600 dark:text-gray-300" data-testid="transfer-no-place">
        {$LL.storyboardTransferNoPlace()}
      </p>
    {/if}

    <div class="flex justify-end">
      <SolidButton type="submit" disabled={working || columnId === ''} testid="transfer-run">
        {move ? $LL.storyboardTransferMoveAction() : $LL.storyboardTransferCopyAction()}
      </SolidButton>
    </div>
  </form>
</Modal>
