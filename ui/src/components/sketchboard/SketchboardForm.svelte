<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';
  import { STARTERS, starterElements, type Starter } from './sketchStarters';
  import { sketchWords } from './sketchWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sketchboard, SketchboardLabel, SketchboardTemplate } from '../../types/sketchboard';

  interface Props {
    /** the sketchboard being renamed, null to create one */
    sketchboard?: Sketchboard | null;
    /** the API path of the owner of the sketchboards */
    apiPrefix: string;
    toggleClose: () => void;
    /** a new sketchboard is given, a renamed one is not */
    handleSaved: (created?: Sketchboard) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** those a board being changed can carry */
    labels?: SketchboardLabel[];
  }

  let {
    sketchboard = null,
    apiPrefix,
    toggleClose,
    handleSaved,
    xfetch,
    notifications,
    labels = [],
  }: Props = $props();

  const initial = untrack(() => sketchboard);
  let name = $state(initial?.name ?? '');
  let description = $state(initial?.description ?? '');
  let saving = $state(false);
  let carried = $state<string[]>([...(initial?.labels ?? [])]);
  // what a new board starts from: nothing, one of the built in drawings or a saved one
  let start = $state('');
  let templates = $state.raw<SketchboardTemplate[]>([]);
  const starterNames = $derived<Record<Starter, string>>({
    wireframe: $LL.sketchStarterWireframe(),
    mobile: $LL.sketchStarterMobile(),
    flowchart: $LL.sketchStarterFlowchart(),
    mindmap: $LL.sketchStarterMindmap(),
    kanban: $LL.sketchStarterKanban(),
  });

  /** what follows the name being saved: the labels of a board, or what a new one starts with */
  async function finish(created: Sketchboard) {
    if (initial) {
      if (carried.join() !== (initial.labels ?? []).join()) {
        await xfetch(`${apiPrefix}/sketchboards/${initial.id}/labels`, { method: 'PUT', body: { labelIds: carried } });
      }
      return handleSaved();
    }
    const starter = STARTERS.find(s => s === start);
    if (starter) {
      await xfetch(`${apiPrefix}/sketchboards/${created.id}/elements`, {
        method: 'PATCH',
        body: { upsert: starterElements(starter, sketchWords($LL)), remove: [] },
      });
    }
    handleSaved(created);
  }
  let focusInput: any;

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    const template = templates.find(t => t.id === start);
    xfetch(initial ? `${apiPrefix}/sketchboards/${initial.id}` : `${apiPrefix}/sketchboards`, {
      method: initial ? 'PUT' : 'POST',
      body: { name, description, ...(template ? { templateId: template.id } : {}) },
    })
      .then(res => res.json())
      .then(result => finish(result.data))
      .catch(async error => {
        saving = false;
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'SKETCHBOARD_LIMIT_REACHED'
            ? $LL.sketchboardLimit()
            : code === 'IMAGE_QUOTA_REACHED'
              ? $LL.sketchNoRoom()
              : $LL.sketchboardSaveError(),
        );
      });
  }

  const formTitle = $derived(sketchboard ? $LL.sketchboardEdit() : $LL.sketchboardCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  onMount(() => {
    focusInput?.focus();
    if (initial) return;
    xfetch(`${apiPrefix}/sketchboard-templates`)
      .then(res => res.json())
      .then(result => (templates = result.data.templates))
      // the built in ones are still offered
      .catch(() => {});
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} name="sketchboard" class="space-y-4">
    <div>
      <label class={labelClass} for="sketchboardName">{$LL.sketchboardName()}</label>
      <TextInput bind:value={name} bind:this={focusInput} id="sketchboardName" maxlength={100} required />
    </div>
    <div>
      <label class={labelClass} for="sketchboardDescription">{$LL.description()}</label>
      <textarea
        class="w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
        bind:value={description}
        id="sketchboardDescription"
        rows="3"
        maxlength="2000"></textarea>
    </div>
    {#if !initial}
      <div>
        <label class={labelClass} for="sketchboardStart">{$LL.sketchStartFrom()}</label>
        <select
          id="sketchboardStart"
          class="w-full rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
          bind:value={start}
        >
          <option value="">{$LL.sketchBlank()}</option>
          {#each STARTERS as starter (starter)}
            <option value={starter}>{starterNames[starter]}</option>
          {/each}
          {#if templates.length}
            <optgroup label={$LL.sketchTemplates()}>
              {#each templates as template (template.id)}
                <option value={template.id}>{template.name}</option>
              {/each}
            </optgroup>
          {/if}
        </select>
      </div>
    {:else if labels.length}
      <fieldset>
        <legend class={labelClass}>{$LL.sketchLabels()}</legend>
        <div class="flex max-h-40 flex-wrap gap-3 overflow-y-auto text-gray-800 dark:text-gray-200">
          {#each labels as label (label.id)}
            <label class="flex items-center gap-1">
              <input type="checkbox" value={label.id} bind:group={carried} />
              {label.name}
            </label>
          {/each}
        </div>
      </fieldset>
    {/if}
    <div class="text-right">
      <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="sketchboard-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
