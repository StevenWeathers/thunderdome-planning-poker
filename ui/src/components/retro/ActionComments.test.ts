import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ActionComments from './ActionComments.svelte';
import { user } from '../../stores';

import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';

function createNotifications(): NotificationService {
  return {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
}

function createJsonResponse(data: unknown): Response {
  return new Response(JSON.stringify(data), {
    status: 200,
    headers: {
      'Content-Type': 'application/json',
    },
  });
}

const baseAction = {
  id: 'action-1',
  retroId: 'retro-1',
  teamId: 'team-1',
  content: 'Ship the modal fix',
  completed: false,
  assignees: [],
  comments: [
    {
      id: 'comment-1',
      user_id: 'user-1',
      comment: 'Needs a fallback user lookup',
      created_date: new Date(Date.now() - 5 * 60 * 1000).toISOString(),
      updated_date: new Date(Date.now() - 5 * 60 * 1000).toISOString(),
      retro_id: 'retro-1',
    },
  ],
};

describe('ActionComments component', () => {
  it('names an author from the people who can be mentioned in the retro', async () => {
    user.create({
      id: 'current-user',
      name: 'Current User',
      createdDate: '2024-01-01T00:00:00.000Z',
      updatedDate: '2024-01-01T00:00:00.000Z',
      lastActive: '2024-01-01T00:00:00.000Z',
      locale: 'en',
      rank: 'warrior',
      subscribed: true,
    });

    const xfetch = vi.fn((url: string) => {
      if (url === '/api/retros/retro-1/mentionable') {
        return Promise.resolve(createJsonResponse({ data: [{ id: 'user-1', name: 'Alex Doe' }] }));
      }

      return Promise.resolve(createJsonResponse({ data: {} }));
    }) as unknown as ApiClient;

    render(ActionComments, {
      xfetch,
      notifications: createNotifications(),
      actions: [baseAction],
      selectedActionId: 'action-1',
      toggleComments: vi.fn(),
      getRetrosActions: vi.fn(),
    });

    await expect.element(page.getByText('Alex Doe')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/retros/retro-1/mentionable');
  });

  it('sends the parent of a reply with it', async () => {
    const xfetch = vi.fn(() => Promise.resolve(createJsonResponse({ data: [] }))) as unknown as ApiClient;
    user.create({
      id: 'current-user',
      name: 'Current User',
      createdDate: '2024-01-01T00:00:00.000Z',
      updatedDate: '2024-01-01T00:00:00.000Z',
      lastActive: '2024-01-01T00:00:00.000Z',
      locale: 'en',
      rank: 'warrior',
      subscribed: true,
    });

    render(ActionComments, {
      xfetch,
      notifications: createNotifications(),
      actions: [baseAction],
      selectedActionId: 'action-1',
      toggleComments: vi.fn(),
      getRetrosActions: vi.fn(),
    });

    await userEvent.click(page.getByTestId('comment-reply').first());
    await userEvent.click(page.getByTestId('comment-replies').getByRole('textbox'));
    await userEvent.keyboard('Agreed');
    await userEvent.click(page.getByTestId('comment-replies').getByTestId('comment-submit'));

    const post = (xfetch as unknown as ReturnType<typeof vi.fn>).mock.calls.find(
      ([url, options]) => url === '/api/retros/retro-1/actions/action-1/comments' && options?.body,
    );
    expect(post?.[1].body.parentId).toBe('comment-1');
    expect(post?.[1].body.comment).toContain('Agreed');
  });

  it('names an author from the users the parent provided', async () => {
    const xfetch = vi.fn(() => Promise.resolve(createJsonResponse({ data: [] }))) as unknown as ApiClient;

    render(ActionComments, {
      xfetch,
      notifications: createNotifications(),
      actions: [baseAction],
      users: [
        {
          id: 'user-1',
          name: 'Alex Doe',
          avatar: 'warrior',
          gravatarHash: 'hash',
          email: 'alex@example.com',
          role: 'MEMBER',
          pictureUrl: '',
        },
      ],
      selectedActionId: 'action-1',
      toggleComments: vi.fn(),
      getRetrosActions: vi.fn(),
    });

    await expect.element(page.getByText('Alex Doe')).toBeInTheDocument();
  });
});
