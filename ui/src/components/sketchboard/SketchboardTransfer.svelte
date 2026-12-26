<script lang="ts">
  // copies a board, or moves it, to an owner the person can draw for
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sketchboard, SketchboardTarget } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner */
    apiPrefix: string;
    sketchboard: Sketchboard;
    move: boolean;
    /** done, the board being gone from here when it was moved */
    onDone: () => void;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, sketchboard, move, onDone, onClose }: Props = $props();

  let targets = $state.raw<SketchboardTarget[]>([]);
  let chosen = $state('');
  // svelte-ignore state_referenced_locally
  let name = $state($LL.sketchCopyOf({ name: sketchboard.name }).slice(0, 100));
  let busy = $state(false);

  // where the board already is: a move there is nothing
  const here = $derived(apiPrefix.split('/').at(-1));
  const offered = $derived(move ? targets.filter(target => target.id !== here) : targets);
  const title = $derived(move ? $LL.sketchMove() : $LL.sketchClone());

  onMount(() => {
    xfetch(`${apiPrefix}/sketchboard-targets`)
      .then(res => res.json())
      .then(result => {
        targets = result.data;
        // a copy is usually wanted beside the original
        if (!move) chosen = targets.find(target => target.id === here)?.id ?? '';
      })
      .catch(() => notifications.danger($LL.sketchTransferError()));
  });

  function submit(event: Event) {
    event.preventDefault();
    const target = offered.find(t => t.id === chosen);
    if (!target) return;
    busy = true;
    xfetch(`${apiPrefix}/sketchboards/${sketchboard.id}/${move ? 'move' : 'clone'}`, {
      method: 'POST',
      body: { kind: target.kind, id: target.id, ...(move ? {} : { name }) },
    })
      .then(() => {
        notifications.success(move ? $LL.sketchMoved() : $LL.sketchCloned());
        onDone();
      })
      .catch(async error => {
        busy = false;
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'IMAGE_QUOTA_REACHED'
            ? $LL.sketchNoRoom()
            : code === 'SKETCHBOARD_LIMIT_REACHED'
              ? $LL.sketchboardLimit()
              : $LL.sketchTransferError(),
        );
      });
  }

  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';
</script>

<Modal closeModal={onClose} ariaLabel={title} widthClasses="md:w-1/2">
  <form onsubmit={submit} class="space-y-4 pt-8">
    {#if !move}
      <div>
        <label class={labelClass} for="sketchboardCopyName">{$LL.sketchboardName()}</label>
        <TextInput bind:value={name} id="sketchboardCopyName" maxlength={100} required />
      </div>
    {/if}
    <div>
      <label class={labelClass} for="sketchboardTarget">{$LL.sketchDestination()}</label>
      <select
        id="sketchboardTarget"
        class="w-full rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
        bind:value={chosen}
        required
      >
        <option value="" disabled></option>
        {#each offered as target (target.id)}
          <option value={target.id}>{$LL[target.kind]()}: {target.name}</option>
        {/each}
      </select>
    </div>
    <div class="text-right">
      <SolidButton type="submit" disabled={busy || !chosen} testid="sketchboard-transfer">{title}</SolidButton>
    </div>
  </form>
</Modal>
