import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import CreateRetro from './CreateRetro.svelte';
import { user } from '../../stores';

describe('CreateRetro component', () => {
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
        endpoint === '/api/retro-templates/public'
          ? [{ id: 'template-1', name: 'Default', defaultTemplate: true }]
          : endpoint === '/api/users/user-1/retros'
            ? { id: 'retro-1' }
            : [];
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
    const { container } = render(CreateRetro, { xfetch, notifications, router });
    const input = (name: string) => container.querySelector(`input[name="${name}"]`) as HTMLInputElement;
    const generateButtons = page.getByRole('button', { name: 'Generate Code' });

    await userEvent.fill(input('retroName'), 'Sprint Retro');
    await generateButtons.nth(0).click();
    await generateButtons.nth(1).click();

    const joinCode = input('joinCode').value;
    const facilitatorCode = input('facilitatorCode').value;
    expect(joinCode).toMatch(/^[A-Z2-9]{8}$/);
    expect(facilitatorCode).toMatch(/^[A-Z2-9]{8}$/);

    await userEvent.click(page.getByRole('button', { name: /create retro/i }));

    expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/retros', {
      body: expect.objectContaining({ joinCode, facilitatorCode }),
    });
  });

  it('sends the per phase time limits', async () => {
    const xfetch = vi.fn((endpoint: string) => {
      const data =
        endpoint === '/api/retro-templates/public'
          ? [{ id: 'template-1', name: 'Default', defaultTemplate: true }]
          : endpoint === '/api/users/user-1/retros'
            ? { id: 'retro-1' }
            : [];
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
    const { container } = render(CreateRetro, { xfetch, notifications, router });
    const input = (name: string) => container.querySelector(`input[name="${name}"]`) as HTMLInputElement;

    await userEvent.fill(input('retroName'), 'Sprint Retro');
    await userEvent.fill(input('phaseTimeLimitMin'), '5');
    await userEvent.fill(input('groupTimeLimitMin'), '6');
    await userEvent.fill(input('voteTimeLimitMin'), '7');
    await userEvent.fill(input('actionTimeLimitMin'), '8');

    await userEvent.click(page.getByRole('button', { name: /create retro/i }));

    expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/retros', {
      body: expect.objectContaining({
        phaseTimeLimits: { brainstorm: 5, group: 6, vote: 7, discuss: 0, action: 8 },
      }),
    });
  });

  it('creates a retro that is anonymous unless asked not to', async () => {
    const xfetch = vi.fn((endpoint: string) => {
      const data =
        endpoint === '/api/users/user-1/retros'
          ? { id: 'retro-1' }
          : endpoint.includes('templates')
            ? [{ id: 'template-1', name: 'Default', defaultTemplate: true }]
            : [];
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
    const { container } = render(CreateRetro, { xfetch, notifications, router });
    const input = (name: string) => container.querySelector(`input[name="${name}"]`) as HTMLInputElement;

    await userEvent.fill(input('retroName'), 'Plain');
    await userEvent.click(page.getByRole('button', { name: /create retro/i }));
    expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/retros', {
      body: expect.objectContaining({ anonymousItems: true }),
    });

    await userEvent.fill(input('retroName'), 'Named');
    await userEvent.click(page.getByLabelText('Anonymous feedback'));
    await userEvent.click(page.getByRole('button', { name: /create retro/i }));
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/user-1/retros', {
      body: expect.objectContaining({ anonymousItems: false }),
    });
  });

  it('creates a retro with a discussion unless asked not to', async () => {
    const xfetch = vi.fn((endpoint: string) => {
      const data =
        endpoint === '/api/users/user-1/retros'
          ? { id: 'retro-1' }
          : endpoint.includes('templates')
            ? [{ id: 'template-1', name: 'Default', defaultTemplate: true }]
            : [];
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
    const { container } = render(CreateRetro, { xfetch, notifications, router });
    const input = (name: string) => container.querySelector(`input[name="${name}"]`) as HTMLInputElement;

    await userEvent.fill(input('retroName'), 'With');
    await userEvent.fill(input('discussTimeLimitMin'), '4');
    await userEvent.click(page.getByRole('button', { name: /create retro/i }));
    expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/retros', {
      body: expect.objectContaining({
        discussionPhase: true,
        phaseTimeLimits: expect.objectContaining({ discuss: 4 }),
      }),
    });

    await userEvent.fill(input('retroName'), 'Without');
    await userEvent.click(page.getByLabelText('Discussion phase'));
    expect(input('discussTimeLimitMin')).toBeNull();
    await userEvent.click(page.getByRole('button', { name: /create retro/i }));
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/user-1/retros', {
      body: expect.objectContaining({ discussionPhase: false }),
    });
  });

  it('refuses a phase time limit over 59 minutes', async () => {
    const xfetch = vi.fn(() =>
      Promise.resolve({
        json: () => Promise.resolve({ data: [{ id: 'template-1', defaultTemplate: true }] }),
      } as Response),
    );
    const { container } = render(CreateRetro, { xfetch, notifications, router });
    const input = (name: string) => container.querySelector(`input[name="${name}"]`) as HTMLInputElement;

    await userEvent.fill(input('retroName'), 'Sprint Retro');
    input('voteTimeLimitMin').removeAttribute('max');
    await userEvent.fill(input('voteTimeLimitMin'), '60');
    await userEvent.click(page.getByRole('button', { name: /create retro/i }));

    expect(notifications.danger).toHaveBeenCalledWith('Phase Time Limit minutes must be between 0-59');
    expect(xfetch).not.toHaveBeenCalledWith('/api/users/user-1/retros', expect.anything());
  });

  it('previews the columns of the template, and looks at the latest retros to put its templates first', async () => {
    const xfetch = vi.fn((endpoint: string) => {
      const data =
        endpoint === '/api/retro-templates/public'
          ? [
              {
                id: 'template-1',
                name: 'Default',
                defaultTemplate: true,
                format: {
                  columns: [
                    { name: 'wind', label: 'Wind', color: 'green', icon: '' },
                    { name: 'anchor', label: 'Anchor', color: 'red', icon: '' },
                  ],
                },
              },
              { id: 'template-2', name: 'Other', format: { columns: [] } },
            ]
          : endpoint.startsWith('/api/users/user-1/retros')
            ? [{ id: 'r1', template_id: 'template-2' }]
            : [];
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
    render(CreateRetro, { xfetch, notifications, router });

    await expect.element(page.getByTestId('retro-template-preview')).toHaveTextContent('Wind');
    await expect.element(page.getByTestId('retro-template-preview')).toHaveTextContent('Anchor');
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/users/user-1/retros?limit=20&offset=0'));
  });
});

describe('CreateRetro default settings', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const router = { route: vi.fn() };
  const teamDefaults = {
    maxVotes: 7,
    facilitatorCode: 'LEADME',
    joinCode: '',
    templateId: 'team-template',
    phaseTimeLimits: { brainstorm: 5, group: 5, vote: 0, discuss: 0, action: 0 },
  };
  const templates = [
    { id: 'public-template', name: 'Public', defaultTemplate: true },
    { id: 'team-template', name: 'Ours' },
  ];
  // Alpha has default settings, Beta none
  const xfetch = vi.fn((endpoint: string) => {
    const data: unknown = endpoint.endsWith('/teams?limit=100')
      ? [
          { id: 'alpha', name: 'Alpha', subscribed: true, organization_id: '', department_id: '' },
          { id: 'beta', name: 'Beta', subscribed: true, organization_id: '', department_id: '' },
        ]
      : endpoint === '/api/teams/alpha'
        ? { team: { id: 'alpha', name: 'Alpha', organization_id: '', department_id: '' } }
        : endpoint === '/api/teams/alpha/retro-settings'
          ? teamDefaults
          : endpoint.endsWith('/retro-settings')
            ? null
            : endpoint === '/api/retro-templates/public'
              ? templates
              : endpoint.endsWith('/retros') && !endpoint.includes('?')
                ? { id: 'retro-1' }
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
  const maxVotes = (c: Element) => field<HTMLInputElement>(c, 'input[name="maxVotes"]');
  const teamSelect = (c: Element) => field<HTMLSelectElement>(c, 'select[name="selectedTeam"]');
  const create = async (c: Element) => {
    await userEvent.fill(field<HTMLInputElement>(c, 'input[name="retroName"]'), 'Sprint Retro');
    await page.getByRole('button', { name: /create retro/i }).click();
  };

  it("starts a project's retro with the project team's defaults, its template included", async () => {
    const { container } = render(CreateRetro, {
      xfetch,
      notifications,
      router,
      scope: 'project',
      apiPrefix: '/api/projects/p1',
      teamId: 'alpha',
    });
    await vi.waitFor(() => expect(maxVotes(container).value).toBe('7'));

    await create(container);

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/retros', {
      body: expect.objectContaining({ maxVotes: 7, facilitatorCode: 'LEADME', templateId: 'team-template' }),
    });
  });

  it('starts with the defaults of the team it is opened for', async () => {
    const { container } = render(CreateRetro, { xfetch, notifications, router, teamId: 'alpha' });

    await vi.waitFor(() => expect(maxVotes(container).value).toBe('7'));
    expect(teamSelect(container).value).toBe('alpha');
  });

  it('goes back to the built-in values for a team without defaults, keeping what was typed', async () => {
    const { container } = render(CreateRetro, { xfetch, notifications, router });
    await vi.waitFor(() => expect(teamSelect(container).options).toHaveLength(3));
    await userEvent.fill(field<HTMLInputElement>(container, 'input[name="joinCode"]'), 'SECRET');

    await userEvent.selectOptions(teamSelect(container), 'alpha');
    await vi.waitFor(() => expect(maxVotes(container).value).toBe('7'));
    await userEvent.selectOptions(teamSelect(container), 'beta');
    await vi.waitFor(() => expect(maxVotes(container).value).toBe('3'));
    await create(container);

    expect(xfetch).toHaveBeenCalledWith('/api/teams/beta/users/user-1/retros', {
      body: expect.objectContaining({ joinCode: 'SECRET', facilitatorCode: '', templateId: 'public-template' }),
    });
  });

  it('keeps the one time limit typed, and lets the others go with the team that set them', async () => {
    const { container } = render(CreateRetro, { xfetch, notifications, router });
    await vi.waitFor(() => expect(teamSelect(container).options).toHaveLength(3));
    const limit = (id: string) => field<HTMLInputElement>(container, `input[name="${id}"]`);

    await userEvent.selectOptions(teamSelect(container), 'alpha');
    await vi.waitFor(() => expect(limit('groupTimeLimitMin').value).toBe('5'));
    await userEvent.fill(limit('phaseTimeLimitMin'), '9');
    await userEvent.selectOptions(teamSelect(container), 'beta');

    await vi.waitFor(() => expect(limit('groupTimeLimitMin').value).toBe('0'));
    expect(limit('phaseTimeLimitMin').value).toBe('9');
  });
});
