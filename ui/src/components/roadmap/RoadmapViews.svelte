<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { roadmapViewFromSettings, roadmapViewSettings, type RoadmapView } from './roadmapView';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RoadmapSavedView } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    roadmapPrefix: string;
    /** how the roadmap is looked at, changed to a saved view when one is chosen */
    view: RoadmapView;
  }

  let { xfetch, notifications, roadmapPrefix, view = $bindable() }: Props = $props();

  let views = $state<RoadmapSavedView[]>([]);
  let saving = $state(false);
  let naming = $state(false);
  let name = $state('');

  const settings = $derived(roadmapViewSettings(view));
  const same = (a: Record<string, string>, b: Record<string, string>) =>
    Object.keys(a).length === Object.keys(b).length && Object.entries(a).every(([key, value]) => b[key] === value);
  // the saved view the roadmap is looked at as, when it is
  const current = $derived(views.find(saved => same(roadmapViewSettings(roadmapViewFromSettings(saved.settings)), settings)));

  function choose(id: string) {
    const saved = views.find(found => found.id === id);
    if (saved) {
      view = roadmapViewFromSettings(saved.settings);
    }
  }

  function save(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(`${roadmapPrefix}/views`, { method: 'POST', body: { name, settings } })
      .then(res => res.json())
      .then(result => {
        views = [...views, result.data].sort((a, b) => a.name.localeCompare(b.name));
        naming = false;
        name = '';
        notifications.success($LL.roadmapViewSaved());
      })
      .catch(async error => {
        const code = await apiErrorCode(error);
        notifications.danger(code === 'ROADMAP_VIEW_EXISTS' ? $LL.roadmapViewExists() : $LL.roadmapViewError());
      })
      .finally(() => {
        saving = false;
      });
  }

  function remove(saved: RoadmapSavedView) {
    xfetch(`${roadmapPrefix}/views/${saved.id}`, { method: 'DELETE' })
      .then(() => {
        views = views.filter(found => found.id !== saved.id);
        notifications.success($LL.roadmapViewDeleted());
      })
      .catch(() => {
        notifications.danger($LL.roadmapViewError());
      });
  }

  onMount(() => {
    xfetch(`${roadmapPrefix}/views`)
      .then(res => res.json())
      .then(result => {
        views = result.data;
      })
      .catch(() => {
        notifications.danger($LL.roadmapViewError());
      });
  });
</script>

<div class="mb-4 flex flex-wrap items-center gap-3">
  {#if views.length}
    <div class="min-w-48">
      <SelectInput value={current?.id ?? ''} onchange={(event: Event) => choose((event.target as HTMLSelectElement).value)} aria-label={$LL.roadmapViews()}>
        <option value="" disabled>{$LL.roadmapViewNone()}</option>
        {#each views as saved (saved.id)}
          <option value={saved.id}>{saved.name}</option>
        {/each}
      </SelectInput>
    </div>
  {/if}
  {#if current}
    <HollowButton onClick={() => remove(current)} color="red" testid="roadmap-view-delete">
      {$LL.roadmapViewDelete()}
    </HollowButton>
  {:else if Object.keys(settings).length}
    <HollowButton onClick={() => (naming = true)} testid="roadmap-view-save">{$LL.roadmapViewSave()}</HollowButton>
  {/if}
</div>

{#if naming}
  <Modal closeModal={() => (naming = false)} ariaLabel={$LL.roadmapViewSave()} widthClasses="md:w-1/2">
    <form onsubmit={save} class="space-y-4">
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="roadmapViewName">
          {$LL.roadmapViewName()}
        </label>
        <TextInput bind:value={name} id="roadmapViewName" maxlength={60} required />
      </div>
      <div class="text-right">
        <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="roadmap-view-confirm">
          {$LL.save()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}
