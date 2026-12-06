import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SendToPokerModal from './SendToPokerModal.svelte';
import { user } from '../../stores';

const games = [
  { id: 'game-1', name: 'Refinement', leaders: ['me'] },
  { id: 'game-2', name: 'Not mine', leaders: ['someone'] },
  { id: 'game-3', name: 'Planning', leaders: ['someone', 'me'] },
];

const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;

const buildXfetch = (list = games) =>
  vi.fn((endpoint: string) => {
    if (endpoint.startsWith('/api/users/me/battles')) {
      return Promise.resolve({ json: () => Promise.resolve({ data: list }) } as Response);
    }
    if (endpoint === '/api/storyboards/board-1/poker') {
      return Promise.resolve({
        json: () => Promise.resolve({ data: { gameId: 'game-9', name: 'Sent', added: 2 } }),
      } as Response);
    }

    return Promise.reject(new Error(`Unexpected endpoint: ${endpoint}`));
  });

const renderModal = (over: object = {}, xfetch = buildXfetch()) => {
  render(SendToPokerModal, {
    storyboardId: 'board-1',
    label: 'Sign up',
    storyIds: ['s1', 's2'],
    xfetch,
    notifications,
    closeModal: vi.fn(),
    ...over,
  });

  return xfetch;
};

describe('SendToPokerModal', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    user.create({
      id: 'me',
      name: 'Me',
      email: '',
      rank: 'REGISTERED',
      locale: 'en',
      notificationsEnabled: true,
      theme: 'auto',
      verified: true,
    } as any);
  });

  it('says how many stories are sent and from what', async () => {
    renderModal();

    await expect.element(page.getByTestId('send-to-poker-summary')).toHaveTextContent('2 stories from Sign up');
  });

  it('makes a new game named after what the stories are from', async () => {
    const xfetch = renderModal();
    await expect.element(page.getByLabelText('Game name')).toHaveValue('Sign up');

    await userEvent.fill(page.getByLabelText('Game name'), 'Sprint 12');
    await userEvent.click(page.getByTestId('send-to-poker-submit'));

    await expect.element(page.getByTestId('send-to-poker-done')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/storyboards/board-1/poker', {
      body: { storyIds: ['s1', 's2'], name: 'Sprint 12' },
    });
    await expect
      .element(page.getByTestId('send-to-poker-open'))
      .toHaveAttribute('href', expect.stringContaining('/game/game-9'));
  });

  it('adds to a game the person facilitates, and lists no others', async () => {
    const xfetch = renderModal();

    await userEvent.click(page.getByTestId('send-to-poker-existing'));
    const options = await page.getByTestId('send-to-poker-game').getByRole('option').all();
    expect(options).toHaveLength(2);
    await userEvent.selectOptions(page.getByTestId('send-to-poker-game'), 'game-3');
    await userEvent.click(page.getByTestId('send-to-poker-submit'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/storyboards/board-1/poker', {
        body: { storyIds: ['s1', 's2'], gameId: 'game-3' },
      }),
    );
  });

  it('can only make a new game for someone who facilitates none', async () => {
    renderModal({}, buildXfetch([games[1]]));

    await expect.element(page.getByTestId('send-to-poker-existing')).toBeDisabled();
  });

  it('refuses more stories than can be sent at once', async () => {
    const xfetch = renderModal({ storyIds: Array.from({ length: 101 }, (_, i) => `s${i}`) });

    await expect.element(page.getByTestId('send-to-poker-too-many')).toBeVisible();
    await expect.element(page.getByTestId('send-to-poker-submit')).toBeDisabled();
    expect(xfetch).not.toHaveBeenCalledWith('/api/storyboards/board-1/poker', expect.anything());
  });

  it('needs a name for a new game', async () => {
    renderModal();

    await userEvent.fill(page.getByLabelText('Game name'), '   ');

    await expect.element(page.getByTestId('send-to-poker-submit')).toBeDisabled();
  });

  it('says so when the stories could not be sent', async () => {
    const xfetch = vi.fn((endpoint: string) =>
      endpoint.startsWith('/api/users/')
        ? Promise.resolve({ json: () => Promise.resolve({ data: [] }) } as Response)
        : Promise.reject([new Error('no'), { status: 500 }]),
    );
    renderModal({}, xfetch);

    await userEvent.click(page.getByTestId('send-to-poker-submit'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledOnce());
    expect(page.getByTestId('send-to-poker-done').query()).toBeNull();
  });
});
