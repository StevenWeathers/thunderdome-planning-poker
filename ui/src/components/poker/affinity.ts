import type { PokerStory } from '../../types/poker';

/** the column every game has, for stories the team can't size */
export const UNSURE_COLUMN = '?';
/** where cards not yet sized are, which is no column */
export const UNSIZED = '';

/** the size columns of a game: its allowed values in order without the coffee card, then "?" */
export function affinityColumns(points: string[]): string[] {
  return [...points.filter(point => point !== UNSURE_COLUMN && !point.startsWith('☕')), UNSURE_COLUMN];
}

/** the column a card shows in, unsized when the game no longer has the one it was put in */
export function columnOf(story: PokerStory, columns: string[]): string {
  return story.affinityColumn && columns.includes(story.affinityColumn) ? story.affinityColumn : UNSIZED;
}

/** the cards of each column and of the unsized pile, in story order as cards have no ranking */
export function boardCards(plans: PokerStory[], columns: string[]): Record<string, PokerStory[]> {
  const cards: Record<string, PokerStory[]> = Object.fromEntries([UNSIZED, ...columns].map(column => [column, []]));
  for (const story of plans) {
    cards[columnOf(story, columns)].push(story);
  }

  return cards;
}
