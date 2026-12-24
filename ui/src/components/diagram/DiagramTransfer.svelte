<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  // Clones a diagram, in its project or into another, or moves it to another
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    diagram: { id: string; name: string };
    mode: 'clone' | 'move';
    /** clones this published version rather than the drawing as it is */
    version?: number;
    onDone: (where: { projectId: string; diagramId: string }) => void;
    onClose: () => void;
  }

  let { xfetch, notifications, projectId, diagram, mode, version = 0, onDone, onClose }: Props = $props();

  type Choice = { id: string; name: string; projectKey: string };

  let projects = $state.raw<Choice[] | null>(null);
  // empty clones within the project
  let targetId = $state('');
  let name = $state(untrack(() => $LL.diagramCloneName({ name: diagram.name }).slice(0, 200)));
  let busy = $state(false);

  const moving = $derived(mode === 'move');
  const title = $derived(moving ? $LL.diagramMove() : $LL.diagramClone());
  const ready = $derived(!busy && (moving ? Boolean(targetId) : Boolean(name.trim())));
  const path = $derived(`/api/projects/${projectId}`);

  onMount(() => {
    xfetch(`${path}/transfer-targets?feature=diagrams`)
      .then(res => res.json())
      .then(result => (projects = result.data))
      .catch(() => notifications.danger($LL.diagramLoadError()));
  });

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (!ready) return;
    busy = true;
    const diagramPath = `${path}/diagrams/${diagram.id}`;
    try {
      if (moving) {
        await xfetch(`${diagramPath}/project`, { method: 'PUT', body: { targetProjectId: targetId } });
        onDone({ projectId: targetId, diagramId: diagram.id });
      } else {
        const res = await xfetch(`${diagramPath}/clone`, {
          body: { name: name.trim(), targetProjectId: targetId, version },
        });
        const made = (await res.json()).data;
        onDone({ projectId: made.projectId, diagramId: made.id });
      }
    } catch (error: any) {
      busy = false;
      const code = await apiErrorCode(error);
      notifications.danger(code === 'DIAGRAM_LIMIT_REACHED' ? $LL.diagramLimit() : $LL.diagramSaveError());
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
    {#if moving && projects && !projects.length}
      <p>{$LL.diagramNoTargets()}</p>
    {:else}
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.diagramTargetProject()}</span>
        <SelectInput bind:value={targetId} data-testid="diagram-transfer-target">
          <option value="" disabled={moving}>{moving ? $LL.workItemMoveChooseProject() : $LL.diagramThisProject()}</option
          >
          {#each projects ?? [] as project (project.id)}
            <option value={project.id}>{project.name} ({project.projectKey})</option>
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
