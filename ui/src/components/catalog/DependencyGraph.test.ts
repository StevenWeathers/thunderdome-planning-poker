import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import DependencyGraph from './DependencyGraph.svelte';

const ref = (id: string, name: string) => ({ id, name, lifecycle: 'production' as const });

describe('DependencyGraph', () => {
  it('draws the service between those that use it and those it depends on', async () => {
    render(DependencyGraph, {
      name: 'Billing',
      dependsOn: [ref('s2', 'Ledger'), ref('s4', 'Tax')],
      usedBy: [ref('s3', 'Checkout')],
      hrefOf: (id: string) => `/services/${id}`,
    });

    await expect.element(page.getByTestId('service-graph')).toHaveAttribute('aria-label', 'Dependency graph');
    await expect.element(page.getByTestId('service-graph-self')).toHaveTextContent('Billing');
    await expect.element(page.getByRole('link', { name: 'Ledger' })).toHaveAttribute('href', '/services/s2');
    await expect.element(page.getByRole('link', { name: 'Tax' })).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Checkout' })).toHaveAttribute('href', '/services/s3');
  });

  it('shortens long names', async () => {
    render(DependencyGraph, {
      name: 'A very long service name that goes on',
      dependsOn: [],
      usedBy: [],
      hrefOf: () => '',
    });

    expect(page.getByTestId('service-graph-self').element().textContent).toBe('A very long service nam…');
  });
});
