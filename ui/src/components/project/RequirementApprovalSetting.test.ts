import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RequirementApprovalSetting from './RequirementApprovalSetting.svelte';

function setup(options: { enabled?: boolean; fail?: number } = {}) {
  const xfetch = vi.fn(() =>
    options.fail ? Promise.reject([new Error('x'), { status: options.fail }]) : Promise.resolve({}),
  );
  const onSaved = vi.fn();
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(RequirementApprovalSetting, {
    xfetch: xfetch as any,
    notifications: notifications as any,
    projectId: 'p1',
    enabled: options.enabled ?? false,
    onSaved,
  });

  return { xfetch, onSaved, notifications };
}

describe('asking for sign-off of requirements', () => {
  it('turns it on for the project', async () => {
    const { xfetch, onSaved } = setup();

    await page.getByTestId('requirement-approval-enabled').click();

    await vi.waitFor(() => expect(onSaved).toHaveBeenCalledWith(true));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/requirement-approval', {
      method: 'PUT',
      body: { enabled: true },
    });
  });

  it('turns it off again', async () => {
    const { xfetch } = setup({ enabled: true });

    await expect.element(page.getByTestId('requirement-approval-enabled')).toBeChecked();
    await page.getByTestId('requirement-approval-enabled').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(expect.any(String), expect.objectContaining({ body: { enabled: false } })),
    );
  });

  it('says it needs a subscription and puts the box back', async () => {
    const { notifications, onSaved } = setup({ fail: 403 });

    await page.getByTestId('requirement-approval-enabled').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Sign-off needs a subscription.'));
    expect(onSaved).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('requirement-approval-enabled')).not.toBeChecked();
  });
});
