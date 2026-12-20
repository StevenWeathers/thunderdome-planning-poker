<script lang="ts">
  import { LL } from '../../i18n/i18n-svelte';
  import type {
    StoryboardGoal,
    StoryboardJourney,
    StoryboardJourneyRow,
    StoryboardPersona,
  } from '../../types/storyboard';
  import { useViewOnly } from '../global/viewOnly';
  import { useSharedBoard } from './sharedBoard';
  import {
    JOURNEY_EMOTIONS,
    JOURNEY_ROWS,
    JOURNEY_TEXT_MAX_LENGTH,
    journeyCell,
    reviseJourneyCell,
  } from './journey';

  interface Props {
    goal: StoryboardGoal;
    journey: StoryboardJourney;
    personas: StoryboardPersona[];
    /** the width of a column, which is narrower while it is collapsed */
    widthOf: (columnId: string) => string;
    collapsed: (columnId: string) => boolean;
    sendSocketEvent: (event: string, data: string) => void;
  }

  let { goal, journey, personas, widthOf, collapsed, sendSocketEvent }: Props = $props();

  const viewOnly = useViewOnly();
  // a shared storyboard shows what is written as text, all of which can be read and printed
  const shared = useSharedBoard();

  const rowLabel = (row: StoryboardJourneyRow) => {
    switch (row) {
      case 'activity':
        return $LL.storyboardJourneyActivity();
      case 'step':
        return $LL.storyboardJourneyStep();
      case 'emotion':
        return $LL.storyboardJourneyEmotion();
      case 'pain_point':
        return $LL.storyboardJourneyPainPoint();
      default:
        return $LL.storyboardJourneyOpportunity();
    }
  };

  const emotionLabel = (level: number) =>
    level === 1
      ? `1 · ${$LL.storyboardJourneyUnhappy()}`
      : level === 5
        ? `5 · ${$LL.storyboardJourneyHappy()}`
        : String(level);

  // rows that say whose emotion or pain it is
  const withPersona = (row: StoryboardJourneyRow) => row === 'emotion' || row === 'pain_point';

  function save(columnId: string, row: StoryboardJourneyRow, changes: { text?: string; emotion?: number; personaId?: string }) {
    const cell = reviseJourneyCell(journeyCell(journey, columnId, row), changes);
    sendSocketEvent(
      'update_journey_cell',
      JSON.stringify({
        columnId,
        row,
        text: cell.text,
        emotion: cell.emotion,
        personaId: cell.personaId ?? '',
      }),
    );
  }

  const field =
    'w-full rounded border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 text-sm text-gray-800 dark:text-gray-100 p-1 disabled:opacity-70';
</script>

<div class="flex gap-4 items-stretch" data-testid="journey-rows">
  {#each goal.columns as goalColumn (goalColumn.id)}
    <div class="flex-shrink-0" style="width: {widthOf(goalColumn.id)}">
      {#if !collapsed(goalColumn.id)}
        <div
          class="flex flex-col gap-2 rounded-lg border border-dashed border-gray-300 dark:border-gray-600 p-2 bg-gray-50 dark:bg-gray-800/50"
          data-testid="journey-column"
        >
          {#if shared}
            {#each JOURNEY_ROWS as row (row)}
              {@const cell = journeyCell(journey, goalColumn.id, row)}
              {@const persona = personas.find(entry => entry.id === cell.personaId)}
              {#if cell.text || cell.emotion}
                <div data-testid="journey-cell" data-row={row}>
                  <div class="text-xs font-semibold uppercase tracking-wide text-gray-600 dark:text-gray-400">
                    {rowLabel(row)}
                  </div>
                  <div class="whitespace-pre-line break-words text-sm text-gray-800 dark:text-gray-100">
                    {#if cell.emotion}<div>{emotionLabel(cell.emotion)}</div>{/if}
                    {cell.text}
                    {#if persona}<div class="text-gray-600 dark:text-gray-400">{persona.name}</div>{/if}
                  </div>
                </div>
              {/if}
            {/each}
          {:else}
          {#each JOURNEY_ROWS as row (row)}
            {@const cell = journeyCell(journey, goalColumn.id, row)}
            {@const id = `journey-${goalColumn.id}-${row}`}
            <div class="flex flex-col gap-1" data-testid="journey-cell" data-row={row}>
              <label for={id} class="text-xs font-semibold uppercase tracking-wide text-gray-600 dark:text-gray-400">
                {rowLabel(row)}
              </label>
              {#if row === 'emotion'}
                <select
                  class={field}
                  disabled={viewOnly()}
                  value={String(cell.emotion)}
                  onchange={e => save(goalColumn.id, row, { emotion: Number((e.currentTarget as HTMLSelectElement).value) })}
                  aria-label={$LL.storyboardJourneyEmotionLevel()}
                  data-testid="journey-emotion"
                >
                  <option value="0">-</option>
                  {#each JOURNEY_EMOTIONS as level (level)}
                    <option value={String(level)}>
                      {emotionLabel(level)}
                    </option>
                  {/each}
                </select>
              {/if}
              <textarea
                {id}
                class={field}
                rows="2"
                maxlength={JOURNEY_TEXT_MAX_LENGTH}
                disabled={viewOnly()}
                value={cell.text}
                onchange={e => save(goalColumn.id, row, { text: (e.currentTarget as HTMLTextAreaElement).value })}
                data-testid="journey-text"
              ></textarea>
              {#if withPersona(row) && personas.length > 0}
                <select
                  class={field}
                  disabled={viewOnly()}
                  value={cell.personaId ?? ''}
                  onchange={e => save(goalColumn.id, row, { personaId: (e.currentTarget as HTMLSelectElement).value })}
                  aria-label="{rowLabel(row)}: {$LL.storyboardJourneyPersona()}"
                  data-testid="journey-persona"
                >
                  <option value="">{$LL.storyboardJourneyAnyPersona()}</option>
                  {#each personas as persona (persona.id)}
                    <option value={persona.id}>{persona.name}</option>
                  {/each}
                </select>
              {/if}
            </div>
          {/each}
          {/if}
        </div>
      {/if}
    </div>
  {/each}
</div>
