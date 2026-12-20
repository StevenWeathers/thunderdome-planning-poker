import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { get } from 'svelte/store';
import { setSingleKeys, singleKeysEnabled } from '../work/shortcuts';

import { AppConfig } from '../../config';
import { user } from '../../stores';
import GlobalHeader from './GlobalHeader.svelte';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return {
    ...config,
    AppConfig: { ...config.AppConfig, FeatureProject: true, OrganizationsEnabled: true, SubscriptionsEnabled: true },
  };
});

function setup(profile: object = {}) {
  const router = { route: vi.fn() };
  render(GlobalHeader, {
    xfetch: vi.fn((url: string) =>
      Promise.resolve(new Response(JSON.stringify({ data: url === '/api/users/u1' ? profile : [] }))),
    ),
    router,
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

  return { router };
}

describe('GlobalHeader projects link', () => {
  afterEach(() => user.delete());

  it('leads signed out visitors to the Projects page, without My Work', async () => {
    setup();

    await expect.element(page.getByTestId('nav-projects')).toHaveAttribute('href', '/projects');
    expect(page.getByRole('link', { name: 'My work' }).query()).toBeNull();
  });

  it('leaves Projects and My Work to the dashboard once signed in', async () => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
    setup();

    await expect.element(page.getByRole('link', { name: 'Organizations & Teams' }).first()).toBeVisible();
    expect(page.getByTestId('nav-projects').query()).toBeNull();
    expect(page.getByRole('link', { name: 'My work' }).query()).toBeNull();
  });
});

describe('GlobalHeader logo', () => {
  afterEach(() => user.delete());

  it('leads signed out visitors to the landing page', async () => {
    setup();

    await expect.element(page.getByTestId('nav-logo')).toHaveAttribute('href', '/');
  });

  it('leads signed in users to the dashboard, which has no link of its own', async () => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
    setup();

    await expect.element(page.getByTestId('nav-logo')).toHaveAttribute('href', '/dashboard');
    expect(page.getByRole('link', { name: 'Dashboard' }).query()).toBeNull();
  });
});

describe('GlobalHeader pricing link', () => {
  afterEach(() => user.delete());

  it('is offered to signed out visitors', async () => {
    setup();

    await expect
      .element(page.getByRole('link', { name: 'Pricing' }).first())
      .toHaveAttribute('href', '/subscriptions/pricing');
  });

  it('is left to the footer once signed in', async () => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
    setup();

    expect(page.getByRole('link', { name: 'Pricing' }).query()).toBeNull();
  });
});

describe('GlobalHeader with Projects off', () => {
  beforeEach(() => {
    AppConfig.FeatureProject = false;
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    AppConfig.FeatureProject = true;
    user.delete();
  });

  it('keeps a My Work link in the nav, and G then M', async () => {
    const { router } = setup();
    await expect.element(page.getByRole('link', { name: 'My work' }).first()).toHaveAttribute('href', '/my-work');

    await userEvent.keyboard('gm');
    await userEvent.keyboard('gp');

    expect(router.route.mock.calls).toEqual([['/my-work']]);
  });
});

describe('GlobalHeader keyboard shortcuts', () => {
  afterEach(() => {
    setSingleKeys(true);
    user.delete();
  });

  it('goes to My work and Projects with G and a letter', async () => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
    const { router } = setup();
    await expect.element(page.getByTestId('item-search-open')).toBeInTheDocument();

    await userEvent.keyboard('gm');
    await userEvent.keyboard('gp');

    expect(router.route.mock.calls).toEqual([['/my-work'], ['/projects']]);
  });

  it('follows the profile in turning single keys off', async () => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
    const { router } = setup({ singleKeyShortcutsDisabled: true });
    await expect.element(page.getByTestId('item-search-open')).toBeInTheDocument();
    await vi.waitFor(() => expect(get(singleKeysEnabled)).toBe(false));

    await userEvent.keyboard('gm/?');

    expect(router.route).not.toHaveBeenCalled();
    expect(page.getByRole('dialog').query()).toBeNull();
  });
});

describe('GlobalHeader mobile menu', () => {
  beforeEach(async () => {
    await page.viewport(390, 800);
  });

  it('closes from the button that opened it', async () => {
    setup();

    await page.getByRole('button', { name: 'Open main menu' }).click();
    await page.getByRole('button', { name: 'Close main menu' }).click();

    await expect.element(page.getByRole('button', { name: 'Open main menu' })).toBeInTheDocument();
  });

  it('closes on a click outside it', async () => {
    setup();

    await page.getByRole('button', { name: 'Open main menu' }).click();
    document.body.click();

    await expect.element(page.getByRole('button', { name: 'Open main menu' })).toBeInTheDocument();
  });
});

describe('GlobalHeader organizations link', () => {
  afterEach(() => user.delete());

  it('leads signed out visitors to the For Organizations page', async () => {
    setup();

    await expect
      .element(page.getByRole('link', { name: 'For Organizations' }).first())
      .toHaveAttribute('href', '/for-organizations');
  });

  it('is not shown to signed in users', async () => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
    setup();

    await expect.element(page.getByRole('link', { name: 'Organizations & Teams' }).first()).toBeVisible();
    expect(page.getByRole('link', { name: 'For Organizations' }).query()).toBeNull();
  });
});

describe('GlobalHeader daily standup link', () => {
  afterEach(() => user.delete());

  it('leads signed out visitors to the daily standup page', async () => {
    setup();

    await expect
      .element(page.getByRole('link', { name: 'Daily Standup' }).first())
      .toHaveAttribute('href', '/daily-standup');
  });

  it('leaves it to the app for people who are signed in', async () => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
    setup();

    await expect.element(page.getByRole('link', { name: 'Organizations & Teams' }).first()).toBeVisible();
    expect(page.getByRole('link', { name: 'Daily Standup' }).query()).toBeNull();
  });
});

describe('GlobalHeader teams link', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Registered', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    AppConfig.OrganizationsEnabled = true;
    user.delete();
  });

  it('is named Organizations & Teams where organizations are on', async () => {
    setup();

    await expect
      .element(page.getByRole('link', { name: 'Organizations & Teams' }).first())
      .toHaveAttribute('href', '/teams');
  });

  it('is named Organizations & Teams in the mobile menu', async () => {
    await page.viewport(390, 800);
    setup();

    await page.getByRole('button', { name: 'Open main menu' }).click();

    await expect.element(page.getByRole('link', { name: 'Organizations & Teams' }).last()).toBeVisible();
  });

  it('stays Teams where organizations are off', async () => {
    AppConfig.OrganizationsEnabled = false;
    setup();

    await expect
      .element(page.getByRole('link', { name: 'Teams', exact: true }).first())
      .toHaveAttribute('href', '/teams');
    expect(page.getByRole('link', { name: 'Organizations & Teams' }).query()).toBeNull();
  });
});
