import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiEditor from './WikiEditor.svelte';
import type { WikiContent } from '../../types/wiki';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const rich = (bodyHtml: string): WikiContent => ({ format: 'rich', bodyHtml, markdown: '' });
const markdown = (source: string): WikiContent => ({ format: 'markdown', bodyHtml: '', markdown: source });

function setup(content: WikiContent, { lost = [] as string[] } = {}) {
  const xfetch = vi.fn((path: string, options?: any) =>
    path.endsWith('/convert')
      ? ok({ markdown: '**converted**', lost })
      : ok({
          bodyHtml: options.body.format === 'markdown' ? '<p>rendered</p>' : options.body.bodyHtml,
          lost,
        }),
  );
  const notifications = { danger: vi.fn() };
  const onChange = vi.fn();
  render(WikiEditor, {
    content,
    apiPrefix: '/api/teams/t',
    xfetch: xfetch as any,
    notifications: notifications as any,
    onChange,
  });

  return { xfetch, notifications, latest: () => onChange.mock.lastCall?.[0] as WikiContent };
}

const source = () => page.getByRole('textbox', { name: 'Markdown source' });
const body = () => page.getByRole('textbox', { name: 'Page content' });
const toMarkdown = () => userEvent.click(page.getByTestId('wiki-mode-markdown'));
const toRich = () => userEvent.click(page.getByTestId('wiki-mode-rich'));

describe('WikiEditor', () => {
  it('starts a table of work items in Markdown, on a line of its own', async () => {
    const { latest } = setup(markdown('# Plan'));

    await userEvent.click(source());
    await userEvent.keyboard('{Control>}{End}{/Control}');
    await userEvent.click(page.getByTestId('wiki-insert-work-items'));

    await vi.waitFor(() =>
      expect(latest()).toEqual(
        markdown('# Plan\n```work-items\nproject: KEY\nstatus: open\ncolumns: key, title, status, assignee\n```\n'),
      ),
    );
  });

  it('writes Markdown, and previews what the server renders', async () => {
    const { xfetch, latest } = setup(markdown('# Plan'));

    await userEvent.fill(source(), '# New plan');
    await vi.waitFor(() => expect(latest()).toEqual(markdown('# New plan')));
    await userEvent.click(page.getByTestId('wiki-view-preview'));

    await expect.element(page.getByTestId('wiki-preview')).toHaveTextContent('rendered');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t/wiki/preview', {
      body: { format: 'markdown', markdown: '# New plan' },
    });
  });

  it('leaves a page as it was written when switched and back', async () => {
    const { xfetch, latest } = setup(markdown('*  as   written'));

    await toRich();
    await expect.element(body()).toHaveTextContent('rendered');
    // switching alone changes nothing about what is saved
    expect(latest()).toEqual(markdown('*  as   written'));
    await toMarkdown();

    await expect.element(source()).toHaveValue('*  as   written');
    expect(latest()).toEqual(markdown('*  as   written'));
    expect(xfetch).toHaveBeenCalledTimes(1);
  });

  it('becomes rich text once written as rich text', async () => {
    const { latest } = setup(markdown('source'));

    await toRich();
    await expect.element(body()).toHaveTextContent('rendered');
    await userEvent.click(body());
    await userEvent.keyboard('!');

    await vi.waitFor(() => expect(latest().format).toBe('rich'));
    expect(latest().bodyHtml).toContain('!');
    expect(latest().markdown).toBe('');
  });

  it('converts rich text to Markdown, and gives the rich text back if nothing was written', async () => {
    const { latest } = setup(rich('<p>formatted</p>'));

    await toMarkdown();
    await expect.element(source()).toHaveValue('**converted**');
    expect(latest()).toEqual(rich('<p>formatted</p>'));

    await userEvent.fill(source(), '**edited**');
    await vi.waitFor(() => expect(latest()).toEqual(markdown('**edited**')));
  });

  it('asks before switching would lose something', async () => {
    const { latest } = setup(rich('<p style="text-align: center;">middle</p>'), { lost: ['alignment'] });

    await toMarkdown();
    await expect.element(page.getByText(/cannot hold: alignment/)).toBeVisible();
    await userEvent.click(page.getByTestId('confirm-cancel'));
    await expect.element(body()).toBeVisible();

    await toMarkdown();
    await userEvent.click(page.getByTestId('confirm-confirm'));
    await expect.element(source()).toHaveValue('**converted**');
    expect(latest().format).toBe('rich');
  });

  it('switches an empty page without asking the server', async () => {
    const { xfetch } = setup(rich(''));

    await toMarkdown();

    await expect.element(source()).toHaveValue('');
    expect(xfetch).not.toHaveBeenCalled();
  });

  it('previews rich text without losing the editor', async () => {
    setup(rich('<p>kept</p>'));

    await expect.element(body()).toHaveTextContent('kept');
    await userEvent.click(page.getByTestId('wiki-preview-toggle'));
    await expect.element(page.getByTestId('wiki-preview')).toHaveTextContent('kept');
    await userEvent.click(page.getByTestId('wiki-preview-toggle'));

    await expect.element(body()).toBeVisible();
    expect(page.getByTestId('wiki-preview').query()).toBeNull();
  });

  it('stays put when the server cannot convert', async () => {
    const { xfetch, notifications } = setup(rich('<p>formatted</p>'));
    xfetch.mockImplementationOnce(() => Promise.reject(new Error('offline')));

    await toMarkdown();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    await expect.element(body()).toBeVisible();
  });
});

describe('WikiEditor files', () => {
  it('turns down a dropped file that is not an image, rather than let the browser open it', async () => {
    setup(markdown('# Plan'));
    await expect.element(source()).toBeVisible();

    const transfer = new DataTransfer();
    transfer.items.add(new File(['x'], 'notes.pdf', { type: 'application/pdf' }));
    const dropped = new DragEvent('drop', { dataTransfer: transfer, bubbles: true, cancelable: true });
    source().element().dispatchEvent(dropped);

    expect(dropped.defaultPrevented).toBe(true);
    await expect.element(source()).toHaveValue('# Plan');
  });
});
