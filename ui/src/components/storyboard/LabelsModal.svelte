<script lang="ts">
  import { Trash2 } from '@lucide/svelte';
  import { onMount } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { labelColorClass, labelColorNames } from './storyData';
  import { StoryboardLabelMaxPerBoard, StoryboardLabelNameMaxLength } from './storyLimits';
  import type { StoryboardLabel } from '../../types/storyboard';

  interface Props {
    labels: StoryboardLabel[];
    sendSocketEvent: (event: string, data: string) => void;
    closeModal: () => void;
  }

  let { labels, sendSocketEvent, closeModal }: Props = $props();

  let name = $state('');
  let color = $state(labelColorNames[0]);
  let deleteLabel: StoryboardLabel | null = $state(null);
  let nameInput: any = $state();

  const colorLabel = (value: string) =>
    ({
      gray: $LL.storyboardLabelColorGray(),
      red: $LL.colorRed(),
      orange: $LL.colorOrange(),
      yellow: $LL.colorYellow(),
      green: $LL.colorGreen(),
      teal: $LL.colorTeal(),
      blue: $LL.colorBlue(),
      indigo: $LL.colorIndigo(),
      purple: $LL.colorPurple(),
      pink: $LL.colorPink(),
    })[value] ?? value;
  const atLimit = $derived(labels.length >= StoryboardLabelMaxPerBoard);

  function add(event: Event) {
    event.preventDefault();
    const value = name.trim();
    if (value === '' || atLimit) {
      return;
    }
    sendSocketEvent('add_label', JSON.stringify({ name: value, color }));
    name = '';
    color = labelColorNames[(labels.length + 1) % labelColorNames.length];
    nameInput?.focus();
  }

  function rename(label: StoryboardLabel, event: Event) {
    const input = event.target as HTMLInputElement;
    const value = input.value.trim();
    if (value === label.name) {
      return;
    }
    if (value === '') {
      input.value = label.name;
      return;
    }
    sendSocketEvent('revise_label', JSON.stringify({ labelId: label.id, name: value, color: label.color }));
  }

  const recolor = (label: StoryboardLabel, value: string) =>
    sendSocketEvent('revise_label', JSON.stringify({ labelId: label.id, name: label.name, color: value }));

  function confirmDelete() {
    if (deleteLabel) {
      sendSocketEvent('delete_label', deleteLabel.id);
    }
    deleteLabel = null;
  }

  onMount(() => {
    nameInput?.focus();
  });
</script>

<Modal {closeModal} widthClasses="w-full md:w-2/3 max-w-2xl" ariaLabel={$LL.storyboardManageLabels()}>
  <div class="flex flex-col gap-6 pt-6">
    {#if labels.length === 0}
      <p class="text-gray-600 dark:text-gray-400" data-testid="labels-empty">{$LL.storyboardLabelsEmpty()}</p>
    {:else}
      <ul class="flex flex-col gap-2" data-testid="labels-list">
        {#each labels as label (label.id)}
          <li
            class="flex items-center gap-2 rounded-lg border border-gray-200 dark:border-gray-600 p-2 bg-gray-50 dark:bg-gray-700/30"
            data-testid="label-item"
          >
            <span class="h-5 w-5 shrink-0 rounded-full {labelColorClass(label.color)}" aria-hidden="true"></span>
            <div class="min-w-0 grow">
              <TextInput
                id="label-name-{label.id}"
                name="label-name-{label.id}"
                value={label.name}
                maxlength={StoryboardLabelNameMaxLength}
                aria-label={$LL.storyboardLabelName()}
                data-testid="label-name"
                onchange={(event: Event) => rename(label, event)}
              />
            </div>
            <div class="w-32 shrink-0">
              <SelectInput
                id="label-color-{label.id}"
                name="label-color-{label.id}"
                value={label.color}
                aria-label={$LL.storyboardLabelColor()}
                onchange={(event: Event) => recolor(label, (event.target as HTMLSelectElement).value)}
              >
                {#each labelColorNames as value (value)}
                  <option {value}>{colorLabel(value)}</option>
                {/each}
              </SelectInput>
            </div>
            <button
              type="button"
              class="p-1.5 rounded text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-gray-600"
              onclick={() => (deleteLabel = label)}
              aria-label={$LL.storyboardLabelDelete({ name: label.name })}
              title={$LL.storyboardLabelDelete({ name: label.name })}
              data-testid="label-delete"
            >
              <Trash2 class="w-4 h-4" />
            </button>
          </li>
        {/each}
      </ul>
    {/if}

    <form onsubmit={add} name="label" class="flex flex-col gap-4">
      <h2 class="text-lg font-bold text-gray-900 dark:text-gray-100">{$LL.storyboardLabelAddHeading()}</h2>
      <div class="flex flex-col gap-2 sm:flex-row">
        <div class="grow">
          <label class="sr-only" for="tagName">{$LL.storyboardLabelName()}</label>
          <TextInput
            id="tagName"
            name="tagName"
            bind:value={name}
            bind:this={nameInput}
            maxlength={StoryboardLabelNameMaxLength}
            required
            disabled={atLimit}
            placeholder={$LL.storyboardLabelNew()}
          />
        </div>
        <div class="sm:w-40">
          <label class="sr-only" for="labelColor">{$LL.storyboardLabelColor()}</label>
          <SelectInput id="labelColor" name="labelColor" bind:value={color}>
            {#each labelColorNames as value (value)}
              <option {value}>{colorLabel(value)}</option>
            {/each}
          </SelectInput>
        </div>
      </div>
      <div class="flex justify-end">
        <SolidButton type="submit" testid="label-save" disabled={atLimit}>{$LL.storyboardLabelAdd()}</SolidButton>
      </div>
    </form>
  </div>

  {#if deleteLabel}
    <DeleteConfirmation
      toggleDelete={() => (deleteLabel = null)}
      handleDelete={confirmDelete}
      confirmText={$LL.storyboardLabelDeleteConfirm()}
      confirmBtnText={$LL.delete()}
    />
  {/if}
</Modal>
