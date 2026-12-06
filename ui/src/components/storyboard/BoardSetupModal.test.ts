import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import BoardSetupModal from './BoardSetupModal.svelte';
import { user } from '../../stores';

describe('BoardSetupModal', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;

  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Alex', rank: 'WARRIOR' } as any);
  });

  afterEach(() => {
    user.delete();
    vi.clearAllMocks();
  });

  const renderModal = (over: object = {}) => {
    const sendSocketEvent = vi.fn();
    const xfetch = vi.fn((endpoint: string) => {
      if (endpoint === '/api/teams/team-1') {
        return Promise.resolve({
          json: () => Promise.resolve({ data: { team: { organization_id: 'org-1', subscribed: true } } }),
        } as Response);
      }

      return Promise.resolve({ json: () => Promise.resolve({ data: {} }) } as Response);
    });
    render(BoardSetupModal, {
      storyboardId: 'board-1',
      teamId: 'team-1',
      journeyEnabled: false,
      storyTemplate: false,
      sendSocketEvent,
      xfetch,
      notifications,
      closeModal: vi.fn(),
      ...over,
    });

    return { sendSocketEvent, xfetch };
  };

  it('turns the journey and the story template on for everyone', async () => {
    const { sendSocketEvent } = renderModal();

    await userEvent.click(page.getByTestId('journey-toggle'));
    await userEvent.click(page.getByTestId('story-template-toggle'));

    expect(sendSocketEvent).toHaveBeenCalledWith('set_journey_enabled', JSON.stringify({ enabled: true }));
    expect(sendSocketEvent).toHaveBeenCalledWith('set_story_template', JSON.stringify({ enabled: true }));
  });

  it('saves the storyboard as a template of its team', async () => {
    const { xfetch } = renderModal();

    await vi.waitFor(() => expect(page.getByTestId('template-scope').elements()).toHaveLength(1));
    await userEvent.fill(page.getByLabelText('Template name'), 'Sprint map');
    await userEvent.click(page.getByTestId('template-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/storyboard-templates', {
        method: 'POST',
        body: { storyboardId: 'board-1', name: 'Sprint map', description: '' },
      }),
    );
    await expect.element(page.getByTestId('template-saved')).toBeVisible();
  });

  it('offers the organization of the team too', async () => {
    renderModal();

    await vi.waitFor(() =>
      expect(page.getByTestId('template-scope').element().querySelectorAll('option').length).toBe(2),
    );
  });

  it('says so when there is nowhere to save a template', async () => {
    renderModal({ teamId: '' });

    await expect.element(page.getByTestId('template-no-scope')).toBeVisible();
  });
});
