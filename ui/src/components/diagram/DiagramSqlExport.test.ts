import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramSqlExport from './DiagramSqlExport.svelte';

const table = (id: string, text: string) => ({ id, type: 'table', text }) as any;

const answer = {
  sql: 'CREATE TABLE "users" ();\n',
  tables: 1,
  problems: [{ subject: 'orders → users', reason: 'not_included' }],
  converted: [{ column: 'users.id', from: 'uuid', to: 'char(36)' }],
};

function show(selected: string[] = []) {
  const xfetch = vi.fn((_: string) => Promise.resolve({ json: () => Promise.resolve({ data: answer }) }));
  const save = vi.fn(() => Promise.resolve(true));
  render(DiagramSqlExport, {
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
    apiPrefix: '/api/projects/p',
    diagramId: 'd',
    name: 'Shop',
    tables: [table('a', 'users\nid int PK'), table('b', 'orders\nid int PK')],
    selected,
    save,
    onClose: vi.fn(),
  });

  return { xfetch, save };
}

describe('DiagramSqlExport', () => {
  it('writes every table when none is selected', async () => {
    const { xfetch, save } = show();

    await page.getByTestId('diagram-ddl-submit').click();

    await expect.element(page.getByTestId('diagram-ddl-script')).toHaveValue(answer.sql);
    await expect
      .element(page.getByText('orders → users: the referenced table was not chosen, so the key is left out'))
      .toBeVisible();
    expect(save).toHaveBeenCalled();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagrams/d/sql');
  });

  it('writes for MySQL when chosen, saying which types changed', async () => {
    const { xfetch } = show();

    await expect.element(page.getByTestId('diagram-ddl-dialect')).toHaveValue('postgresql');
    await page.getByTestId('diagram-ddl-dialect').selectOptions('mysql');
    await page.getByTestId('diagram-ddl-submit').click();

    await expect.element(page.getByText('users.id: uuid → char(36)')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagrams/d/sql?dialect=mysql');
  });

  it('starts with the tables selected on the diagram', async () => {
    const { xfetch } = show(['b', 'other']);

    await expect.element(page.getByRole('checkbox', { name: 'users' })).not.toBeChecked();
    await page.getByTestId('diagram-ddl-submit').click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagrams/d/sql?ids=b'));
  });
});
