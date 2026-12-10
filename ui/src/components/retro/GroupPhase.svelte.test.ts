import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import GroupPhase from './GroupPhase.svelte';
import { CLAIM_HEARTBEAT_MS } from '../../claims.svelte';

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
  const handleMergeGroups = vi.fn();
  const handleUngroup = vi.fn();
  const { container } = render(GroupPhase, {
    groups,
    handleItemChange,
    handleMergeGroups,
    handleUngroup,
    ...extraProps,
  });

  const shownIds = () =>
    Array.from(container.querySelectorAll<HTMLElement>('[data-testid="retro-group"] [data-groupid]')).map(
      el => el.dataset.groupid,
    );
  const newGroupTile = () => container.querySelector<HTMLElement>('[data-testid="retro-new-group"]');
  const newGroupVisible = () => !!newGroupTile() && !newGroupTile()!.classList.contains('hidden');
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
  const choose = (select: HTMLSelectElement, value: string) => {
    select.value = value;
    select.dispatchEvent(new Event('change', { bubbles: true }));
  };

  return {
    container,
    handleItemChange,
    handleMergeGroups,
    handleUngroup,
    shownIds,
    newGroupVisible,
    dispatch,
    choose,
  };
};

describe('GroupPhase', () => {
  it('shows the groups that have cards, and how many', () => {
    const { shownIds, container } = setup([group('a'), group('b', ['1']), group('c'), group('d', ['2', '3'])]);

    expect(shownIds()).toEqual(['b', 'd']);
    expect(
      Array.from(container.querySelectorAll('[data-testid="retro-group-count"]')).map(e => e.textContent?.trim()),
    ).toEqual(['1 card', '2 cards']);
  });

  it('says so when there is nothing to group', () => {
    const { container } = setup([]);

    expect(container.querySelector('[data-testid="retro-no-groups"]')).not.toBeNull();
  });

  it('offers a place to start a new group only while dragging', async () => {
    const { newGroupVisible, dispatch } = setup([group('a', ['1', '2']), group('b', ['3'])]);

    expect(newGroupVisible()).toBe(false);

    dispatch('consider', 'a', [item('2', 'a')], '1');
    await expect.poll(newGroupVisible).toBe(true);
  });

  it('asks the server for a new group when a card is dropped on that place', async () => {
    const { handleItemChange, newGroupVisible, dispatch } = setup([group('a', ['1', '2']), group('b', ['3'])]);

    dispatch('consider', 'a', [item('2', 'a')], '1');
    await expect.poll(newGroupVisible).toBe(true);

    dispatch('consider', 'new', [item('1', 'new')], '1');
    dispatch('finalize', 'new', [item('1', 'new')], '1');
    dispatch('finalize', 'a', [item('2', 'a')], '1');

    await expect.poll(newGroupVisible).toBe(false);
    expect(handleItemChange).toHaveBeenCalledExactlyOnceWith('1', '');
  });

  it('moves a card into another group when dropped there', async () => {
    const { handleItemChange, shownIds, dispatch } = setup([group('a', ['1', '2']), group('b', ['3'])]);

    dispatch('consider', 'a', [item('2', 'a')], '1');
    dispatch('consider', 'b', [item('3', 'b'), item('1', 'b')], '1');
    dispatch('finalize', 'b', [item('3', 'b'), item('1', 'b')], '1');
    dispatch('finalize', 'a', [item('2', 'a')], '1');

    await expect.poll(shownIds).toEqual(['a', 'b']);
    expect(handleItemChange).toHaveBeenCalledExactlyOnceWith('1', 'b');
  });

  it('removes an emptied group only after the drag is finished', async () => {
    const { shownIds, dispatch } = setup([group('a', ['1']), group('b', ['2'])]);

    dispatch('consider', 'a', [], '1');
    expect(shownIds()).toEqual(['a', 'b']);

    dispatch('finalize', 'b', [item('2', 'b'), item('1', 'b')], '1');
    dispatch('finalize', 'a', [], '1');

    await expect.poll(shownIds).toEqual(['b']);
  });

  it('stays in drag mode between keyboard moves', async () => {
    const { newGroupVisible, dispatch } = setup([group('a', ['1', '2']), group('b', ['3'])]);

    dispatch('consider', 'a', [item('1', 'a'), item('2', 'a')], '1', 'dragStarted', 'keyboard');
    dispatch('finalize', 'b', [item('3', 'b'), item('1', 'b')], '1', 'droppedIntoZone', 'keyboard');
    await expect.poll(newGroupVisible).toBe(true);

    dispatch('consider', 'b', [item('3', 'b'), item('1', 'b')], '1', 'dragStopped', 'keyboard');
    await expect.poll(newGroupVisible).toBe(false);
  });
});

describe('GroupPhase move menu', () => {
  const menus = (container: HTMLElement, itemId: string) =>
    container.querySelector<HTMLSelectElement>(`[data-itemid="${itemId}"] [data-testid="retro-move-to-group"]`);

  it('moves a card to another group without dragging', () => {
    const { container, handleItemChange, choose } = setup([
      group('a', ['1', '2'], 'Tooling'),
      group('b', ['3'], 'Docs'),
    ]);

    const menu = menus(container, '1')!;
    expect(menu.getAttribute('aria-label')).toBe('Move to group');
    expect(Array.from(menu.options).map(o => o.textContent?.trim())).toEqual(['Move to…', 'Docs', 'Remove from group']);

    choose(menu, 'b');

    expect(handleItemChange).toHaveBeenCalledExactlyOnceWith('1', 'b');
    expect(menu.value).toBe('');
  });

  it('takes a card out of a group by asking for a new one', () => {
    const { container, handleItemChange, choose } = setup([group('a', ['1', '2']), group('b', ['3'])]);

    choose(menus(container, '1')!, '__new__');

    expect(handleItemChange).toHaveBeenCalledExactlyOnceWith('1', '');
  });

  it('numbers groups that have no name', () => {
    const { container } = setup([group('a', ['1']), group('b', ['2'])]);

    expect(Array.from(menus(container, '1')!.options).map(o => o.textContent?.trim())).toEqual(['Move to…', 'Group 2']);
  });

  it('has nothing to offer a lone card in a lone group', () => {
    const { container } = setup([group('a', ['1'])]);

    expect(menus(container, '1')).toBeNull();
  });
});

describe('GroupPhase merge and ungroup', () => {
  const facilitator = { isFacilitator: true };

  it('leaves merge and ungroup to facilitators', () => {
    const { container } = setup([group('a', ['1', '2']), group('b', ['3'])]);

    expect(container.querySelector('[data-testid="retro-group-merge"]')).toBeNull();
    expect(container.querySelector('[data-testid="retro-group-ungroup"]')).toBeNull();
  });

  it('merges a group into another once confirmed', async () => {
    const { container, handleMergeGroups, choose } = setup(
      [group('a', ['1'], 'Tooling'), group('b', ['2'], 'Docs')],
      facilitator,
    );

    choose(container.querySelector<HTMLSelectElement>('#merge_a')!, 'b');

    expect(handleMergeGroups).not.toHaveBeenCalled();
    await expect.element(page.getByText('Merge Tooling into Docs?', { exact: false })).toBeVisible();
    await page.getByTestId('confirm-confirm').click();

    expect(handleMergeGroups).toHaveBeenCalledExactlyOnceWith('a', 'b');
  });

  it('does nothing when the merge is called off', async () => {
    const { container, handleMergeGroups, choose } = setup([group('a', ['1']), group('b', ['2'])], facilitator);

    choose(container.querySelector<HTMLSelectElement>('#merge_a')!, 'b');
    await page.getByTestId('confirm-cancel').click();

    expect(handleMergeGroups).not.toHaveBeenCalled();
  });

  it('ungroups a group of several cards once confirmed', async () => {
    const { container, handleUngroup } = setup([group('a', ['1', '2'], 'Tooling'), group('b', ['3'])], facilitator);

    // a group with a single card has nothing to separate
    expect(container.querySelectorAll('[data-testid="retro-group-ungroup"]')).toHaveLength(1);

    await page.getByRole('button', { name: 'Ungroup Tooling' }).click();
    expect(handleUngroup).not.toHaveBeenCalled();
    await page.getByTestId('confirm-confirm').click();

    expect(handleUngroup).toHaveBeenCalledExactlyOnceWith('a');
  });

  it('keeps merge and ungroup out of the other phases', () => {
    const { container } = setup([group('a', ['1', '2']), group('b', ['3'])], { isFacilitator: true, phase: 'vote' });

    expect(container.querySelector('[data-testid="retro-group-merge"]')).toBeNull();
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
    const { dispatch } = setup([group('a', ['1', '2']), group('b', ['3'])], { sendSocketEvent, users: people });

    dispatch('consider', 'a', [item('2', 'a')], '1');

    await expect.poll(() => sentEvents(sendSocketEvent, 'item_drag_start')).toEqual([{ itemId: '1' }]);

    dispatch('finalize', 'b', [item('1', 'b')], '1');

    await expect.poll(() => sentEvents(sendSocketEvent, 'item_drag_end')).toEqual([{ itemId: '1' }]);
  });

  it('renews the claim while the card is held', async () => {
    vi.useFakeTimers();
    try {
      const sendSocketEvent = vi.fn();
      const { dispatch } = setup([group('a', ['1', '2']), group('b', ['3'])], { sendSocketEvent, users: people });

      dispatch('consider', 'a', [item('2', 'a')], '1');
      await vi.advanceTimersByTimeAsync(CLAIM_HEARTBEAT_MS * 2 + 100);

      expect(sentEvents(sendSocketEvent, 'item_drag_start').length).toBeGreaterThanOrEqual(3);
      expect(sentEvents(sendSocketEvent, 'item_drag_end')).toHaveLength(0);
    } finally {
      vi.useRealTimers();
    }
  });

  it('shows who has a card, and keeps everyone else from picking it up', () => {
    const { container } = setup([group('a', ['1', '2'])], {
      users: people,
      claims: { 'item:1': { userId: 'user-2' } },
    });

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
    const { container } = setup([group('a', ['1'])], { users: people, claims: { 'item:1': { userId: 'stranger' } } });

    expect(container.querySelector('[data-testid="retro-item-claimed"]')?.textContent).toContain(
      'Someone is moving this card',
    );
  });

  it('shows who is renaming a group, and locks its name', () => {
    const { container } = setup([group('a', ['1'], 'Tooling')], {
      users: people,
      claims: { 'group:a': { userId: 'user-2' } },
    });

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
