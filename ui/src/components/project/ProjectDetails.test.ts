import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ProjectDetails from './ProjectDetails.svelte';

describe('ProjectDetails', () => {
  it('links the owners the user may view and names the rest', async () => {
    render(ProjectDetails, {
      meta: {
        organization: { id: 'o1', name: 'Acme', canView: false },
        department: { id: 'd1', name: 'Engineering', canView: true },
        team: { id: 't1', name: 'Mobile', canView: true },
      },
      description: 'Ship the app',
    });

    await expect.element(page.getByText('Acme')).toBeVisible();
    expect(page.getByRole('link', { name: 'Acme' }).query()).toBeNull();
    await expect
      .element(page.getByRole('link', { name: 'Mobile' }))
      .toHaveAttribute('href', expect.stringContaining('/organization/o1/department/d1/team/t1'));
    await expect.element(page.getByTestId('project-description')).toHaveTextContent('Ship the app');
  });

  it('shows nothing for a project without details', async () => {
    render(ProjectDetails, { meta: {} });

    expect(page.getByTestId('project-owners').query()).toBeNull();
    expect(page.getByTestId('project-description').query()).toBeNull();
  });
});
