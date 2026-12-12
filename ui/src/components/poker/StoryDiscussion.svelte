<script lang="ts">
  import { untrack } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { linksInNewTab } from './linksInNewTab';

  import type { PokerStory } from '../../types/poker';

  interface Props {
    story: Pick<PokerStory, 'id' | 'name' | 'notes' | 'finalRationale' | 'needsInfo' | 'needsInfoNote'>;
    /** facilitators can change the notes and the reason for the points */
    editable?: boolean;
    /** leave the reason for the points to something else on the page that already asks for it */
    withRationale?: boolean;
    onSaveNotes?: (notes: string) => void;
    onSaveRationale?: (rationale: string) => void;
    /** shows the field for marking the story as needing more information */
    onSaveNeedsInfo?: (needsInfo: boolean, note: string) => void;
  }

  let {
    story,
    editable = false,
    withRationale = true,
    onSaveNotes = () => {},
    onSaveRationale = () => {},
    onSaveNeedsInfo,
  }: Props = $props();

  // the editor starts from what was saved and is not told of later changes
  let notes = $state(untrack(() => story.notes ?? ''));
  let rationale = $state(untrack(() => story.finalRationale ?? ''));
  let needsInfo = $state(untrack(() => story.needsInfo ?? false));
  let needsInfoNote = $state(untrack(() => story.needsInfoNote ?? ''));
  const NEEDS_INFO_NOTE_MAX = 140;

  // what was last saved, to send only what changed
  let saved = untrack(() => ({
    notes: story.notes ?? '',
    rationale: story.finalRationale ?? '',
    needsInfo: story.needsInfo ?? false,
    needsInfoNote: story.needsInfoNote ?? '',
  }));

  // one button for the whole panel
  function save() {
    const nextNote = needsInfo ? needsInfoNote.trim() : '';
    if (notes !== saved.notes) {
      onSaveNotes(notes);
    }
    if (withRationale && rationale.trim() !== saved.rationale.trim()) {
      onSaveRationale(rationale.trim());
    }
    if (onSaveNeedsInfo && (needsInfo !== saved.needsInfo || nextNote !== saved.needsInfoNote)) {
      onSaveNeedsInfo(needsInfo, nextNote);
    }
    saved = { notes, rationale, needsInfo, needsInfoNote: nextNote };
  }
</script>

{#if editable}
  <div
    class="space-y-4 rounded-lg bg-white dark:bg-gray-800 shadow-lg border-s-4 border-indigo-500 dark:border-sky-400 p-4"
    data-testid="story-discussion"
  >
    <div>
      <div class="text-gray-700 dark:text-gray-300 mb-2 font-bold">{$LL.pokerDiscussionNotesOptional()}</div>
      <RichTextEditor content={story.notes ?? ''} label={$LL.pokerDiscussionNotesOptional()} id="notes-{story.id}" onChange={(html: string) => (notes = html)} />
    </div>
    {#if withRationale}
    <div>
      <label class="block text-gray-700 dark:text-gray-300 mb-2 font-bold" for="rationale-{story.id}">
        {$LL.pokerFinalRationale()}
      </label>
      <textarea
        id="rationale-{story.id}"
        class="block w-full px-5 py-3 rounded-lg outline-none transition-all duration-300 bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white focus:ring-2 focus:ring-purple-500 dark:focus:ring-purple-400"
        rows="2"
        maxlength="500"
        bind:value={rationale}
        data-testid="story-rationale-input"
      ></textarea>
    </div>
    {/if}
    {#if onSaveNeedsInfo}
      <div>
        <label class="flex items-center gap-2 font-bold text-gray-700 dark:text-gray-300">
          <input type="checkbox" bind:checked={needsInfo} class="h-4 w-4" data-testid="story-needsinfo-toggle" />
          {$LL.pokerNeedsInfo()}
        </label>
        {#if needsInfo}
          <div class="mt-2">
            <TextInput
              bind:value={needsInfoNote}
              maxlength={NEEDS_INFO_NOTE_MAX}
              placeholder={$LL.pokerNeedsInfoNote()}
              aria-label={$LL.pokerNeedsInfoNote()}
              class="!py-2 !text-base"
              data-testid="story-needsinfo-note"
            />
          </div>
        {/if}
      </div>
    {/if}
    <div class="text-end">
      <SolidButton onClick={save} testid="story-discussion-save">{$LL.save()}</SolidButton>
    </div>
  </div>
{:else if story.notes || story.finalRationale || story.needsInfo}
  <div
    class="space-y-3 rounded-lg bg-white dark:bg-gray-800 shadow-lg border-s-4 border-indigo-500 dark:border-sky-400 p-4 dark:text-gray-300"
    data-testid="story-discussion"
  >
    {#if story.needsInfo}
      <div class="font-bold text-yellow-800 dark:text-yellow-400" data-testid="story-needsinfo">
        {$LL.pokerNeedsInfo()}{story.needsInfoNote ? `: ${story.needsInfoNote}` : ''}
      </div>
    {/if}
    {#if story.notes}
      <div>
        <div class="font-bold">{$LL.pokerDiscussionNotes()}</div>
        <!-- sanitized by the server -->
        <div class="unreset [&_img]:h-auto [&_img]:max-w-full" use:linksInNewTab data-testid="story-notes">
          {@html story.notes}
        </div>
      </div>
    {/if}
    {#if story.finalRationale}
      <div>
        <div class="font-bold">{$LL.pokerFinalRationaleShown()}</div>
        <p class="break-words" data-testid="story-rationale">{story.finalRationale}</p>
      </div>
    {/if}
  </div>
{/if}
