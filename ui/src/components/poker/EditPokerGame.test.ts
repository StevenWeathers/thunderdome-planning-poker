import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import EditPokerGame from './EditPokerGame.svelte';

describe('EditPokerGame component', () => {
  it('saves generated join and facilitator codes', async () => {
    const handleBattleEdit = vi.fn();
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: [] }) } as Response));
    const { container } = render(EditPokerGame, {
      handleBattleEdit,
      xfetch,
      notifications: {} as any,
      battleName: 'Game',
    });
    const input = (name: string) => container.querySelector(`input[name="${name}"]`) as HTMLInputElement;
    const generateButtons = page.getByRole('button', { name: 'Generate Code' });

    await generateButtons.nth(0).click();
    await generateButtons.nth(1).click();
    const joinCode = input('joinCode').value;
    const leaderCode = input('leaderCode').value;
    expect(joinCode).toMatch(/^[A-Z2-9]{8}$/);
    expect(leaderCode).toMatch(/^[A-Z2-9]{8}$/);
    expect(handleBattleEdit).not.toHaveBeenCalled();

    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleBattleEdit).toHaveBeenCalledWith(expect.objectContaining({ joinCode, leaderCode }));
  });

  const setup = (props = {}) => {
    const handleBattleEdit = vi.fn();
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: [] }) } as Response));
    render(EditPokerGame, { handleBattleEdit, xfetch, notifications: {} as any, battleName: 'Game', ...props });

    return handleBattleEdit;
  };

  it('saves the vote timer as a number of seconds', async () => {
    const handleBattleEdit = setup();

    await page.getByLabelText('Vote time limit per story in seconds (0 for none)').fill('90');
    await page.getByText('Finish voting when time runs out').click();
    await page.getByRole('button', { name: 'Save' }).click();

    expect(handleBattleEdit).toHaveBeenCalledWith(
      expect.objectContaining({ voteTimeLimitSec: 90, voteTimeAutoEnd: true }),
    );
  });

  it('has no vote timer for async games', () => {
    setup({ isAsync: true });

    expect(page.getByLabelText('Vote time limit per story in seconds (0 for none)').query()).toBeNull();
  });

  const save = () => page.getByRole('button', { name: 'Save' }).click();
  const choices = () => Array.from(document.querySelectorAll<HTMLInputElement>('input.hidden'), i => i.value);

  it("offers the game's scale values in the scale's order and keeps the allowed ones", async () => {
    const handleBattleEdit = setup({ scaleValues: ['XS', 'S', 'M', 'L', '?'], points: ['S', 'L', '?'] });

    expect(choices()).toEqual(['XS', 'S', 'M', 'L', '?']);
    await save();

    expect(handleBattleEdit).toHaveBeenCalledWith(expect.objectContaining({ pointValuesAllowed: ['S', 'L', '?'] }));
  });

  it("saves changed point values in the scale's order", async () => {
    const handleBattleEdit = setup({ scaleValues: ['1', '2', '4'], points: ['2', '4'], votingLocked: true });

    await page.getByText('1', { exact: true }).click();
    await page.getByText('4', { exact: true }).click();
    await save();

    expect(handleBattleEdit).toHaveBeenCalledWith(expect.objectContaining({ pointValuesAllowed: ['1', '2'] }));
  });

  it('keeps allowed values the scale no longer has', async () => {
    const handleBattleEdit = setup({ scaleValues: ['1', '2', '3'], points: ['0', '1', '1.5', '3'] });

    expect(choices()).toEqual(['0', '1', '1.5', '2', '3']);
    await save();

    expect(handleBattleEdit).toHaveBeenCalledWith(
      expect.objectContaining({ pointValuesAllowed: ['0', '1', '1.5', '3'] }),
    );
  });
});
