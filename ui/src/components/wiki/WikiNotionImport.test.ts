import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiNotionImport from './WikiNotionImport.svelte';

const zip = new File(['zip'], 'Export.zip', { type: 'application/zip' });

const wikiPages = [
  { id: 'p1', parentId: null, title: 'Handbook', position: 0, icon: '' },
  { id: 'p2', parentId: 'p1', title: 'Onboarding', position: 0, icon: '' },
];

const done = {
  pages: 3,
  images: 1,
  files: 0,
  skippedImages: 0,
  skippedFiles: 0,
  emptiedPages: 0,
  skippedDatabases: ['Tasks'],
  skippedBlocks: 2,
};

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

function setup(respond: (path: string, options?: any) => Promise<unknown>, pageId = '') {
  const xfetch = vi.fn(respond);
  const danger = vi.fn();
  const onImported = vi.fn();
  render(WikiNotionImport, {
    path: '/api/teams/1/wiki/import',
    pages: wikiPages as any,
    pageId,
    xfetch: xfetch as any,
    notifications: { danger, success: vi.fn() } as any,
    onImported,
    toggleClose: vi.fn(),
  });

  return { xfetch, danger, onImported };
}

describe('importing a Notion export', () => {
  it('uploads the zip under the page chosen, and says what was left out', async () => {
    const { xfetch, onImported } = setup(() => answer(done));

    await page.getByRole('combobox', { name: 'Import under' }).selectOptions('p2');
    await userEvent.upload(page.getByLabelText('Export zip'), zip);
    await page.getByRole('button', { name: 'Import', exact: true }).click();

    await expect.element(page.getByRole('status')).toHaveTextContent('Imported pages: 3, images: 1, files: 0.');
    await expect.element(page.getByRole('status')).toHaveTextContent('Databases left out: Tasks.');
    await expect.element(page.getByRole('status')).toHaveTextContent('could not be brought across: 2');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/import/notion?parentId=p2', {
      method: 'POST',
      body: expect.any(File),
      headers: { 'content-type': 'application/zip' },
    });
    expect(onImported).toHaveBeenCalled();
  });

  it('starts under the page being read', async () => {
    const { xfetch } = setup(() => answer(done), 'p1');

    await userEvent.upload(page.getByLabelText('Export zip'), zip);
    await page.getByRole('button', { name: 'Import', exact: true }).click();

    await expect.element(page.getByRole('status')).toBeVisible();
    expect(xfetch.mock.calls[0][0]).toBe('/api/teams/1/wiki/import/notion?parentId=p1');
  });

  it('says why a file was not taken', async () => {
    const { danger, onImported } = setup(() =>
      Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: 'NOTION_EXPORT_INVALID' }) }]),
    );

    await userEvent.upload(page.getByLabelText('Export zip'), zip);
    await page.getByRole('button', { name: 'Import', exact: true }).click();

    await vi.waitFor(() =>
      expect(danger).toHaveBeenCalledWith("That isn't a Notion export of Markdown & CSV or of HTML."),
    );
    expect(onImported).not.toHaveBeenCalled();
  });
});

describe('importing from the Notion API', () => {
  const found = [
    { id: 'n1', title: 'Roadmap', parentId: '' },
    { id: 'n2', title: 'Q1', parentId: 'n1' },
    { id: 'n3', title: 'Notes', parentId: '' },
  ];
  const connection = { id: 'c1', name: 'Our Notion', provider: 'notion', status: 'ok' };

  // the connections are asked for first, then the pages, then the import
  const respond = (path: string) =>
    path.endsWith('/connections')
      ? answer([connection, { id: 'c2', name: 'Our Jira', provider: 'jira_cloud', status: 'ok' }])
      : path.endsWith('/pages')
        ? answer(found)
        : answer(done);

  it('lists the pages the connection can read, and imports those chosen', async () => {
    const { xfetch } = setup(respond);

    await page.getByRole('radio', { name: 'Notion integration' }).click();
    await page.getByRole('button', { name: 'Find pages' }).click();
    await expect.element(page.getByRole('checkbox', { name: 'Roadmap' })).toBeVisible();

    // a page under one that is chosen comes with it
    await page.getByRole('checkbox', { name: 'Q1' }).click();
    await page.getByRole('checkbox', { name: 'Roadmap' }).click();
    await expect.element(page.getByRole('checkbox', { name: 'Q1' })).toBeDisabled();
    await page.getByRole('checkbox', { name: 'Notes' }).click();
    await page.getByRole('button', { name: 'Import', exact: true }).click();

    await expect.element(page.getByRole('status')).toHaveTextContent('Imported pages: 3');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/1/wiki/import/notion/pages', { body: { connectionId: 'c1' } });
    expect(xfetch).toHaveBeenLastCalledWith('/api/teams/1/wiki/import/notion/api', {
      body: { connectionId: 'c1', pageIds: ['n1', 'n3'], parentId: '' },
    });
  });

  it('only offers Notion connections that work', async () => {
    setup(respond);

    await page.getByRole('radio', { name: 'Notion integration' }).click();

    await expect.element(page.getByRole('option', { name: 'Our Notion' })).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Our Jira' }).query()).toBeNull();
  });

  it('says when there is no connection', async () => {
    setup(path => (path.endsWith('/connections') ? answer([]) : answer(found)));

    await page.getByRole('radio', { name: 'Notion integration' }).click();

    await expect.element(page.getByText('You have no working Notion connection.', { exact: false })).toBeVisible();
    expect(page.getByRole('button', { name: 'Find pages' }).query()).toBeNull();
  });

  it('needs pages chosen before it imports', async () => {
    setup(respond);

    await page.getByRole('radio', { name: 'Notion integration' }).click();
    await page.getByRole('button', { name: 'Find pages' }).click();

    await expect.element(page.getByRole('button', { name: 'Import', exact: true })).toBeDisabled();
  });

  it.each([
    ['CONNECTION_UNAUTHORIZED', 'The tool rejected the access token'],
    [
      'ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED',
      'Importing from Notion with an integration needs a subscription. Importing an export is free.',
    ],
  ])('says why the pages could not be listed: %s', async (code, message) => {
    const { danger } = setup(path =>
      path.endsWith('/connections')
        ? answer([connection])
        : Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: code }) }]),
    );

    await page.getByRole('radio', { name: 'Notion integration' }).click();
    await page.getByRole('button', { name: 'Find pages' }).click();

    await vi.waitFor(() => expect(danger).toHaveBeenCalledWith(message));
  });
});
