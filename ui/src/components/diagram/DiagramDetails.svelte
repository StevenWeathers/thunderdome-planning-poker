<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { X } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DiagramLabelChip from './DiagramLabelChip.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramLabel } from '../../types/diagram';

  // What is said about a diagram rather than drawn on it: its description and its labels
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    diagramId: string;
    description: string;
    labels: DiagramLabel[];
    readOnly?: boolean;
    onSaved: (description: string, labels: DiagramLabel[]) => void;
    onClose: () => void;
  }

  let {
    xfetch,
    notifications,
    projectPrefix,
    diagramId,
    description,
    labels,
    readOnly = false,
    onSaved,
    onClose,
  }: Props = $props();

  let text = $state(untrack(() => description));
  let chosen = $state.raw<DiagramLabel[]>(untrack(() => labels));
  let available = $state.raw<DiagramLabel[]>([]);
  let typed = $state('');
  let saving = $state(false);

  const listId = $props.id();
  const same = (name: string) => (label: DiagramLabel) => label.name.toLocaleLowerCase() === name.toLocaleLowerCase();
  const failed = () => notifications.danger($LL.diagramSaveError());

  onMount(() => {
    if (readOnly) return;
    xfetch(`${projectPrefix}/diagram-labels`)
      .then(res => res.json())
      .then(result => (available = result.data))
      .catch(() => notifications.danger($LL.diagramLabelError()));
  });

  /** puts on the label typed, making it when the project has none of the name */
  async function add() {
    const name = typed.trim();
    if (!name || chosen.some(same(name))) {
      typed = '';
      return;
    }
    let label = available.find(same(name));
    if (!label) {
      try {
        const res = await xfetch(`${projectPrefix}/diagram-labels`, { body: { name } });
        label = (await res.json()).data as DiagramLabel;
        available = [...available, label];
      } catch {
        notifications.danger($LL.diagramLabelError());
        return;
      }
    }
    chosen = [...chosen, label];
    typed = '';
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    saving = true;
    // what is typed and not yet added is meant too
    await add();
    xfetch(`${projectPrefix}/diagrams/${diagramId}/details`, {
      method: 'PUT',
      body: { description: text, labelIds: chosen.map(label => label.id) },
    })
      .then(() => onSaved(text.trim(), chosen))
      .catch(failed)
      .finally(() => (saving = false));
  }

  const field =
    'w-full rounded border-2 border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100';
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramDetails()} widthClasses="md:w-1/2">
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={save} data-testid="diagram-details-form">
    <label class="block">
      <span class="mb-1 block font-semibold">{$LL.diagramDescription()}</span>
      <textarea
        class={field}
        rows="4"
        maxlength="2000"
        dir="auto"
        readonly={readOnly}
        bind:value={text}
        data-testid="diagram-description"></textarea>
    </label>
    <div>
      <span class="mb-1 block font-semibold">{$LL.diagramLabels()}</span>
      <ul class="mb-2 flex flex-wrap gap-2">
        {#each chosen as label (label.id)}
          <li class="flex items-center gap-1">
            <DiagramLabelChip {label} />
            {#if !readOnly}
              {@const remove = $LL.diagramLabelRemove({ name: label.name })}
              <button
                type="button"
                class="rounded p-0.5 text-gray-500 hover:text-red-700 dark:hover:text-red-300"
                aria-label={remove}
                title={remove}
                onclick={() => (chosen = chosen.filter(other => other.id !== label.id))}
              >
                <X class="h-3 w-3" aria-hidden="true" />
              </button>
            {/if}
          </li>
        {/each}
      </ul>
      {#if !readOnly}
        <div class="flex gap-2">
          <input
            class={field}
            list={listId}
            maxlength="50"
            aria-label={$LL.diagramLabelAdd()}
            placeholder={$LL.diagramLabelAdd()}
            bind:value={typed}
            onkeydown={event => {
              if (event.key === 'Enter') {
                event.preventDefault();
                void add();
              }
            }}
            data-testid="diagram-label-input"
          />
          <datalist id={listId}>
            {#each available.filter(label => !chosen.some(other => other.id === label.id)) as label (label.id)}
              <option value={label.name}></option>
            {/each}
          </datalist>
          <HollowButton type="button" onClick={() => void add()} testid="diagram-label-add">{$LL.workItemAdd()}</HollowButton>
        </div>
      {/if}
    </div>
    {#if !readOnly}
      <div class="flex justify-end gap-2">
        <HollowButton type="button" onClick={onClose}>{$LL.cancel()}</HollowButton>
        <SolidButton type="submit" disabled={saving} testid="diagram-details-save">{$LL.save()}</SolidButton>
      </div>
    {/if}
  </form>
</Modal>
