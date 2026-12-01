import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ImportModal from './ImportModal.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

function setup() {
  const notifications = {
    show: vi.fn(),
    success: vi.fn(),
    danger: vi.fn(),
    warning: vi.fn(),
    info: vi.fn(),
    removeToast: vi.fn(),
  };
  const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: [] }))));
  render(ImportModal, { xfetch, notifications, handleWorkItems: vi.fn() });
}

describe('ImportModal', () => {
  beforeEach(() => {
    (AppConfig as any).FeatureProject = true;
    (AppConfig as any).SubscriptionsEnabled = true;
  });

  it('offers work items without a subscription, other sessions only with one', async () => {
    user.create({ id: 'user-1', name: 'Sam', rank: 'REGISTERED', subscribed: false } as any);
    setup();

    await expect.element(page.getByTestId('import-from-work-items')).toBeVisible();
    expect(page.getByRole('button', { name: 'Import from Game' }).query()).toBeNull();
    expect(page.getByRole('button', { name: 'Import from Storyboard' }).query()).toBeNull();
  });

  it('offers every import with a subscription', async () => {
    user.create({ id: 'user-1', name: 'Sam', rank: 'REGISTERED', subscribed: true } as any);
    setup();

    await expect.element(page.getByTestId('import-from-work-items')).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Import from Game' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Import from Storyboard' })).toBeVisible();
  });
});
