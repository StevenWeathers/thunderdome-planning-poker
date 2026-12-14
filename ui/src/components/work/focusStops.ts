import type { PageAction } from './shortcuts';

// Moving the focus with the keyboard between the cards of a page, which may stand in columns.
interface Options {
  /** the cards, in the order they are read */
  stops: () => HTMLElement[];
  /** the column a card stands in */
  laneOf: (stop: HTMLElement) => HTMLElement;
  /** what the keys' ids start with */
  id: string;
  labels: { next: string; previous: string; left: string; right: string };
}

export function focusElement(element: HTMLElement | null | undefined) {
  element?.focus();
  element?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
}

/** the card the focus is on or in */
export const focusedStop = (stops: HTMLElement[]) => stops.find(stop => stop.contains(document.activeElement)) ?? null;

/** J, K and the arrows, which move between cards and across their columns */
export function focusStopActions({ stops, laneOf, id, labels }: Options): PageAction[] {
  function step(by: 1 | -1) {
    const found = stops();
    const current = focusedStop(found);
    const index = current ? found.indexOf(current) : -1;
    if (index < 0) {
      focusElement(found.at(by > 0 ? 0 : -1));
      return;
    }
    focusElement(found[Math.min(Math.max(index + by, 0), found.length - 1)]);
  }

  // to the same place in the next column that way
  function across(arrow: 1 | -1) {
    const found = stops();
    const current = focusedStop(found);
    if (!current) {
      return;
    }
    const lanes = [...new Set(found.map(laneOf))];
    const lane = laneOf(current);
    // right to left, the columns run the other way
    const by = getComputedStyle(lane).direction === 'rtl' ? -arrow : arrow;
    const next = lanes[lanes.indexOf(lane) + by];
    if (!next) {
      return;
    }
    const row = found.filter(stop => laneOf(stop) === lane).indexOf(current);
    const inNext = found.filter(stop => laneOf(stop) === next);
    focusElement(inNext[Math.min(row, inNext.length - 1)]);
  }

  const key = { hidden: true };
  // the arrows are left to scroll the page until a card has the focus
  const onStop = { ...key, when: () => focusedStop(stops()) !== null };
  const next = { label: labels.next, run: () => step(1) };
  const previous = { label: labels.previous, run: () => step(-1) };

  return [
    { ...key, ...next, id: `${id}-next`, key: 'j' },
    { ...onStop, ...next, id: `${id}-next-arrow`, key: 'ArrowDown' },
    { ...key, ...previous, id: `${id}-previous`, key: 'k' },
    { ...onStop, ...previous, id: `${id}-previous-arrow`, key: 'ArrowUp' },
    { ...onStop, id: `${id}-left`, key: 'ArrowLeft', label: labels.left, run: () => across(-1) },
    { ...onStop, id: `${id}-right`, key: 'ArrowRight', label: labels.right, run: () => across(1) },
  ];
}
