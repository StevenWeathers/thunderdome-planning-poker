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

    await expect.element(page.getByTestId('comment-add')).toBeVisible();
  });

  it('are only read by a viewer', async () => {
    setup('VIEWER');

    await openComments();

    await expect.element(page.getByRole('dialog')).toBeVisible();
    expect(page.getByRole('dialog').getByRole('textbox').query()).toBeNull();
    expect(page.getByTestId('view-only').query()).not.toBeNull();
  });
});

describe('Team parking lot summary', () => {
  const summaryFor = (role: string, summary: any) => {
    const xfetch = vi.fn((url: string) => {
      let data: any = [];
      if (url === '/api/teams/t1') {
        data = { team: { id: 't1', name: 'Rockets', subscribed: false }, teamRole: role };
      } else if (url === '/api/teams/t1/parking-lot/summary') {
        data = summary;
      }

      return Promise.resolve({ json: () => Promise.resolve({ data, meta: { count: 0 } }) } as Response);
    });
    render(Team, {
      xfetch,
      router: { route: vi.fn() },
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      organizationId: undefined,
      departmentId: undefined,
      teamId: 't1',
    });

    return xfetch;
  };

  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    user.delete();
  });

  it('shows how many are open and the highest severity', async () => {
    summaryFor('MEMBER', { openCount: 3, highestSeverity: 'critical' });

    await expect.element(page.getByTestId('team-parking-lot-count')).toHaveTextContent('3 open');
    await expect.element(page.getByTestId('team-parking-lot-severity')).toHaveTextContent('Critical');
    await expect.element(page.getByTestId('team-parking-lot')).toHaveAttribute('href', '/team/t1/checkin');
  });

  it('shows no severity when none are open', async () => {
    summaryFor('MEMBER', { openCount: 0, highestSeverity: '' });

    await expect.element(page.getByTestId('team-parking-lot-count')).toHaveTextContent('0 open');
    expect(page.getByTestId('team-parking-lot-severity').query()).toBeNull();
  });

  it('is shown to a viewer too', async () => {
    summaryFor('VIEWER', { openCount: 1, highestSeverity: 'low' });

    await expect.element(page.getByTestId('team-parking-lot-severity')).toHaveTextContent('Low');
  });
});
