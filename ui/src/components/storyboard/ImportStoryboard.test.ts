import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ImportStoryboard from './ImportStoryboard.svelte';

const csv = 'Goal,Column,Story\nSign up,Start,One\nSign up,Start,Two\n';
const file = (content: string, name = 'stories.csv') => new File([content], name, { type: 'text/csv' });
const result = (extra: Record<string, unknown> = {}) => ({
  applied: false,
  goals: 1,
  columns: 1,
  stories: 2,
  labels: 0,
  errors: [],
  warnings: [],
  ...extra,
});

function setup(responses: Record<string, unknown>[]) {
  const xfetch = vi.fn();
  for (const response of responses) {
    xfetch.mockResolvedValueOnce({ json: () => Promise.resolve({ data: response }) });
  }
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const closeModal = vi.fn();
  render(ImportStoryboard, { storyboardId: 'sb1', xfetch, notifications, closeModal });

  return { xfetch, notifications, closeModal };
}

describe('ImportStoryboard', () => {
  it('shows what a file would add before anything is added', async () => {
    const { xfetch } = setup([result()]);

    await userEvent.upload(page.getByTestId('import-file'), file(csv));

    await expect
      .element(page.getByTestId('import-summary'))
      .toHaveTextContent('Adds 2 stories, 1 goals, 1 columns and 0 labels.');
    expect(xfetch).toHaveBeenCalledTimes(1);
    const [path, options] = xfetch.mock.calls[0];
    expect(path).toBe('/api/storyboards/sb1/import');
    expect(options.body.dryRun).toBe(true);
    expect(options.body.rows).toHaveLength(2);
    expect(options.body.rows[0]).toMatchObject({ goal: 'Sign up', column: 'Start', story: 'One' });
    await expect.element(page.getByTestId('import-run')).toBeEnabled();
  });

  it('imports once chosen, and says so', async () => {
    const { xfetch, notifications, closeModal } = setup([result(), result({ applied: true })]);
    await userEvent.upload(page.getByTestId('import-file'), file(csv));
    await expect.element(page.getByTestId('import-run')).toBeEnabled();

    await userEvent.click(page.getByTestId('import-run'));

    await vi.waitFor(() => expect(closeModal).toHaveBeenCalled());
    expect(xfetch.mock.calls[1][1].body.dryRun).toBe(false);
    expect(notifications.success).toHaveBeenCalledWith('The stories were imported.');
  });

  it('lists the rows with errors, by their line in the file, and does not allow importing', async () => {
    setup([result({ errors: [{ row: 2, code: 'name_required' }] })]);

    await userEvent.upload(page.getByTestId('import-file'), file('Goal,Column,Story\nG,C,One\nG,,Two'));

    await expect
      .element(page.getByTestId('import-errors'))
      .toHaveTextContent('Row 3: the goal, column or story has no name');
    await expect.element(page.getByTestId('import-run')).toBeDisabled();
  });

  it('lists what will be left out', async () => {
    setup([result({ warnings: [{ row: 1, code: 'link_invalid' }] })]);

    await userEvent.upload(page.getByTestId('import-file'), file(csv));

    await expect.element(page.getByTestId('import-warnings')).toHaveTextContent('Row 2: the link is not a web address');
    await expect.element(page.getByTestId('import-run')).toBeEnabled();
  });

  it('refuses a file without the columns, without asking the server', async () => {
    const { xfetch } = setup([]);

    await userEvent.upload(page.getByTestId('import-file'), file('Name,Value\na,b'));

    await expect
      .element(page.getByTestId('import-problem'))
      .toHaveTextContent('needs the columns Goal, Column and Story');
    expect(xfetch).not.toHaveBeenCalled();
    await expect.element(page.getByTestId('import-run')).toBeDisabled();
  });

  it('has nothing to import before a file is chosen', async () => {
    setup([]);

    await expect.element(page.getByTestId('import-run')).toBeDisabled();
  });
});

describe('ImportStoryboard file formats', () => {
  it('shows the structure of each file on request', async () => {
    setup([]);

    await expect.element(page.getByTestId('import-example-csv')).not.toBeVisible();
    await userEvent.click(page.getByText('File format'));

    await expect.element(page.getByTestId('import-example-csv')).toHaveTextContent('Goal,Column,Story');
    await expect.element(page.getByTestId('import-example-json')).toHaveTextContent('"goals"');
    await expect.element(page.getByTestId('import-example-xml')).toHaveTextContent('<storyboard>');
  });

  it('imports a JSON file', async () => {
    const { xfetch } = setup([result()]);
    const json = '{"goals":[{"name":"G","columns":[{"name":"C","stories":[{"name":"One"}]}]}]}';

    await userEvent.upload(page.getByTestId('import-file'), file(json, 'board.json'));

    await expect.element(page.getByTestId('import-run')).toBeEnabled();
    expect(xfetch.mock.calls[0][1].body.rows).toMatchObject([{ goal: 'G', column: 'C', story: 'One' }]);
  });

  it('says when a file cannot be read', async () => {
    setup([]);

    await userEvent.upload(page.getByTestId('import-file'), file('{nope', 'board.json'));

    await expect.element(page.getByTestId('import-problem')).toHaveTextContent('could not be read');
  });
});
