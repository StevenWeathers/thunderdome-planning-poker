<script lang="ts">
  import { CircleHelp, Lightbulb, Plus, TriangleAlert, Waypoints, X } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { user } from '../../stores';
  import { useStoryData } from './storyData';
  import { StoryboardNoteMaxLength, StoryboardStoryMaxNotes } from './storyLimits';
  import type { StoryboardStory, StoryboardStoryNoteKind } from '../../types/storyboard';

  interface Props {
    story: StoryboardStory;
    sendSocketEvent: (type: string, value: string) => void;
  }

  let { story, sendSocketEvent }: Props = $props();

  const data = useStoryData();

  let kind: StoryboardStoryNoteKind = $state('risk');
  let text = $state('');

  const notes = $derived(story.notes ?? []);

  const kinds = $derived([
    { value: 'risk' as const, label: $LL.storyboardNoteRisk() },
    { value: 'question' as const, label: $LL.storyboardNoteQuestion() },
    { value: 'dependency' as const, label: $LL.storyboardNoteDependency() },
    { value: 'assumption' as const, label: $LL.storyboardNoteAssumption() },
  ]);
  const labelOf = (value: StoryboardStoryNoteKind) => kinds.find(entry => entry.value === value)?.label ?? value;

  const authorName = (userId: string) => data.assignees().find(entry => entry.id === userId)?.name ?? '';
  // who wrote a note and the facilitators may remove it
  const canRemove = (userId: string) => data.isFacilitator() || userId === $user.id;

  function add(event: Event) {
    event.preventDefault();
    const value = text.trim();
    if (value === '' || notes.length >= StoryboardStoryMaxNotes) {
      return;
    }
    sendSocketEvent('add_story_note', JSON.stringify({ storyId: story.id, kind, text: value }));
    text = '';
  }

  const remove = (id: string) => sendSocketEvent('delete_story_note', id);
</script>

<section
  class="flex flex-col gap-3 rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30"
  aria-labelledby="story-notes-heading"
  data-testid="story-notes-section"
>
  <h3 id="story-notes-heading" class="text-lg text-gray-700 dark:text-gray-300">{$LL.storyboardNotes()}</h3>

  {#if notes.length === 0}
    <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.storyboardNotesEmpty()}</p>
  {/if}
  <ul class="flex flex-col gap-2">
    {#each notes as note (note.id)}
      <li class="flex items-start gap-2 text-gray-800 dark:text-gray-200" data-testid="story-note">
        <span class="mt-0.5 shrink-0" title={labelOf(note.kind)}>
          {#if note.kind === 'risk'}
            <TriangleAlert class="h-4 w-4 text-red-600 dark:text-red-300" aria-hidden="true" />
          {:else if note.kind === 'question'}
            <CircleHelp class="h-4 w-4 text-blue-600 dark:text-blue-300" aria-hidden="true" />
          {:else if note.kind === 'dependency'}
            <Waypoints class="h-4 w-4 text-purple-600 dark:text-purple-300" aria-hidden="true" />
          {:else}
            <Lightbulb class="h-4 w-4 text-yellow-600 dark:text-yellow-300" aria-hidden="true" />
          {/if}
        </span>
        <div class="min-w-0 flex-1 break-words">
          <span class="font-semibold">{labelOf(note.kind)}</span>
          <span dir="auto">{note.text}</span>
          {#if authorName(note.user_id)}
            <span class="text-sm text-gray-500 dark:text-gray-400">· {authorName(note.user_id)}</span>
          {/if}
        </div>
        {#if canRemove(note.user_id)}
          <button
            type="button"
            class="shrink-0 rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 dark:hover:bg-gray-700 dark:hover:text-red-300"
            aria-label={$LL.storyboardNoteRemove({ text: note.text })}
            title={$LL.storyboardNoteRemove({ text: note.text })}
            data-testid="story-note-remove"
            onclick={() => remove(note.id)}
          >
            <X class="h-4 w-4" aria-hidden="true" />
          </button>
        {/if}
      </li>
    {/each}
  </ul>

  <form class="flex flex-col gap-2 sm:flex-row sm:items-center" onsubmit={add}>
    <div class="sm:w-44 sm:shrink-0">
      <SelectInput
        id="storyNoteKind"
        name="storyNoteKind"
        value={kind}
        aria-label={$LL.storyboardNoteKind()}
        onchange={event => (kind = (event.target as HTMLSelectElement).value as StoryboardStoryNoteKind)}
      >
        {#each kinds as entry (entry.value)}
          <option value={entry.value}>{entry.label}</option>
        {/each}
      </SelectInput>
    </div>
    <input
      class="bg-white dark:bg-gray-900 dark:focus:bg-gray-800 border-gray-200 dark:border-gray-600 border-2 appearance-none
                rounded w-full py-2 px-3 text-gray-700 dark:text-gray-300 leading-tight
                focus:outline-none focus:border-indigo-500 focus:caret-indigo-500 dark:focus:border-yellow-400 dark:focus:caret-yellow-400"
      bind:value={text}
      maxlength={StoryboardNoteMaxLength}
      placeholder={$LL.storyboardNotePlaceholder()}
      aria-label={$LL.storyboardNotePlaceholder()}
      disabled={notes.length >= StoryboardStoryMaxNotes}
      data-testid="story-note-new"
    />
    <button
      type="submit"
      class="shrink-0 rounded p-1 text-gray-600 hover:bg-gray-200 dark:text-gray-300 dark:hover:bg-gray-700"
      aria-label={$LL.storyboardNoteAdd()}
      title={$LL.storyboardNoteAdd()}
      data-testid="story-note-add"
    >
      <Plus class="h-5 w-5" aria-hidden="true" />
    </button>
  </form>
</section>
