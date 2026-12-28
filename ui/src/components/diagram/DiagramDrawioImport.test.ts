import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramDrawioImport from './DiagramDrawioImport.svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const drawn = (name: string, shapes = 2) => ({ name, shapes, connectors: 1, tooLarge: false, skipped: [] as any[] });

function setup(pages: unknown[], create = (page: number) => answer({ diagram: { id: `d${page}` } })) {
  const props = {
    xfetch: vi.fn((_: string, options: { body: Record<string, any> }) =>
      options.body.preview ? answer({ pages }) : create(options.body.page),
    ),
    notifications: { danger: vi.fn(), success: vi.fn() },
    apiPrefix: '/api/projects/p',
    onDone: vi.fn(),
    onImported: vi.fn(),
    onClose: vi.fn(),
  };
  render(DiagramDrawioImport, props as any);

  return props;
}

const choose = (name = 'arch.drawio') =>
  userEvent.upload(page.getByTestId('diagram-drawio-file'), new File(['<mxfile/>'], name));

describe('DiagramDrawioImport', () => {
  it('shows what a page would draw and lose, and opens the diagram made of it', async () => {
    const props = setup([{ ...drawn('Page-1'), skipped: [{ reason: 'image', count: 3 }] }]);

    await choose();
    await expect.element(page.getByText('Shapes: 2, connectors: 1')).toBeVisible();
    await expect.element(page.getByText('Pictures left out: 3')).toBeVisible();
    await page.getByTestId('diagram-drawio-submit').click();

    await vi.waitFor(() => expect(props.onDone).toHaveBeenCalledWith('d0'));
    expect(props.xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagram-drawio', {
      body: { drawio: '<mxfile/>', page: 0, name: 'arch' },
    });
  });

  it('makes a diagram of each page chosen, leaving those with nothing', async () => {
    const props = setup([drawn('Web'), drawn('Blank', 0), drawn('Data')]);

    await choose();
    await expect.element(page.getByText('Nothing to import')).toBeVisible();
    await page.getByTestId('diagram-drawio-submit').click();

    await vi.waitFor(() => expect(props.onImported).toHaveBeenCalled());
    expect(props.xfetch.mock.calls.slice(1).map(([, options]) => [options.body.page, options.body.name])).toEqual([
      [0, 'arch - Web'],
      [2, 'arch - Data'],
    ]);
    expect(props.notifications.success).toHaveBeenCalledWith('Diagrams imported: 2');
    expect(props.onClose).toHaveBeenCalled();
    expect(props.onDone).not.toHaveBeenCalled();
  });

  it('keeps what was made when a later page fails, and does not make it again', async () => {
    let full = true;
    const props = setup([drawn('Web'), drawn('Data')], number =>
      number === 1 && full
        ? Promise.reject([
            new Error(),
            { status: 409, json: () => Promise.resolve({ error: 'DIAGRAM_LIMIT_REACHED' }) },
          ])
        : answer({ diagram: { id: `d${number}` } }),
    );

    await choose();
    await page.getByTestId('diagram-drawio-submit').click();
    await vi.waitFor(() => expect(props.notifications.danger).toHaveBeenCalled());
    expect(props.onImported).toHaveBeenCalled();
    expect(props.onClose).not.toHaveBeenCalled();

    full = false;
    await page.getByTestId('diagram-drawio-submit').click();
    await vi.waitFor(() => expect(props.onClose).toHaveBeenCalled());
    expect(props.xfetch.mock.calls.slice(1).map(([, options]) => options.body.page)).toEqual([0, 1, 1]);
  });

  it('says when the file is not one it reads', async () => {
    const danger = vi.fn();
    const xfetch = vi.fn(() =>
      Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: 'DRAWIO_UNREADABLE' }) }]),
    );
    render(DiagramDrawioImport, {
      xfetch: xfetch as any,
      notifications: { danger } as any,
      apiPrefix: '/api/projects/p',
      onDone: vi.fn(),
      onImported: vi.fn(),
      onClose: vi.fn(),
    });

    await choose('notes.xml');

    await vi.waitFor(() => expect(danger).toHaveBeenCalledWith('This isn’t a draw.io file that can be read.'));
  });
});
