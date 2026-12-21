import { describe, it, expect, vi, beforeEach } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import SelfHostingLanding from '../SelfHostingLanding.svelte';
import { appRoutes } from '../../config';

const flags = vi.hoisted(() => ({}) as Record<string, unknown>);

vi.mock('../../config', async importOriginal => {
  const config = await importOriginal<typeof import('../../config')>();
  const appConfig = { ...config.AppConfig, RepoURL: 'https://github.com/example/thunderdome' };

  return {
    ...config,
    AppConfig: new Proxy(appConfig, { get: (t, k) => flags[k as string] ?? t[k as keyof typeof t] }),
  };
});

const docs = 'https://github.com/example/thunderdome/blob/main/docs';

describe('Self-hosting page', () => {
  beforeEach(() => {
    Object.assign(flags, {
      FeatureMCP: true,
      FeatureProjectWebhooks: true,
      OrganizationsEnabled: true,
      OrgSSOEnabled: true,
    });
  });

  it('sets its own title', async () => {
    render(SelfHostingLanding);

    await expect.poll(() => document.title).toBe('Self-Hosting Thunderdome');
  });

  it('covers what an organization weighs up', async () => {
    render(SelfHostingLanding);

    for (const name of [
      'Cost and Features',
      'Data Ownership',
      'Infrastructure Ownership',
      'Sign In and Security',
      'Administration',
      'Configuration and Flexibility',
      'What You Take On',
    ]) {
      await expect.element(page.getByRole('heading', { name, exact: true })).toBeInTheDocument();
    }
  });

  it('shows the admin screens in light and dark', async () => {
    const { container } = render(SelfHostingLanding);

    await expect.element(page.getByRole('heading', { name: 'A Look at the Admin Panel' })).toBeInTheDocument();
    for (const name of ['selfhost_admin_dashboard', 'selfhost_system_status', 'selfhost_configuration']) {
      for (const theme of ['light', 'dark']) {
        expect(container.querySelector(`img[src*="${name}_"][src$="_${theme}.png"]`)).not.toBeNull();
      }
    }
  });

  it('does not promise two-factor to every sign in method', async () => {
    render(SelfHostingLanding);

    await expect.element(page.getByText(/^Two-factor authentication .* for email and password/)).toBeInTheDocument();
  });

  it('says that organizations can have their own single sign-on when self-hosted too', async () => {
    render(SelfHostingLanding);

    await expect.element(page.getByRole('cell', { name: /organization admins connect their own/ })).toBeInTheDocument();
    await expect.element(page.getByText(/organizations can also connect their own OpenID Connect/)).toBeInTheDocument();
  });

  it('is plain about avatars leaving the network', async () => {
    render(SelfHostingLanding);

    await expect.element(page.getByText(/Avatars use Gravatar by default/)).toBeInTheDocument();
  });

  it('compares who handles what, leaving prices to the pricing page', async () => {
    render(SelfHostingLanding);

    for (const name of [
      'Hosting',
      'Upgrades',
      'Backups',
      'Email',
      'SSO setup',
      'Integration credentials',
      'Data location',
      'Support',
      'Cost',
    ]) {
      await expect.element(page.getByRole('rowheader', { name, exact: true })).toBeInTheDocument();
    }
    await expect
      .element(page.getByRole('table').getByRole('link', { name: 'See pricing' }))
      .toHaveAttribute('href', appRoutes.subscriptionPricing);
  });

  it('says there is no paid support, and offers a donation', async () => {
    render(SelfHostingLanding);

    await expect.element(page.getByText(/There is no paid support or SLA/)).toBeInTheDocument();
    await expect
      .element(page.getByRole('link', { name: 'donate to its development' }))
      .toHaveAttribute('href', 'https://paypal.me/smweathers?locale.x=en_US');
  });

  it('promises no migration between hosted and self-hosted', async () => {
    render(SelfHostingLanding);

    await expect.element(page.getByText(/There is no automated migration/)).toBeInTheDocument();
  });

  it('ends with the installation guide and the hosted plans as equal next steps', async () => {
    render(SelfHostingLanding);

    const install = page.getByRole('link', { name: 'Read the installation guide' });
    const hosted = page.getByRole('link', { name: 'See hosted plans' });
    await expect.element(install).toHaveAttribute('href', `${docs}/INSTALLATION.md`);
    await expect.element(hosted).toHaveAttribute('href', appRoutes.subscriptionPricing);
    expect(install.element().className).toBe(hosted.element().className);
    await expect
      .element(page.getByRole('link', { name: 'Configuration reference' }))
      .toHaveAttribute('href', `${docs}/CONFIGURATION.md`);
    await expect
      .element(page.getByRole('link', { name: 'View on GitHub' }))
      .toHaveAttribute('href', 'https://github.com/example/thunderdome');
  });

  it('leaves out what the instance does not have', async () => {
    Object.assign(flags, {
      FeatureMCP: false,
      FeatureProjectWebhooks: false,
      OrganizationsEnabled: false,
      OrgSSOEnabled: false,
    });
    render(SelfHostingLanding);

    await expect.element(page.getByRole('heading', { name: 'Administration' })).toBeInTheDocument();
    await expect.element(page.getByText(/MCP/)).not.toBeInTheDocument();
    await expect.element(page.getByText(/webhooks/i)).not.toBeInTheDocument();
    await expect.element(page.getByText(/organizations/i)).not.toBeInTheDocument();
    await expect.element(page.getByText(/Organization plan/)).not.toBeInTheDocument();
  });
});
