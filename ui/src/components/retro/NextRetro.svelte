<script lang="ts">
  import { ArrowRight } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { nextRetroName } from './nextRetroName';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    retroId: string;
    retroName: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    router: { route: (path: string) => void };
  }

  let { retroId, retroName, xfetch, notifications, router }: Props = $props();

  let open = $state(false);
  let name = $state('');
  let starting = $state(false);

  function openDialog() {
    name = nextRetroName(retroName);
    open = true;
  }

  function start(e: Event) {
    e.preventDefault();
    if (starting || name.trim() === '') {
      return;
    }
    starting = true;

    xfetch(`/api/retros/${retroId}/next`, { body: { retroName: name.trim() } })
      .then(res => res.json())
      .then(({ data }) => router.route(`${appRoutes.retro}/${data.id}`))
      .catch(() => {
        starting = false;
        notifications.danger($LL.retroNextError());
      });
  }
</script>

<SolidButton color="green" onClick={openDialog} testid="retro-next">
  <ArrowRight class="w-4 h-4 me-2 inline rtl:rotate-180" aria-hidden="true" />
  {$LL.retroNext()}
</SolidButton>

{#if open}
  <Modal closeModal={() => (open = false)} ariaLabel={$LL.retroNextTitle()}>
    <form onsubmit={start} class="space-y-4" data-testid="retro-next-form">
      <h2 class="text-2xl font-rajdhani dark:text-white">{$LL.retroNextTitle()}</h2>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.retroNextHelp()}</p>
      <label class="block">
        <span class="block mb-1 font-semibold dark:text-gray-300">{$LL.retroNextName()}</span>
        <input
          bind:value={name}
          maxlength="256"
          required
          data-testid="retro-next-name"
          class="w-full rounded border-2 border-gray-300 dark:border-gray-700 bg-gray-100 dark:bg-gray-900 p-2 dark:text-white focus:outline-none focus:border-indigo-500 dark:focus:border-yellow-400"
        />
      </label>
      <div class="text-end">
        <SolidButton type="submit" disabled={starting} testid="retro-next-create">{$LL.retroNextCreate()}</SolidButton>
      </div>
    </form>
  </Modal>
{/if}
