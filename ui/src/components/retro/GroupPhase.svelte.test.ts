import { describe, it, expect, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import GroupPhase from './GroupPhase.svelte';
import { CLAIM_HEARTBEAT_MS } from './claims';

const item = (id: string, groupId: string) => ({
  id,
  type: 'worked_well',
  content: `Item ${id}`,
  userId: 'user-1',
  groupId,
  comments: [],
  reactions: [],
});

const group = (id: string, itemIds: string[] = [], name = '') => ({
  id,
  name,
  items: itemIds.map(itemId => item(itemId, id)),
});

const setup = (initialGroups: ReturnType<typeof group>[], extraProps: Record<string, unknown> = {}) => {
  // deeply reactive, as it is when passed in by the retro page
  const groups = $state(initialGroups);
  user.create({ id: 'user-1', name: 'Alex Doe', rank: 'warrior', locale: 'en' } as any);

  const handleItemChange = vi.fn();
  const { container } = render(GroupPhase, { groups, handleItemChange, ...extraProps });

  const shownIds = () =>
    Array.from(container.querySelectorAll<HTMLElement>('[data-testid="retro-group"] [data-groupid]')).map(
      el => el.dataset.groupid,
    );
  const newGroup = () => {
    const tile = container.querySelector('[data-testid="retro-new-group"]');

    return tile
      ? {
          id: tile.querySelector<HTMLElement>('[data-groupid]')!.dataset.groupid,
          visible: !tile.classList.contains('invisible'),
        }
      : undefined;
  };
  const dispatch = (
    type: 'consider' | 'finalize',
    groupId: string,
    items: any[],
    itemId: string,
    trigger = '',
    source = 'pointer',
  ) =>
    container
      .querySelector(`[data-groupid="${groupId}"]`)!
      .dispatchEvent(new CustomEvent(type, { detail: { items, info: { id: itemId, trigger, source } } }));

  return { container, handleItemChange, shownIds, newGroup, dispatch };
};

describe('GroupPhase', () => {
  it('hides empty groups, keeping one invisible as the new group target', () => {
    const { shownIds, newGroup } = setup([group('a'), group('b', ['1']), group('c'), group('d', ['2', '3'])]);

    expect(shownIds()).toEqual(['b', 'd']);
    expect(newGroup()).toEqual({ id: 'c', visible: false });
  });

  it('keeps empty groups that have been named', () => {
    const { shownIds } = setup([group('a', [], 'Tooling'), group('b', ['1']), group('c')]);

    expect(shownIds()).toEqual(['a', 'b']);
  });

  it('offers the new group target while dragging and moves the item into it', async () => {
    const { handleItemChange, shownIds, newGroup, dispatch } = setup([group('a', ['1', '2']), group('b')]);

    dispatch('consider', 'a', [item('2', 'a')], '1');
    await expect.poll(() => newGroup()?.visible).toBe(true);

    dispatch('finalize', 'b', [item('1', 'b')], '1');
    dispatch('finalize', 'a', [item('2', 'a')], '1');

    await expect.poll(shownIds).toEqual(['a', 'b']);
    expect(newGroup()).toBeUndefined();
    expect(handleItemChange).toHaveBeenCalledExactlyOnceWith('1', 'b');
  });

  it('removes an emptied group only after the drag is finished', async () => {
    const { shownIds, newGroup, dispatch } = setup([group('a', ['1']), group('b', ['2']), group('c')]);

    dispatch('consider', 'a', [], '1');
    await expect.poll(() => newGroup()?.visible).toBe(true);
    expect(shownIds()).toEqual(['a', 'b']);

    dispatch('finalize', 'b', [item('2', 'b'), item('1', 'b')], '1');
    dispatch('finalize', 'a', [], '1');

    await expect.poll(shownIds).toEqual(['b']);
    expect(newGroup()?.visible).toBe(false);
  });

  it('stays in drag mode between keyboard moves', async () => {
    const { newGroup, dispatch } = setup([group('a', ['1', '2']), group('b', ['3']), group('c')]);

    dispatch('consider', 'a', [item('1', 'a'), item('2', 'a')], '1', 'dragStarted', 'keyboard');
    dispatch('finalize', 'b', [item('3', 'b'), item('1', 'b')], '1', 'droppedIntoZone', 'keyboard');
    await expect.poll(() => newGroup()?.visible).toBe(true);

    dispatch('consider', 'b', [item('3', 'b'), item('1', 'b')], '1', 'dragStopped', 'keyboard');
    await expect.poll(() => newGroup()?.visible).toBe(false);
  });
});

describe('GroupPhase claims', () => {
  const people = [
    { id: 'user-1', name: 'Alex Doe' },
    { id: 'user-2', name: 'Sam Roe' },
  ];

  const sentEvents = (sendSocketEvent: ReturnType<typeof vi.fn>, type: string) =>
    sendSocketEvent.mock.calls.filter(([event]) => event === type).map(([, value]) => JSON.parse(value));

  it('claims a card while it is dragged and lets go when dropped', async () => {
    const sendSocketEvent = vi.fn();
    const { dispatch } = setup([group('a', ['1', '2']), group('b')], { sendSocketEvent, users: people });

    dispatch('consider', 'a', [item('2', 'a')], '1');

    await expect.poll(() => sentEvents(sendSocketEvent, 'item_drag_start')).toEqual([{ itemId: '1' }]);

    dispatch('finalize', 'b', [item('1', 'b')], '1');

    await expect.poll(() => sentEvents(sendSocketEvent, 'item_drag_end')).toEqual([{ itemId: '1' }]);
  });

  it('renews the claim while the card is held', async () => {
    vi.useFakeTimers();
    try {
      const sendSocketEvent = vi.fn();
      const { dispatch } = setup([group('a', ['1', '2']), group('b')], { sendSocketEvent, users: people });

      dispatch('consider', 'a', [item('2', 'a')], '1');
      await vi.advanceTimersByTimeAsync(CLAIM_HEARTBEAT_MS * 2 + 100);

      expect(sentEvents(sendSocketEvent, 'item_drag_start').length).toBeGreaterThanOrEqual(3);
      expect(sentEvents(sendSocketEvent, 'item_drag_end')).toHaveLength(0);
    } finally {
      vi.useRealTimers();
    }
  });

  it('shows who has a card, and keeps everyone else from picking it up', () => {
    const { container } = setup([group('a', ['1', '2'])], { users: people, claims: { 'item:1': 'user-2' } });

    const claimed = container.querySelector<HTMLElement>('[data-itemid="1"]')!;
    expect(claimed.dataset.claimed).toBe('true');
    expect(claimed.hasAttribute('inert')).toBe(true);
    expect(claimed.querySelector('[data-testid="retro-item-claimed"]')?.textContent).toContain(
      'Sam Roe is moving this card',
    );

    const free = container.querySelector<HTMLElement>('[data-itemid="2"]')!;
    expect(free.dataset.claimed).toBeUndefined();
    expect(free.hasAttribute('inert')).toBe(false);
    expect(free.querySelector('[data-testid="retro-item-claimed"]')).toBeNull();
  });

  it('names someone it does not know as someone', () => {
    const { container } = setup([group('a', ['1'])], { users: people, claims: { 'item:1': 'stranger' } });

    expect(container.querySelector('[data-testid="retro-item-claimed"]')?.textContent).toContain(
      'Someone is moving this card',
    );
  });

  it('shows who is renaming a group, and locks its name', () => {
    const { container } = setup([group('a', ['1'], 'Tooling')], { users: people, claims: { 'group:a': 'user-2' } });

    expect(container.querySelector('[data-testid="retro-group-claimed"]')?.textContent).toContain(
      'Sam Roe is renaming this group',
    );
    expect(container.querySelector<HTMLInputElement>('#groupName_a')!.disabled).toBe(true);
  });

  it('claims the group name while it has focus', async () => {
    const sendSocketEvent = vi.fn();
    const { container } = setup([group('a', ['1'], 'Tooling')], { sendSocketEvent, users: people });
    const input = container.querySelector<HTMLInputElement>('#groupName_a')!;

    input.focus();
    await expect.poll(() => sentEvents(sendSocketEvent, 'group_edit_start')).toEqual([{ groupId: 'a' }]);

    input.blur();
    await expect.poll(() => sentEvents(sendSocketEvent, 'group_edit_end')).toEqual([{ groupId: 'a' }]);
  });

  it('shows nothing when no one is moving anything', () => {
    const { container } = setup([group('a', ['1'], 'Tooling')], { users: people });

    expect(container.querySelector('[data-claimed]')).toBeNull();
    expect(container.querySelector('[data-testid="retro-group-claimed"]')).toBeNull();
    expect(container.querySelector<HTMLInputElement>('#groupName_a')!.disabled).toBe(false);
  });
});
