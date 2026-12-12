<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { onMount, untrack } from 'svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    gameId: string;
    gameName: string;
    toggleModal?: () => void;
    notifications: NotificationService;
    xfetch: ApiClient;
    router: { route: (path: string) => void };
  }

  let { gameId, gameName, toggleModal = () => {}, notifications, xfetch, router }: Props = $props();

  // the suggested name is only a starting point
  let name = $state(untrack(() => $LL.copyGameName({ name: gameName })));
  let scope = $state('unestimated');
  let submitting = $state(false);
  let focusInput: any;

  onMount(() => {
    focusInput?.focus();
  });

  function onSubmit(e: Event) {
    e.preventDefault();
    if (submitting || name.trim() === '') {
      return;
    }
    submitting = true;

    xfetch(`/api/battles/${gameId}/copy`, { body: { name: name.trim(), allStories: scope === 'all' } })
      .then(res => res.json())
      .then(result => {
        router.route(`${appRoutes.game}/${result.data.id}`);
      })
      .catch(() => {
        submitting = false;
        notifications.danger($LL.copyGameError());
      });
  }
</script>

<Modal closeModal={toggleModal} ariaLabel={$LL.copyGame()}>
  <form onsubmit={onSubmit} name="copyGame">
    <div class="text-lg font-bold mb-4 dark:text-white">{$LL.copyGame()}</div>
    <div class="mb-4">
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2" for="copyGameName">
        {$LL.battleName()}
      </label>
      <TextInput bind:this={focusInput} bind:value={name} id="copyGameName" name="copyGameName" required />
    </div>
    <fieldset class="mb-4">
      <legend class="text-gray-700 dark:text-gray-400 text-sm font-bold mb-2">{$LL.copyGameStories()}</legend>
      <label class="flex items-center gap-2 mb-2 dark:text-gray-300">
        <input type="radio" name="copyGameStories" value="unestimated" bind:group={scope} class="accent-indigo-600" />
        {$LL.copyGameUnestimated()}
      </label>
      <label class="flex items-center gap-2 dark:text-gray-300">
        <input type="radio" name="copyGameStories" value="all" bind:group={scope} class="accent-indigo-600" />
        {$LL.copyGameAll()}
      </label>
    </fieldset>

    <div class="text-right">
      <SolidButton type="submit" disabled={submitting || name.trim() === ''}>{$LL.copyGame()}</SolidButton>
    </div>
  </form>
</Modal>
