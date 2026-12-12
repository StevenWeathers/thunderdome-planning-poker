import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import GlobalHeader from './GlobalHeader.svelte';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: { ...config.AppConfig, FeatureProject: true } };
});

function setup() {
  render(GlobalHeader, {
    xfetch: vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: [] })))),
    router: { route: vi.fn() },
    notifications: {
      show: vi.fn(),
      success: vi.fn(),
      danger: vi.fn(),
      warning: vi.fn(),
      info: vi.fn(),
      removeToast: vi.fn(),
    },
    currentPage: '',
  });
}

describe('GlobalHeader projects link', () => {
  afterEach(() => user.delete());

  it('leads signed out visitors to the Projects page, without My Work', async () => {
    setup();

    await expect.element(page.getByTestId('nav-projects')).toHaveAttribute('href', '/projects');
    expect(page.getByRole('link', { name: 'My work' }).query()).toBeNull();
  });

  it('shows My Work as well to registered users', async () => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
    setup();

    await expect.element(page.getByTestId('nav-projects')).toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'My work' }).first()).toBeInTheDocument();
  });
});
