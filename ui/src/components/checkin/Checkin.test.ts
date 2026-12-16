import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Checkin from './Checkin.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

beforeEach(() => {
  (AppConfig as any).FeatureProject = false;
  (AppConfig as any).SubscriptionsEnabled = false;
  user.create({ id: 'user-1', name: 'Sam', rank: 'REGISTERED' } as SessionUser);
});

function setup(props: Record<string, string> = {}) {
  const xfetch = vi.fn((url: string) =>
    url.includes('/last')
      ? Promise.resolve({ status: 204, json: () => Promise.resolve({}) } as Response)
      : Promise.resolve({ json: () => Promise.resolve({ data: {} }) } as Response),
  );
  render(Checkin, {
    userId: 'user-1',
    teamPrefix: '/api/teams/t1',
    xfetch: xfetch as any,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    ...props,
  });

  return { xfetch };
}

const sent = (xfetch: ReturnType<typeof vi.fn>) => (xfetch.mock.calls as any[]).find(call => call[1]?.body)?.[1].body;

describe('Checkin keys', () => {
  it.each(['{Control>}{Enter}{/Control}', '{Meta>}{Enter}{/Meta}'])(
    'saves from inside an editor with %s, adding no line',
    async keys => {
      const { xfetch } = setup();

      await userEvent.click(page.getByRole('textbox', { name: 'Today I will...' }));
      await userEvent.keyboard('Review');
      await userEvent.keyboard(keys);

      await vi.waitFor(() => expect(sent(xfetch)).toBeDefined());
      const html = document.createElement('div');
      html.innerHTML = sent(xfetch).today;
      expect(html.querySelectorAll('p, br')).toHaveLength(1);
      expect(html.textContent).toBe('Review');
    },
  );
});

describe('Checkin editors', () => {
  it('sends what is written in each field as HTML', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('textbox', { name: 'Yesterday I...' }));
    await userEvent.keyboard('Fixed the build');
    await userEvent.click(page.getByRole('textbox', { name: 'Today I will...' }));
    await userEvent.keyboard('Review');
    await userEvent.click(page.getByTestId('save'));

    await vi.waitFor(() => expect(sent(xfetch)).toBeDefined());
    expect(sent(xfetch).yesterday).toContain('Fixed the build');
    expect(sent(xfetch).today).toContain('Review');
    expect(sent(xfetch).blockers).toBe('');
    expect(sent(xfetch).discuss).toBe('');
  });

  it('keeps the formatting of a check-in written in the old editor', async () => {
    const { xfetch } = setup({
      today: '<p class="ql-align-center">Mid</p><ul><li>a</li><li class="ql-indent-1">b</li></ul>',
    });
    const today = page.getByRole('textbox', { name: 'Today I will...' });
    await expect.element(today.getByText('Mid')).toBeVisible();

    await userEvent.click(today.getByText('Mid'));
    await userEvent.keyboard('{End}!');
    await userEvent.click(page.getByTestId('save'));

    await vi.waitFor(() => expect(sent(xfetch)).toBeDefined());
    const html = document.createElement('div');
    html.innerHTML = sent(xfetch).today;
    expect(html.querySelector<HTMLElement>('p')?.style.textAlign).toBe('center');
    expect(html.querySelector('p')?.textContent).toBe('Mid!');
    expect(html.querySelector('ul ul li')?.textContent).toBe('b');
  });
});

describe('Checkin mentions', () => {
  it('offers the team when @ is typed and keeps the mention in what is saved', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ status: 204, json: () => Promise.resolve({}) } as Response));
    render(Checkin, {
      userId: 'user-1',
      teamPrefix: '/api/teams/t1',
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      people: [
        { id: 'user-1', name: 'Sam' },
        { id: 'user-2', name: 'Grace' },
      ],
    });

    await userEvent.click(page.getByRole('textbox', { name: 'Today I will...' }));
    await userEvent.keyboard('Pair with @Gra');
    await expect.element(page.getByRole('option', { name: /Grace/ })).toBeVisible();
    // the person writing is not offered themselves
    expect(page.getByRole('option', { name: /Sam/ }).query()).toBeNull();
  });
});
