<script lang="ts">
  import { ArrowDown, ArrowUp, Trash2 } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import LabelInput from '../workitem/LabelInput.svelte';
  import { folderLabel, folderTree, priorities, priorityName } from './testing';
  import LL from '../../i18n/i18n-svelte';
  import type { TestCase, TestFolder, TestPriority, TestStep } from '../../types/testing';

  export type TestCaseValues = {
    title: string;
    folderId: string;
    priority: TestPriority;
    labels: string[];
    preconditions: string;
    steps: TestStep[];
  };

  interface Props {
    /** the case being changed, none when writing one */
    testCase?: TestCase;
    folders: TestFolder[];
    /** where a new case starts */
    folderId?: string;
    labelSuggestions?: string[];
    saving?: boolean;
    uploadImage?: (file: File) => Promise<string>;
    onSave: (values: TestCaseValues) => void;
    onCancel: () => void;
  }

  let {
    testCase,
    folders,
    folderId = '',
    labelSuggestions = [],
    saving = false,
    uploadImage,
    onSave,
    onCancel,
  }: Props = $props();

  // the form starts from the case once, what is typed is not replaced by a later load
  // svelte-ignore state_referenced_locally
  const start = testCase;
  // svelte-ignore state_referenced_locally
  const startFolder = start?.folderId ?? folderId;

  // a step keeps its editors when steps are moved or removed, so each needs a key of its own
  let nextKey = 0;
  const keyed = (step: TestStep) => ({ key: nextKey++, initial: step, ...step });

  let title = $state(start?.title ?? '');
  let folder = $state(startFolder);
  let priority = $state<TestPriority>(start?.priority ?? 'medium');
  let labels = $state<string[]>(start?.labels ?? []);
  let preconditions = $state(start?.preconditions ?? '');
  let steps = $state((start?.steps.length ? start.steps : [{ action: '', expected: '' }]).map(keyed));
  let uploads = $state(0);

  const busy = (running: boolean) => (uploads = Math.max(0, uploads + (running ? 1 : -1)));

  function move(index: number, by: number) {
    const moved = [...steps];
    const [step] = moved.splice(index, 1);
    // its editor is made anew where it goes, so it has to start from what has been typed
    step.initial = { action: step.action, expected: step.expected };
    moved.splice(index + by, 0, step);
    steps = moved;
  }

  function submit(event: Event) {
    event.preventDefault();
    if (!title.trim()) {
      return;
    }
    onSave({
      title: title.trim(),
      folderId: folder,
      priority,
      labels: $state.snapshot(labels),
      preconditions,
      steps: steps.map(({ action, expected }) => ({ action, expected })),
    });
  }

  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-300';
</script>

<form onsubmit={submit} class="space-y-4" aria-label={start ? $LL.testCaseEdit() : $LL.testCaseCreate()}>
  <div>
    <label class={labelClass} for="testCaseTitle">{$LL.workItemTitle()}</label>
    <TextInput id="testCaseTitle" bind:value={title} maxlength={256} required />
  </div>
  <div class="grid gap-4 md:grid-cols-3">
    <div>
      <label class={labelClass} for="testCaseFolder">{$LL.testFolder()}</label>
      <SelectInput id="testCaseFolder" bind:value={folder}>
        <option value="">{$LL.testFolderTopLevel()}</option>
        {#each folderTree(folders) as option (option.id)}
          <option value={option.id}>{folderLabel(option)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="testCasePriority">{$LL.testPriority()}</label>
      <SelectInput id="testCasePriority" bind:value={priority}>
        {#each priorities as option (option)}
          <option value={option}>{priorityName($LL, option)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="testCaseLabels">{$LL.workItemLabels()}</label>
      <LabelInput id="testCaseLabels" {labels} suggestions={labelSuggestions} onChange={value => (labels = value)} />
    </div>
  </div>

  <div>
    <span class={labelClass}>{$LL.testPreconditions()}</span>
    <RichTextEditor
      content={start?.preconditions ?? ''}
      label={$LL.testPreconditions()}
      id="testPreconditions"
      onChange={(value: string) => (preconditions = value)}
      onBusy={busy}
      {uploadImage}
    />
  </div>

  <fieldset>
    <legend class={labelClass}>{$LL.testSteps()}</legend>
    <ol class="space-y-3">
      {#each steps as step, index (step.key)}
        <li class="rounded-lg border border-gray-300 p-3 dark:border-gray-600" data-testid="test-step">
          <div class="mb-2 flex items-center gap-2">
            <span class="flex-1 font-semibold dark:text-white">{$LL.testStepNumber({ number: index + 1 })}</span>
            <button
              type="button"
              class="p-1 text-gray-600 disabled:opacity-30 dark:text-gray-400"
              aria-label={$LL.testStepUp({ number: index + 1 })}
              disabled={index === 0}
              onclick={() => move(index, -1)}
            >
              <ArrowUp class="h-4 w-4" />
            </button>
            <button
              type="button"
              class="p-1 text-gray-600 disabled:opacity-30 dark:text-gray-400"
              aria-label={$LL.testStepDown({ number: index + 1 })}
              disabled={index === steps.length - 1}
              onclick={() => move(index, 1)}
            >
              <ArrowDown class="h-4 w-4" />
            </button>
            <button
              type="button"
              class="p-1 text-red-600 dark:text-red-400"
              aria-label={$LL.testStepRemove({ number: index + 1 })}
              onclick={() => (steps = steps.filter(other => other.key !== step.key))}
            >
              <Trash2 class="h-4 w-4" />
            </button>
          </div>
          <div class="grid gap-3 md:grid-cols-2">
            <div>
              <span class={labelClass}>{$LL.testStepAction()}</span>
              <RichTextEditor
                content={step.initial.action}
                label={$LL.testStepActionNumber({ number: index + 1 })}
                id="testStepAction{step.key}"
                onChange={(value: string) => (step.action = value)}
                onBusy={busy}
                formattingOnly={true}
                {uploadImage}
              />
            </div>
            <div>
              <span class={labelClass}>{$LL.testStepExpected()}</span>
              <RichTextEditor
                content={step.initial.expected}
                label={$LL.testStepExpectedNumber({ number: index + 1 })}
                id="testStepExpected{step.key}"
                onChange={(value: string) => (step.expected = value)}
                onBusy={busy}
                formattingOnly={true}
                {uploadImage}
              />
            </div>
          </div>
        </li>
      {/each}
    </ol>
    <div class="mt-2">
      <HollowButton onClick={() => (steps = [...steps, keyed({ action: '', expected: '' })])} testid="test-step-add">
        {$LL.testStepAdd()}
      </HollowButton>
    </div>
  </fieldset>

  <div class="flex justify-end gap-2">
    <HollowButton onClick={onCancel}>{$LL.cancel()}</HollowButton>
    <SolidButton type="submit" disabled={saving || uploads > 0 || !title.trim()} testid="test-case-save">
      {$LL.save()}
    </SolidButton>
  </div>
</form>
