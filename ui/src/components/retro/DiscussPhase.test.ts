import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import DiscussPhase from './DiscussPhase.svelte';

const item = (id: string, groupId: string, content: string) => ({
  id,
  groupId,
  content,
  type: 'worked',
  userId: 'someone',
  comments: [],
  reactions: [],
  tags: [],
});

const groups = [
  { id: 'g1', name: 'Deploys', voteCount: 5, discussed: false, items: [item('i1', 'g1', 'Deploys are slow')] },
  { id: 'g2', name: 'Meetings', voteCount: 2, discussed: true, items: [item('i2', 'g2', 'Too many meetings')] },
  { id: 'g3', name: 'Docs', voteCount: 0, discussed: false, items: [item('i3', 'g3', 'Docs are stale')] },
  { id: 'g4', name: 'Empty', voteCount: 0, discussed: false, items: [] },
];

const setup = (props: Record<string, unknown> = {}) => {
  user.create({ id: 'facilitator', name: 'Facilitator', rank: 'REGISTERED', locale: 'en' } as any);
  const sendSocketEvent = vi.fn();

  return {
    sendSocketEvent,
    ...render(DiscussPhase, {
      groups,
      focusGroupId: 'g1',
      columnColors: { worked: 'green' },
      sendSocketEvent,
      ...props,
    }),
  };
};

const listed = (name: string) => page.getByTestId('retro-discuss-group').filter({ hasText: name });

describe('DiscussPhase component', () => {
  it('lists the groups with their votes and leaves out those without feedback', async () => {
    setup();

    await expect.element(listed('Deploys')).toHaveTextContent('5 votes');
    await expect.element(listed('Meetings')).toHaveTextContent('2 votes');
    await expect.element(listed('Docs')).toHaveTextContent('No votes');
    expect(listed('Empty').query()).toBeNull();
  });

  it('shows the group being discussed to everyone', async () => {
    setup({ focusGroupId: 'g2' });

    await expect.element(page.getByText('Too many meetings')).toBeVisible();
    expect(page.getByText('Deploys are slow').query()).toBeNull();
    await expect.element(listed('Meetings')).toHaveTextContent('Now discussing');
    expect(listed('Deploys').element().textContent).not.toContain('Now discussing');
  });

  it('marks the groups that were discussed', async () => {
    setup();

    expect(listed('Meetings').element().querySelector('[data-testid="retro-discuss-done"]')).not.toBeNull();
    expect(listed('Deploys').element().querySelector('[data-testid="retro-discuss-done"]')).toBeNull();
  });

  it('starts on the first group when none is focused', async () => {
    setup({ focusGroupId: '' });

    await expect.element(page.getByText('Deploys are slow')).toBeVisible();
  });

  it('says so when there is nothing to discuss', async () => {
    setup({ groups: [groups[3]] });

    await expect.element(page.getByTestId('retro-discuss-empty')).toBeVisible();
  });

  it('starts an action item for the group being looked at', async () => {
    const onAddAction = vi.fn();
    setup({ onAddAction });

    await page.getByTestId('retro-discuss-add-action').click();
    expect(onAddAction).toHaveBeenLastCalledWith(expect.objectContaining({ id: 'g1', name: 'Deploys' }));

    await listed('Docs').click();
    await page.getByTestId('retro-discuss-add-action').click();
    expect(onAddAction).toHaveBeenLastCalledWith(expect.objectContaining({ id: 'g3' }));
  });

  it('has no action item button when nothing handles it', async () => {
    setup();

    expect(page.getByTestId('retro-discuss-add-action').query()).toBeNull();
  });

  describe('as a facilitator', () => {
    it('focuses the group that is chosen', async () => {
      const { sendSocketEvent } = setup({ isFacilitator: true });

      await listed('Docs').click();

      expect(sendSocketEvent).toHaveBeenCalledWith('focus_group', JSON.stringify({ groupId: 'g3' }));
    });

    it('marks the group as discussed and back', async () => {
      const { sendSocketEvent } = setup({ isFacilitator: true });

      await page.getByTestId('retro-discuss-toggle').click();

      expect(sendSocketEvent).toHaveBeenCalledWith(
        'group_discussed',
        JSON.stringify({ groupId: 'g1', discussed: true }),
      );
    });

    it('offers to unmark a group that was discussed', async () => {
      const { sendSocketEvent } = setup({ isFacilitator: true, focusGroupId: 'g2' });

      await expect.element(page.getByTestId('retro-discuss-toggle')).toHaveTextContent('Mark as not discussed');
      await page.getByTestId('retro-discuss-toggle').click();

      expect(sendSocketEvent).toHaveBeenCalledWith(
        'group_discussed',
        JSON.stringify({ groupId: 'g2', discussed: false }),
      );
    });

    it('moves on to the next group that was not discussed', async () => {
      const { sendSocketEvent } = setup({ isFacilitator: true });

      await page.getByTestId('retro-discuss-next').click();

      // the one after Deploys was discussed already
      expect(sendSocketEvent).toHaveBeenCalledWith('focus_group', JSON.stringify({ groupId: 'g3' }));
    });

    it('has no next group once every other group was discussed', async () => {
      setup({
        isFacilitator: true,
        groups: groups.map(g => ({ ...g, discussed: g.id !== 'g1' })),
      });

      expect(page.getByTestId('retro-discuss-next').query()).toBeNull();
    });
  });

  describe('as a participant', () => {
    it('has no controls', async () => {
      setup();

      expect(page.getByTestId('retro-discuss-toggle').query()).toBeNull();
      expect(page.getByTestId('retro-discuss-next').query()).toBeNull();
    });

    it('can look at another group without moving everyone', async () => {
      const { sendSocketEvent } = setup();

      await listed('Docs').click();

      await expect.element(page.getByText('Docs are stale')).toBeVisible();
      await expect.element(page.getByTestId('retro-discuss-looking')).toBeVisible();
      expect(sendSocketEvent).not.toHaveBeenCalled();
    });

    it('returns to the group being discussed', async () => {
      setup();
      await listed('Docs').click();

      await page.getByTestId('retro-discuss-back').click();

      await expect.element(page.getByText('Deploys are slow')).toBeVisible();
      expect(page.getByTestId('retro-discuss-looking').query()).toBeNull();
    });

    it('follows the facilitator when the group changes', async () => {
      const view = setup();
      await listed('Docs').click();

      await view.rerender({ focusGroupId: 'g2' });

      await expect.element(page.getByText('Too many meetings')).toBeVisible();
      expect(page.getByTestId('retro-discuss-looking').query()).toBeNull();
    });
  });
});
