import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import CreatePokerGame from './CreatePokerGame.svelte';
import { user } from '../../stores';

describe('CreatePokerGame component', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const router = { route: vi.fn() };

  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Alex Doe', rank: 'WARRIOR', locale: 'en' } as any);
  });

  afterEach(() => {
    user.delete();
    vi.clearAllMocks();
  });

  it('submits generated join and facilitator codes', async () => {
    const xfetch = vi.fn((endpoint: string) => {
      const data =
        endpoint === '/api/estimation-scales/public'
          ? [{ id: 'scale-1', name: 'Fibonacci', values: ['1', '2'], defaultScale: true }]
          : endpoint === '/api/users/user-1/battles'
            ? { id: 'game-1' }
            : [];
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
    const { container } = render(CreatePokerGame, { xfetch, notifications, router });
    const input = (name: string) => container.querySelector(`input[name="${name}"]`) as HTMLInputElement;
    const generateButtons = page.getByRole('button', { name: 'Generate Code' });

    // point values appear once the default estimation scale has loaded
    await vi.waitFor(() => expect(container.querySelector('input[type="checkbox"][value="1"]')).toBeTruthy());
    await userEvent.fill(input('battleName'), 'Sprint Planning');
    await generateButtons.nth(0).click();
    await generateButtons.nth(1).click();

    const joinCode = input('joinCode').value;
    const leaderCode = input('leaderCode').value;
    expect(joinCode).toMatch(/^[A-Z2-9]{8}$/);
    expect(leaderCode).toMatch(/^[A-Z2-9]{8}$/);

    await userEvent.click(container.querySelector('button[type="submit"]') as HTMLButtonElement);

    expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/battles', {
      body: expect.objectContaining({ joinCode, leaderCode }),
    });
  });

  it("starts an Affinity Estimation game with the team's default sorting style", async () => {
    const xfetch = vi.fn((endpoint: string) => {
      const data =
        endpoint === '/api/estimation-scales/public'
          ? [{ id: 'scale-1', name: 'Fibonacci', values: ['1', '2'], defaultScale: true }]
          : endpoint === '/api/users/user-1/teams?limit=100'
            ? [{ id: 'team-1', name: 'Alpha', subscribed: true }]
            : endpoint === '/api/teams/team-1/poker-settings'
              ? { votingMode: 'affinity', affinitySortStyle: 'turns' }
              : endpoint.endsWith('/battles')
                ? { id: 'game-1' }
                : [];
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
    const { container } = render(CreatePokerGame, { xfetch, notifications, router });

    await vi.waitFor(() => expect(container.querySelector('input[type="checkbox"][value="1"]')).toBeTruthy());
    await userEvent.fill(container.querySelector('input[name="battleName"]') as HTMLInputElement, 'Sizing');
    const teamSelect = () => container.querySelector('select[name="selectedTeam"]') as HTMLSelectElement;
    await vi.waitFor(() => expect(teamSelect().options).toHaveLength(2));
    await userEvent.selectOptions(teamSelect(), 'team-1');
    await expect.element(page.getByLabelText('Sorting style')).toHaveValue('turns');
    await userEvent.click(container.querySelector('button[type="submit"]') as HTMLButtonElement);

    expect(xfetch).toHaveBeenCalledWith('/api/teams/team-1/users/user-1/battles', {
      body: expect.objectContaining({ votingMode: 'affinity', affinitySortStyle: 'turns' }),
    });
  });
});

describe('CreatePokerGame default settings', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const router = { route: vi.fn() };
  const teamDefaults = {
    votingMode: 'affinity',
    affinitySortStyle: 'turns',
    hideVoterIdentity: true,
    facilitatorCode: 'LEADME',
    joinCode: '',
  };
  // Alpha has default settings, Beta none
  const xfetch = vi.fn((endpoint: string) => {
    const data: unknown = endpoint.endsWith('/teams?limit=100')
      ? [
          { id: 'alpha', name: 'Alpha', subscribed: true },
          { id: 'beta', name: 'Beta', subscribed: true },
        ]
      : endpoint === '/api/teams/alpha'
        ? { team: { id: 'alpha', name: 'Alpha', organization_id: '', department_id: '' } }
        : endpoint === '/api/teams/alpha/poker-settings'
          ? teamDefaults
          : endpoint.endsWith('/poker-settings')
            ? null
            : [];
    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });

  beforeEach(() => {
    user.create({ id: 'user-1', name: 'Alex Doe', rank: 'WARRIOR', locale: 'en' } as any);
  });

  afterEach(() => {
    user.delete();
    vi.clearAllMocks();
  });

  const field = <T extends Element>(container: Element, selector: string) => container.querySelector(selector) as T;
  const votingMode = (c: Element) => field<HTMLSelectElement>(c, 'select[name="votingMode"]');
  const leaderCode = (c: Element) => field<HTMLInputElement>(c, 'input[name="leaderCode"]');
  const teamSelect = (c: Element) => field<HTMLSelectElement>(c, 'select[name="selectedTeam"]');

  it("starts a project's game with the project team's defaults", async () => {
    const { container } = render(CreatePokerGame, {
      xfetch,
      notifications,
      router,
      scope: 'project',
      apiPrefix: '/api/projects/p1',
      teamId: 'alpha',
    });

    await vi.waitFor(() => expect(votingMode(container).value).toBe('affinity'));
    expect(leaderCode(container).value).toBe('LEADME');
  });

  it('starts with the defaults of the team it is opened for', async () => {
    const { container } = render(CreatePokerGame, { xfetch, notifications, router, teamId: 'alpha' });

    await vi.waitFor(() => expect(votingMode(container).value).toBe('affinity'));
    expect(teamSelect(container).value).toBe('alpha');
  });

  it('goes back to the built-in values for a team without defaults, keeping what was typed', async () => {
    const { container } = render(CreatePokerGame, { xfetch, notifications, router });
    await vi.waitFor(() => expect(teamSelect(container).options).toHaveLength(3));
    await userEvent.fill(field<HTMLInputElement>(container, 'input[name="battleName"]'), 'Sizing');
    await userEvent.fill(field<HTMLInputElement>(container, 'input[name="joinCode"]'), 'SECRET');

    await userEvent.selectOptions(teamSelect(container), 'alpha');
    await vi.waitFor(() => expect(votingMode(container).value).toBe('affinity'));
    await userEvent.selectOptions(teamSelect(container), 'beta');

    await vi.waitFor(() => expect(votingMode(container).value).toBe('sync'));
    expect(leaderCode(container).value).toBe('');
    expect(field<HTMLInputElement>(container, 'input[name="battleName"]').value).toBe('Sizing');
    expect(field<HTMLInputElement>(container, 'input[name="joinCode"]').value).toBe('SECRET');
  });

  it('keeps a choice the user made over a default, even one matching the built-in value', async () => {
    const { container } = render(CreatePokerGame, { xfetch, notifications, router });
    await vi.waitFor(() => expect(teamSelect(container).options).toHaveLength(3));
    const hidden = () => field<HTMLInputElement>(container, 'input[name="hideVoterIdentity"]');
    const pick = async (team: string, mode: string) => {
      await userEvent.selectOptions(teamSelect(container), team);
      await vi.waitFor(() => expect(votingMode(container).value).toBe(mode));
    };

    await pick('alpha', 'affinity');
    await page.getByText('Hide Voter Identity').click();
    await pick('beta', 'sync');
    await pick('alpha', 'affinity');

    expect(hidden().checked).toBe(false);
  });
});
