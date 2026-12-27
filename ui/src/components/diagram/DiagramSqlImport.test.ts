import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramSqlImport from './DiagramSqlImport.svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const found = {
  tables: [
    { name: 'users', columns: 2, references: [] },
    { name: 'orders', columns: 3, references: ['users'] },
  ],
  skipped: [{ statement: 'INSERT INTO', reason: 'unsupported', count: 4 }],
};

function show(tables: unknown = found) {
  const xfetch = vi.fn((path: string, _: { body: Record<string, unknown> }) =>
    answer(path.endsWith('/tables') ? tables : { diagram: { id: 'new' }, skipped: [] }),
  );
  const onDone = vi.fn();
  render(DiagramSqlImport, {
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
    apiPrefix: '/api/projects/p',
    onDone,
    onClose: vi.fn(),
  });

  return { xfetch, onDone };
}

describe('DiagramSqlImport', () => {
  it('lists the tables found and draws those chosen', async () => {
    const { xfetch, onDone } = show();

    await userEvent.fill(page.getByTestId('diagram-sql-script'), 'create table users (id int)');
    await page.getByTestId('diagram-sql-find').click();
    await expect.element(page.getByText('References users')).toBeVisible();
    await page.getByText('Left out (1)').click();
    await expect.element(page.getByText('INSERT INTO (4): not about tables')).toBeVisible();

    await page.getByRole('checkbox', { name: /^users/ }).click();
    await page.getByTestId('diagram-sql-keys').click();
    await page.getByTestId('diagram-sql-create').click();

    await vi.waitFor(() => expect(onDone).toHaveBeenCalledWith('new'));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagram-sql', {
      body: { sql: 'create table users (id int)', name: 'Database schema', tables: ['orders'], keysOnly: true },
    });
  });

  it('reads a script saved as UTF-16, and says when it holds no tables', async () => {
    const { xfetch } = show({ tables: [], skipped: [] });
    const bytes = new Uint8Array([0xff, 0xfe, ...[...'select 1'].flatMap(c => [c.charCodeAt(0), 0])]);

    await userEvent.upload(page.getByTestId('diagram-sql-file'), new File([bytes], 'schema.sql'));
    await expect.element(page.getByTestId('diagram-sql-script')).toHaveValue('select 1');
    await page.getByTestId('diagram-sql-find').click();

    await expect.element(page.getByText(/No tables were found/)).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagram-sql/tables', { body: { sql: 'select 1' } });
  });
});

describe('DiagramSqlImport into a diagram', () => {
  it('shows what would change before making the changes', async () => {
    const ops = [{ op: 'add', node: { id: 'n' } }];
    const xfetch = vi.fn((path: string, _: { body: Record<string, unknown> }) =>
      answer(
        path.endsWith('/tables')
          ? found
          : {
              ops,
              added: ['orders'],
              updated: [],
              connectors: 1,
              missingTables: ['legacy'],
              missingConnectors: [],
              skipped: [],
            },
      ),
    );
    const into = { diagramId: 'd', save: vi.fn(() => Promise.resolve(true)), apply: vi.fn() };
    const onClose = vi.fn();
    render(DiagramSqlImport, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      apiPrefix: '/api/projects/p',
      into,
      onClose,
    });

    await userEvent.fill(page.getByTestId('diagram-sql-script'), 'create table orders (id int)');
    await page.getByTestId('diagram-sql-find').click();
    await page.getByTestId('diagram-sql-update').click();
    await page.getByTestId('diagram-sql-create').click();

    await expect.element(page.getByText('Tables to add: orders')).toBeVisible();
    await expect.element(page.getByText('On the diagram but not in the SQL, and kept: legacy')).toBeVisible();
    expect(into.apply).not.toHaveBeenCalled();
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagrams/d/sql', {
      body: {
        sql: 'create table orders (id int)',
        tables: ['users', 'orders'],
        keysOnly: false,
        updateColumns: true,
      },
    });

    await page.getByTestId('diagram-sql-create').click();
    expect(into.apply).toHaveBeenCalledWith(ops);
    expect(onClose).toHaveBeenCalled();
  });
});
