import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import OrgReportingImport from './OrgReportingImport.svelte';
import OrgReportingSuggestions from './OrgReportingSuggestions.svelte';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const notifications = { success: vi.fn(), danger: vi.fn() } as any;

function renderImport(errors: unknown[]) {
  const xfetch = vi.fn((url: string, _options?: any) =>
    respond({ rows: 1, roleChanges: 1, linksAdded: 1, primaryChanged: 0, errors, applied: !url.includes('preview') }),
  );
  const handleImported = vi.fn();
  render(OrgReportingImport, { props: { xfetch: xfetch as any, notifications, apiPrefix: '/org', handleImported } });

  return { xfetch, handleImported };
}

const chooseFile = () =>
  userEvent.upload(page.getByLabelText('CSV file'), new File(['Email\na@x.io\n'], 'lines.csv', { type: 'text/csv' }));

describe('OrgReportingImport', () => {
  it('previews the file and then saves it', async () => {
    const { xfetch, handleImported } = renderImport([]);

    await chooseFile();
    await expect
      .element(page.getByText('Roles changed for: 1. Lines added: 1. Primary leads changed: 0.'))
      .toBeVisible();
    expect(xfetch.mock.calls[0][0]).toBe('/org/reporting-links/import?preview=true');
    expect(handleImported).not.toHaveBeenCalled();

    await page.getByTestId('org-reporting-import-save').click();
    await vi.waitFor(() => expect(handleImported).toHaveBeenCalled());
    expect(xfetch.mock.calls[1][0]).toBe('/org/reporting-links/import');
  });

  it('lists the rows that are wrong and offers no save', async () => {
    renderImport([{ row: 3, code: 'UNKNOWN_PERSON', value: 'z@x.io' }]);

    await chooseFile();

    await expect.element(page.getByTestId('org-import-error')).toHaveTextContent('Row 3: Not a member');
    await expect.element(page.getByTestId('org-reporting-import-save')).toBeDisabled();
  });
});

describe('OrgReportingSuggestions', () => {
  it('gives a lead without a role one before linking the chosen members', async () => {
    const xfetch = vi.fn((url: string, _options?: any) =>
      respond(
        url.endsWith('suggestions')
          ? [
              { userId: 'b', userName: 'Bo', leadId: 'a', leadName: 'Ada', teamName: 'Crew' },
              { userId: 'c', userName: 'Cy', leadId: 'a', leadName: 'Ada', teamName: 'Crew' },
            ]
          : null,
      ),
    );
    render(OrgReportingSuggestions, {
      props: {
        xfetch: xfetch as any,
        notifications,
        apiPrefix: '/org',
        memberRoles: [],
        roles: [{ id: 'r1', name: 'Manager', kind: 'reporting' } as any],
      },
    });

    await page.getByRole('checkbox', { name: 'Cy (Crew)' }).click();
    await page.getByTestId('org-suggestion-accept').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/org/reporting-links', {
        body: { userIds: ['b'], leadId: 'a', roleId: 'r1', primary: false },
      }),
    );
    expect(xfetch).toHaveBeenCalledWith('/org/users/a/roles', {
      method: 'PUT',
      body: { roleIds: ['r1'], primaryRoleId: 'r1' },
    });
  });
});
