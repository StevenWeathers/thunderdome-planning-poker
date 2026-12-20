import { describe, it, expect, vi, beforeEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import OrganizationsLanding from '../OrganizationsLanding.svelte';

const flags = vi.hoisted(() => ({}) as Record<string, boolean>);

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();

  return { ...config, AppConfig: new Proxy({ ...config.AppConfig }, { get: (t, k) => flags[k as string] ?? t[k] }) };
});

describe('Organizations landing page', () => {
  beforeEach(() => {
    Object.assign(flags, {
      FeatureProject: true,
      FeatureProjectWebhooks: true,
      OrgSSOEnabled: true,
      SubscriptionsEnabled: true,
    });
  });

  it('sets its own title', async () => {
    render(OrganizationsLanding);

    await expect.poll(() => document.title).toBe('Thunderdome for Organizations | Thunderdome');
  });

  it('highlights structure, skills, reviews, growth, recognition and administration', async () => {
    render(OrganizationsLanding);

    for (const name of [
      'See How Your Organization Fits Together',
      'Know Who Knows What',
      'Run Performance Reviews Where the Work Is',
      'Help People Grow',
      'Say Thanks, and Say It Privately',
      'Keep the Organization in Order',
    ]) {
      await expect.element(page.getByRole('heading', { name })).toBeInTheDocument();
    }
  });

  it('marks only what needs a paid plan', async () => {
    render(OrganizationsLanding);

    const badge = page.getByRole('link', { name: 'Single sign-on and webhooks: Organization plan' });
    await expect.element(badge).toHaveAttribute('href', '/subscriptions/pricing');
    await expect
      .element(page.getByText('Your own review templates are part of the Team and Organization plans'))
      .toBeInTheDocument();
  });

  it('does not offer single sign-on where the instance has none', async () => {
    flags.OrgSSOEnabled = false;
    render(OrganizationsLanding);

    await expect
      .element(page.getByRole('link', { name: 'Webhooks: Organization plan', exact: true }))
      .toBeInTheDocument();
    expect(page.getByText(/Single sign-on/).query()).toBeNull();
  });

  it('says that a review cycle is what hides the names of peers', async () => {
    render(OrganizationsLanding);

    await expect.element(page.getByText(/^In a review cycle, people see peer feedback/)).toBeInTheDocument();
  });

  it('invites visitors to register and to see the pricing', async () => {
    render(OrganizationsLanding);

    await expect
      .element(page.getByRole('link', { name: 'Create Your Organization' }))
      .toHaveAttribute('href', '/register');
    await expect
      .element(page.getByRole('link', { name: 'See pricing' }))
      .toHaveAttribute('href', '/subscriptions/pricing');
  });

  it('leaves out what the instance does not have', async () => {
    Object.assign(flags, { FeatureProject: false, FeatureProjectWebhooks: false, SubscriptionsEnabled: false });
    render(OrganizationsLanding);

    await expect.element(page.getByRole('heading', { name: 'Keep the Organization in Order' })).toBeInTheDocument();
    await expect.element(page.getByText(/webhooks/i)).not.toBeInTheDocument();
    await expect.element(page.getByText(/Project peer reviews/)).not.toBeInTheDocument();
    await expect.element(page.getByText(/Organization plan/)).not.toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'See pricing' })).not.toBeInTheDocument();
  });
});
