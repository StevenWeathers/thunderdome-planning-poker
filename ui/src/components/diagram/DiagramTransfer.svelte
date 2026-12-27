<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { diagramTargetRoute } from './diagramScope';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SketchboardTarget } from '../../types/sketchboard';

  // Clones a diagram, for its owner or another, or moves it to another the person can draw for
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the diagram's owner */
    apiPrefix: string;
    /** the page path of its owner's diagrams */
    route: string;
    diagram: { id: string; name: string };
    mode: 'clone' | 'move';
    /** clones this published version rather than the drawing as it is */
    version?: number;
    /** where the copy, or the moved diagram, now is */
    onDone: (where: { route: string; diagramId: string }) => void;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, route, diagram, mode, version = 0, onDone, onClose }: Props = $props();

  let targets = $state.raw<SketchboardTarget[] | null>(null);
  // empty clones for the same owner
  let targetId = $state('');
  let name = $state(untrack(() => $LL.diagramCloneName({ name: diagram.name }).slice(0, 200)));
  let busy = $state(false);

  const moving = $derived(mode === 'move');
  const title = $derived(moving ? $LL.diagramMove() : $LL.diagramClone());
  const ready = $derived(!busy && (moving ? Boolean(targetId) : Boolean(name.trim())));
  const here = $derived(apiPrefix.split('/').at(-1));
  const offered = $derived((targets ?? []).filter(target => target.id !== here));

  onMount(() => {
    xfetch(`${apiPrefix}/diagram-targets`)
      .then(res => res.json())
      .then(result => (targets = result.data))
      .catch(() => notifications.danger($LL.diagramLoadError()));
  });

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (!ready) return;
    busy = true;
    const diagramPath = `${apiPrefix}/diagrams/${diagram.id}`;
    const target = offered.find(t => t.id === targetId);
    const to = target ? { kind: target.kind, id: target.id } : {};
    const there = target ? diagramTargetRoute(target) : route;
    try {
      if (moving) {
        await xfetch(`${diagramPath}/move`, { method: 'POST', body: to });
        onDone({ route: there, diagramId: diagram.id });
      } else {
        const res = await xfetch(`${diagramPath}/clone`, { body: { name: name.trim(), ...to, version } });
        onDone({ route: there, diagramId: (await res.json()).data.id });
      }
    } catch (error: any) {
      busy = false;
      const code = await apiErrorCode(error);
      notifications.danger(
        code === 'DIAGRAM_LIMIT_REACHED'
          ? $LL.diagramLimit()
          : code === 'IMAGE_QUOTA_REACHED'
            ? $LL.workItemImageQuota()
            : $LL.diagramSaveError(),
      );
    }
  }

  const note =
    'rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-200';
</script>

<Modal closeModal={onClose} ariaLabel={title} widthClasses="md:w-1/2">
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={submit} data-testid="diagram-transfer">
    <h2 class="text-2xl font-semibold break-words">{title}: <span dir="auto">{diagram.name}</span></h2>
    {#if !moving}
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.name()}</span>
        <input
          class="w-full rounded border-2 border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
          maxlength="200"
          dir="auto"
          bind:value={name}
          data-testid="diagram-transfer-name"
        />
      </label>
    {/if}
    {#if moving && targets && !offered.length}
      <p>{$LL.diagramNoTargets()}</p>
    {:else}
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.sketchDestination()}</span>
        <SelectInput bind:value={targetId} data-testid="diagram-transfer-target">
          <option value="" disabled={moving}>{moving ? '' : $LL.diagramThisOwner()}</option>
          {#each offered as target (target.id)}
            <option value={target.id}>{$LL[target.kind]()}: {target.name}</option>
          {/each}
        </SelectInput>
      </label>
    {/if}
    {#if moving}
      <p class={note} data-testid="diagram-transfer-note">{$LL.diagramMoveNote()}</p>
    {:else if targetId}
      <p class={note} data-testid="diagram-transfer-note">{$LL.diagramCloneNote()}</p>
    {/if}
    <div class="flex justify-end gap-2">
      <HollowButton type="button" onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={!ready} testid="diagram-transfer-submit">{title}</SolidButton>
    </div>
  </form>
</Modal>
