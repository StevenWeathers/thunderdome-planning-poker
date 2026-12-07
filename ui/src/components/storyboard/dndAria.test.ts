import { describe, it, expect, vi, beforeEach } from 'vitest';

const { setAriaStrings } = vi.hoisted(() => ({ setAriaStrings: vi.fn() }));
vi.mock('svelte-dnd-action', () => ({ setAriaStrings, alertToScreenReader: vi.fn() }));

import { localizeDndAria } from './dndAria';

// the translations the announcements use, which are in the page's language
const LL = new Proxy(
  {},
  {
    get: (_, key: string) => (args?: object) => `${key}:${JSON.stringify(args ?? {})}`,
  },
) as never;

describe('localizeDndAria', () => {
  beforeEach(() => setAriaStrings.mockClear());

  it('words every announcement of the library from the translations', () => {
    localizeDndAria(LL);

    const strings = setAriaStrings.mock.calls[0][0];
    expect(Object.keys(strings).sort()).toEqual(
      [
        'dragStarted',
        'dropped',
        'movedToPosition',
        'movedToZoneEnd',
        'movedToZoneStart',
        'zoneActiveInstruction',
        'zoneDragDisabledInstruction',
      ].sort(),
    );
    expect(strings.dropped({ itemLabel: 'Cart' })).toBe('storyboardDndDropped:{"item":"Cart"}');
    expect(strings.movedToPosition({ itemLabel: 'Cart', zoneLabel: 'Pay', position: 2 })).toBe(
      'storyboardDndMovedToPosition:{"item":"Cart","zone":"Pay","position":2}',
    );
    expect(strings.movedToZoneEnd({ itemLabel: 'Cart', zoneLabel: 'Pay' })).toContain('storyboardDndMovedToEnd');
    expect(strings.movedToZoneStart({ itemLabel: 'Cart', zoneLabel: 'Pay' })).toContain('storyboardDndMovedToStart');
    expect(strings.zoneActiveInstruction()).toBe('storyboardDndZoneActive:{}');
    expect(strings.zoneDragDisabledInstruction).toBe('storyboardDndZoneDisabled:{}');
  });

  it('says whether the item can go to other lists when the drag starts', () => {
    localizeDndAria(LL);
    const { dragStarted } = setAriaStrings.mock.calls[0][0];

    expect(dragStarted({ itemLabel: 'Cart', zoneLabel: 'Pay', canMoveBetweenZones: true })).toContain(
      'DragStartedBetween',
    );
    expect(dragStarted({ itemLabel: 'Cart', zoneLabel: 'Pay', canMoveBetweenZones: false })).toBe(
      'storyboardDndDragStarted:{"item":"Cart","zone":"Pay"}',
    );
  });
});
