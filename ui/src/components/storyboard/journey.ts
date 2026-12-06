import type { StoryboardJourney, StoryboardJourneyCell, StoryboardJourneyRow } from '../../types/storyboard';

/** the rows of a journey from the top down */
export const JOURNEY_ROWS: StoryboardJourneyRow[] = ['activity', 'step', 'emotion', 'pain_point', 'opportunity'];

export const JOURNEY_TEXT_MAX_LENGTH = 500;
export const JOURNEY_EMOTIONS = [1, 2, 3, 4, 5];

/** what is written about a column in a row, a blank cell when nothing is */
export function journeyCell(
  journey: StoryboardJourney | undefined,
  columnId: string,
  row: StoryboardJourneyRow,
): StoryboardJourneyCell {
  return (
    journey?.cells.find(cell => cell.columnId === columnId && cell.row === row) ?? {
      columnId,
      row,
      text: '',
      emotion: 0,
      personaId: '',
    }
  );
}

/** the cell with the changes made to it, as it is sent to the server */
export function reviseJourneyCell(
  cell: StoryboardJourneyCell,
  changes: Partial<Pick<StoryboardJourneyCell, 'text' | 'emotion' | 'personaId'>>,
): StoryboardJourneyCell {
  return { ...cell, ...changes, personaId: changes.personaId ?? cell.personaId ?? '' };
}
