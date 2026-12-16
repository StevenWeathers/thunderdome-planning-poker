import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import FeedbackUnsubscribe from './FeedbackUnsubscribe.svelte';

const notifications = () => ({ success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() });

describe('FeedbackUnsubscribe', () => {
  it('does nothing until it is clicked, then unsubscribes', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({}) }));
    render(FeedbackUnsubscribe, { xfetch: xfetch as any, notifications: notifications() as any, token: 'tok' });

    expect(xfetch).not.toHaveBeenCalled();
    await page.getByTestId('feedback-unsubscribe').click();

    await expect.element(page.getByTestId('feedback-unsubscribed')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/shared/feedback-unsubscribe', {
      method: 'POST',
      body: { token: 'tok' },
    });
  });

  it('says so when the link is not one that was sent', async () => {
    const xfetch = vi.fn(() => Promise.reject([new Error('nope'), { status: 404 }]));
    render(FeedbackUnsubscribe, { xfetch: xfetch as any, notifications: notifications() as any, token: 'bad' });

    await page.getByTestId('feedback-unsubscribe').click();

    await expect.element(page.getByTestId('feedback-unsubscribe-invalid')).toBeVisible();
  });
});
