import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { AppConfig } from '../../config';
import { user } from '../../stores';
import MyWork from '../MyWork.svelte';

const setup = () => {
  const xfetch = vi.fn((_: string) => Promise.resolve(new Response(JSON.stringify({ data: [], meta: { count: 0 } }))));
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(MyWork, { xfetch, notifications, router: { route: vi.fn() } });
  const asked = (part: string) => xfetch.mock.calls.some(call => call[0].includes(part));

  return { asked };
};

describe('My Work page', () => {
  const flags = { FeatureProject: AppConfig.FeatureProject, FeatureRetro: AppConfig.FeatureRetro };

  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  afterEach(() => {
    Object.assign(AppConfig, flags);
    user.delete();
  });

  it('holds action items and work items', async () => {
    Object.assign(AppConfig, { FeatureProject: true, FeatureRetro: true });
    const { asked } = setup();

    await expect.element(page.getByRole('heading', { level: 1, name: 'My work' })).toBeVisible();
    await expect.element(page.getByTestId('my-retro-actions')).toBeVisible();
    await expect.element(page.getByRole('heading', { level: 2, name: 'Work items' })).toBeVisible();
    await vi.waitFor(() => expect(asked('/item-query-views')).toBe(true));
  });

  it('keeps what does not need Projects when Projects is off', async () => {
    Object.assign(AppConfig, { FeatureProject: false, FeatureRetro: true });
    const { asked } = setup();

    await expect.element(page.getByTestId('my-retro-actions')).toBeVisible();
    await vi.waitFor(() => expect(asked('/api/my-review-cycles')).toBe(true));
    expect(asked('/onboarding')).toBe(true);
    expect(page.getByTestId('query-views').query()).toBeNull();
    expect(asked('/item-query')).toBe(false);
  });

  it('leaves out action items when Retrospectives is off', async () => {
    Object.assign(AppConfig, { FeatureProject: false, FeatureRetro: false });
    const { asked } = setup();

    await expect.element(page.getByRole('heading', { level: 1, name: 'My work' })).toBeVisible();
    expect(page.getByTestId('my-retro-actions').query()).toBeNull();
    expect(asked('/retro-actions')).toBe(false);
  });
});
