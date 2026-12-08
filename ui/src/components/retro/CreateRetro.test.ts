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
