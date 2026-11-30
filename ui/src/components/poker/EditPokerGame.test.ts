import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import EditPokerGame from './EditPokerGame.svelte';
import { AppConfig } from '../../config';

describe('EditPokerGame component', () => {
  it('saves generated join and facilitator codes', async () => {
    // injected by the server in the running app
    AppConfig.AllowedPointValues = ['1', '2'];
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
    AppConfig.AllowedPointValues = ['1', '2'];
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
});
