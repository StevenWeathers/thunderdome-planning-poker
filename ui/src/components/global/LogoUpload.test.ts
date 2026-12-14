import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import LogoUpload from './LogoUpload.svelte';
import { logoSrc } from './entityColor';

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: { ...config.AppConfig, FeatureLogoUploads: true, SubscriptionsEnabled: false } };
});

function notifications() {
  return { show: vi.fn(), success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn(), removeToast: vi.fn() };
}

describe('logoSrc', () => {
  it('is empty without a logo, and carries the version otherwise', () => {
    expect(logoSrc('/api/teams/1', 0)).toBe('');
    expect(logoSrc('/api/teams/1', 42)).toBe('/api/teams/1/logo?v=42');
  });
});

describe('LogoUpload', () => {
  it('shows nothing to people who cannot edit and have no logo to remove', () => {
    const { container } = render(LogoUpload, {
      apiPath: '/api/teams/1',
      name: 'Acme',
      canEdit: false,
      xfetch: vi.fn(),
      notifications: notifications(),
    });

    expect(container.querySelector('[data-testid="logo-upload"]')).toBeNull();
  });

  it('offers upload without remove while there is no logo', () => {
    const { container } = render(LogoUpload, {
      apiPath: '/api/teams/1',
      name: 'Acme',
      canEdit: true,
      xfetch: vi.fn(),
      notifications: notifications(),
    });

    expect(container.querySelector('[data-testid="logo-upload-button"]')).not.toBeNull();
    expect(container.querySelector('[data-testid="logo-remove-button"]')).toBeNull();
  });

  it('offers remove once there is a logo', () => {
    const { container } = render(LogoUpload, {
      apiPath: '/api/teams/1',
      name: 'Acme',
      canEdit: true,
      logoVersion: 5,
      xfetch: vi.fn(),
      notifications: notifications(),
    });

    expect(container.querySelector('[data-testid="logo-remove-button"]')).not.toBeNull();
  });

  it('refuses a file over the size limit without sending it', async () => {
    const xfetch = vi.fn();
    const n = notifications();
    const { container } = render(LogoUpload, {
      apiPath: '/api/teams/1',
      name: 'Acme',
      canEdit: true,
      xfetch,
      notifications: n,
    });

    const input = container.querySelector('[data-testid="logo-file"]') as HTMLInputElement;
    const big = new File([new Uint8Array(2 * 1024 * 1024 + 1)], 'big.png', { type: 'image/png' });
    const transfer = new DataTransfer();
    transfer.items.add(big);
    input.files = transfer.files;
    input.dispatchEvent(new Event('change', { bubbles: true }));

    await vi.waitFor(() => expect(n.danger).toHaveBeenCalled());
    expect(xfetch).not.toHaveBeenCalled();
  });

  it('posts the file to the logo address', async () => {
    const xfetch = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: { logoVersion: 7 } }))));
    const n = notifications();
    const { container } = render(LogoUpload, {
      apiPath: '/api/teams/1',
      name: 'Acme',
      canEdit: true,
      xfetch,
      notifications: n,
    });

    const input = container.querySelector('[data-testid="logo-file"]') as HTMLInputElement;
    const transfer = new DataTransfer();
    transfer.items.add(new File([new Uint8Array(10)], 'a.png', { type: 'image/png' }));
    input.files = transfer.files;
    input.dispatchEvent(new Event('change', { bubbles: true }));

    await vi.waitFor(() => expect(n.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/logo', expect.objectContaining({ method: 'POST' }));
  });
});
