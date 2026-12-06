<script lang="ts">
  import { onMount } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    storyboardId: string;
    /** what the stories are from, which names the new game */
    label: string;
    storyIds: string[];
    xfetch: ApiClient;
    notifications: NotificationService;
    closeModal: () => void;
    /** goes to the game once the stories are in it */
    onSent?: (gameId: string) => void;
  }

  interface Game {
    id: string;
    name: string;
    leaders: string[];
  }

  let { storyboardId, label, storyIds, xfetch, notifications, closeModal, onSent }: Props = $props();

  const maxStories = 100;

  let target: 'new' | 'existing' = $state('new');
  // the dialog is opened for one set of stories, so the name starts from what they are from
  // svelte-ignore state_referenced_locally
  let name = $state(label);
  let games: Game[] = $state([]);
  let gameId = $state('');
  let sending = $state(false);
  let sent: { gameId: string; name: string; added: number } | null = $state(null);

  // only the games the person runs can be added to
  const ownGames = $derived(games.filter(game => game.leaders?.includes($user.id)));
  const tooMany = $derived(storyIds.length > maxStories);
  const ready = $derived(
    !tooMany && storyIds.length > 0 && !sending && (target === 'new' ? name.trim() !== '' : gameId !== ''),
  );

  onMount(() => {
    xfetch(`/api/users/${$user.id}/battles?limit=500&offset=0`)
      .then(res => res.json())
      .then(result => {
        games = result.data ?? [];
        gameId = games.find(game => game.leaders?.includes($user.id))?.id ?? '';
      })
      .catch(() => notifications.danger($LL.myBattlesError()));
  });

  function handleSubmit(e: Event) {
    e.preventDefault();
    if (!ready) {
      return;
    }
    sending = true;
    xfetch(`/api/storyboards/${storyboardId}/poker`, {
      body: { storyIds, ...(target === 'new' ? { name: name.trim() } : { gameId }) },
    })
      .then(res => res.json())
      .then(result => {
        sent = result.data;
        notifications.success($LL.storyboardSendToPokerSent({ count: result.data.added, name: result.data.name }));
        onSent?.(result.data.gameId);
      })
      .catch(() => notifications.danger($LL.storyboardSendToPokerError()))
      .finally(() => (sending = false));
  }
</script>

<Modal {closeModal} ariaLabel={$LL.storyboardSendToPoker()}>
  <form onsubmit={handleSubmit} name="sendToPoker" data-testid="send-to-poker">
    <h2 class="mb-2 text-2xl font-semibold leading-tight text-gray-900 dark:text-gray-200">
      {$LL.storyboardSendToPoker()}
    </h2>
    <p class="mb-4 text-gray-700 dark:text-gray-300 break-words" data-testid="send-to-poker-summary">
      {$LL.storyboardSendToPokerSummary({ count: storyIds.length, label })}
    </p>

    {#if sent}
      <p class="mb-4 font-semibold text-green-700 dark:text-green-400" role="status" data-testid="send-to-poker-done">
        {$LL.storyboardSendToPokerSent({ count: sent.added, name: sent.name })}
      </p>
      <div class="flex justify-end gap-2">
        <SolidButton type="button" color="gray" onClick={closeModal}>{$LL.close()}</SolidButton>
        <a
          href="{appRoutes.game}/{sent.gameId}"
          class="inline-flex items-center rounded-lg bg-blue-500 px-4 py-2 font-bold text-white hover:bg-blue-700 dark:bg-sky-700 dark:hover:bg-sky-600"
          data-testid="send-to-poker-open"
        >
          {$LL.storyboardSendToPokerOpen()}
        </a>
      </div>
    {:else}
      {#if tooMany}
        <p class="mb-4 text-red-700 dark:text-red-400" role="alert" data-testid="send-to-poker-too-many">
          {$LL.storyboardSendToPokerTooMany({ max: maxStories })}
        </p>
      {/if}

      <fieldset class="mb-4">
        <legend class="sr-only">{$LL.storyboardSendToPokerTarget()}</legend>
        <label class="mb-2 flex items-center gap-2 text-gray-800 dark:text-gray-200">
          <input type="radio" bind:group={target} value="new" data-testid="send-to-poker-new" />
          {$LL.storyboardSendToPokerNewGame()}
        </label>
        {#if target === 'new'}
          <div class="mb-3 ms-6">
            <label class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-300" for="pokerGameName">
              {$LL.storyboardSendToPokerGameName()}
            </label>
            <TextInput id="pokerGameName" name="pokerGameName" bind:value={name} maxlength="256" required />
          </div>
        {/if}
        <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
          <input
            type="radio"
            bind:group={target}
            value="existing"
            disabled={ownGames.length === 0}
            data-testid="send-to-poker-existing"
          />
          {$LL.storyboardSendToPokerExistingGame()}
        </label>
        {#if ownGames.length === 0}
          <p class="ms-6 mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.storyboardSendToPokerNoGames()}</p>
        {:else if target === 'existing'}
          <div class="ms-6 mt-2">
            <label class="sr-only" for="pokerGame">{$LL.storyboardSendToPokerGame()}</label>
            <SelectInput id="pokerGame" bind:value={gameId} data-testid="send-to-poker-game">
              {#each ownGames as game (game.id)}
                <option value={game.id}>{game.name}</option>
              {/each}
            </SelectInput>
          </div>
        {/if}
      </fieldset>

      <p class="mb-6 text-sm text-gray-600 dark:text-gray-400">{$LL.storyboardSendToPokerHelp()}</p>

      <div class="text-end">
        <SolidButton type="submit" disabled={!ready} testid="send-to-poker-submit">
          {$LL.storyboardSendToPoker()}
        </SolidButton>
      </div>
    {/if}
  </form>
</Modal>
