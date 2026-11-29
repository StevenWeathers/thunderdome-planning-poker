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
});
