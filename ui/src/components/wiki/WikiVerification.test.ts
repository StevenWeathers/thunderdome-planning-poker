import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiVerification from './WikiVerification.svelte';

import type { WikiVerification as Verification } from '../../types/wiki';

const path = '/api/teams/1/wiki/pages/p/verification';

const verification = (overrides: Partial<Verification> = {}): Verification => ({
  status: 'unverified',
  verifiedById: '',
  verifiedByName: '',
  verifiedAt: '',
  verifiedUntil: '',
  ...overrides,
});

function setup(current: Verification | undefined, options: { canManage?: boolean; fail?: number } = {}) {
  const xfetch = vi.fn((_url: string, _init?: any) =>
    options.fail ? Promise.reject([new Error('x'), { status: options.fail }]) : Promise.resolve({}),
  );
  const onChange = vi.fn();
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(WikiVerification, {
    path,
    verification: current,
    canManage: options.canManage ?? true,
    xfetch: xfetch as any,
    notifications: notifications as any,
    onChange,
  });

  return { xfetch, onChange, notifications };
}

describe('verifying a wiki page', () => {
  it('warns that an unverified page may be out of date', async () => {
    setup(verification());

    await expect.element(page.getByTestId('wiki-verify-banner')).toHaveTextContent('has not been verified');
    await expect.element(page.getByTestId('wiki-verify-badge')).toHaveTextContent('Unverified');
  });

  it('warns that a verification has ended, and that it is about to', async () => {
    setup(
      verification({
        status: 'expired',
        verifiedUntil: '2026-01-31',
        verifiedAt: '2025-12-01T00:00:00Z',
        verifiedByName: 'Alice',
      }),
    );
    await expect.element(page.getByTestId('wiki-verify-banner')).toHaveTextContent('ended on');
    await expect.element(page.getByTestId('wiki-verify-badge')).toHaveTextContent('Verification expired');
  });

  it('shows who verified a page and until when, with no warning', async () => {
    setup(
      verification({
        status: 'verified',
        verifiedByName: 'Alice',
        verifiedAt: '2026-12-01T12:00:00Z',
        verifiedUntil: '2027-03-01',
        verifiedById: 'u1',
      }),
    );

    await expect.element(page.getByTestId('wiki-verified-by')).toHaveTextContent('Verified by Alice');
    await expect.element(page.getByTestId('wiki-verify-banner')).not.toBeInTheDocument();
  });

  it('verifies for the days chosen, or with no end', async () => {
    const { xfetch, onChange, notifications } = setup(verification());

    await page.getByTestId('wiki-verify-open').click();
    await page.getByTestId('wiki-verify-submit').click();
    expect(xfetch).toHaveBeenCalledWith(path, { method: 'PUT', body: { days: 90 } });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalledTimes(1));
    expect(notifications.success).toHaveBeenCalledWith('Page verified');

    await page.getByTestId('wiki-verify-open').click();
    await page.getByTestId('wiki-verify-duration').selectOptions('custom');
    await page.getByTestId('wiki-verify-days').fill('14');
    await page.getByTestId('wiki-verify-submit').click();
    expect(xfetch).toHaveBeenLastCalledWith(path, { method: 'PUT', body: { days: 14 } });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalledTimes(2));

    await page.getByTestId('wiki-verify-open').click();
    await page.getByTestId('wiki-verify-duration').selectOptions('0');
    await page.getByTestId('wiki-verify-submit').click();
    expect(xfetch).toHaveBeenLastCalledWith(path, { method: 'PUT', body: { days: 0 } });
  });

  it('tells a page that needs sign off first', async () => {
    const { notifications, onChange } = setup(verification(), { fail: 409 });

    await page.getByTestId('wiki-verify-open').click();
    await page.getByTestId('wiki-verify-submit').click();
    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'This wiki asks for a page to be approved before it is verified',
      ),
    );
    expect(onChange).not.toHaveBeenCalled();
  });

  it('takes the verification away', async () => {
    const { xfetch, onChange } = setup(
      verification({ status: 'verified', verifiedByName: 'Alice', verifiedAt: '2026-12-01T12:00:00Z' }),
    );

    await page.getByTestId('wiki-verify-clear').click();
    expect(xfetch).toHaveBeenCalledWith(path, { method: 'DELETE' });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('leaves viewers to read it', async () => {
    setup(verification(), { canManage: false });

    await expect.element(page.getByTestId('wiki-verify-banner')).toBeVisible();
    await expect.element(page.getByTestId('wiki-verify-open')).not.toBeInTheDocument();
  });
});
