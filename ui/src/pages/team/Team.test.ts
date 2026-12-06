import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import Team from './Team.svelte';
import { user } from '../../stores';
import { AppConfig } from '../../config';

const action = { id: 'a1', retroId: 'r1', content: 'Fix the build', completed: false, assignees: [], comments: [] };

function setup(teamRole: string) {
  const xfetch = vi.fn((url: string) => {
    let data: any = [];
    if (url === '/api/teams/t1') {
      data = { team: { id: 't1', name: 'Rockets', subscribed: false }, teamRole };
    } else if (url.includes('/retro-actions')) {
      data = [action];
    } else if (url.includes('/retros')) {
      data = [{ id: 'r1', name: 'Retro', users: [], facilitators: [] }];
    }

    return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 1 } }) } as Response);
  });
  render(Team, {
    xfetch,
    router: { route: vi.fn() },
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    organizationId: undefined,
    departmentId: undefined,
    teamId: 't1',
  });
}

const openComments = () => page.getByRole('button', { name: '0', exact: true }).click();

describe('Team action item comments', () => {
  let retroEnabled: boolean;

  beforeEach(() => {
    retroEnabled = AppConfig.FeatureRetro;
    AppConfig.FeatureRetro = true;
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    AppConfig.FeatureRetro = retroEnabled;
    user.delete();
  });

  it('can be written by a member', async () => {
    setup('MEMBER');

    await openComments();

    await expect.element(page.getByRole('textbox', { name: 'Write a comment...' })).toBeVisible();
  });

  it('are only read by a viewer', async () => {
    setup('VIEWER');

    await openComments();

    await expect.element(page.getByRole('dialog')).toBeVisible();
    expect(page.getByRole('dialog').getByRole('textbox').query()).toBeNull();
    expect(page.getByTestId('view-only').query()).not.toBeNull();
  });
});
