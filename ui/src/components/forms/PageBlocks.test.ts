import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';
import MarkdownEditor from '../wiki/MarkdownEditor.svelte';

const body = () => page.getByRole('textbox', { name: 'Body' });

const paragraphs = (onChange: ReturnType<typeof vi.fn>) =>
  [...new DOMParser().parseFromString(onChange.mock.lastCall?.[0] ?? '', 'text/html').body.querySelectorAll('p')].map(
    p => p.textContent,
  );

describe('the blocks of a page in the rich text editor', () => {
  it('are put in from the slash menu, a block as paragraphs of its own', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true });

    await body().click();
    await userEvent.keyboard('/columns');
    await page.getByRole('listbox').getByRole('option', { name: 'Three columns' }).click();

    await vi.waitFor(() =>
      expect(paragraphs(onChange)).toEqual(['{{columns}}', '', '{{column}}', '', '{{column}}', '', '{{/columns}}']),
    );
  });

  it('are put in from the toolbar too', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true });

    await body().click();
    await userEvent.selectOptions(page.getByTestId('rich-text-insert-block'), 'toc');

    await vi.waitFor(() => expect(paragraphs(onChange)).toContain('{{toc}}'));
  });

  it('make a status from choices, among the words', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true });

    await body().click();
    await userEvent.keyboard('Now ');
    await userEvent.selectOptions(page.getByTestId('rich-text-insert-block'), 'status');
    await expect.element(page.getByTestId('wiki-block-apply')).toBeDisabled();
    await userEvent.fill(page.getByTestId('wiki-block-label'), 'Ready');
    await userEvent.selectOptions(page.getByTestId('wiki-block-color'), 'green');
    await page.getByTestId('wiki-block-apply').click();

    await vi.waitFor(() => expect(paragraphs(onChange)).toEqual(['Now {{status:green:Ready}}']));
  });

  it('change a date the cursor is inside of', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, {
      label: 'Body',
      onChange,
      fullPage: true,
      content: '<p>Due {{date:2026-12-15}}</p>',
    });

    await body().click();
    await userEvent.keyboard('{End}{ArrowLeft}{ArrowLeft}{ArrowLeft}');
    await userEvent.selectOptions(page.getByTestId('rich-text-insert-block'), 'date');
    await expect.element(page.getByTestId('wiki-block-date')).toHaveValue('2026-12-15');
    await userEvent.fill(page.getByTestId('wiki-block-date'), '2027-01-02');
    await page.getByTestId('wiki-block-apply').click();

    await vi.waitFor(() => expect(paragraphs(onChange)).toEqual(['Due {{date:2027-01-02}}']));
  });

  it('are left out of the small editors', async () => {
    render(RichTextEditor, { label: 'Body', onChange: vi.fn() });

    await body().click();
    await userEvent.keyboard('/toc');

    expect(page.getByRole('option', { name: 'On this page' }).query()).toBeNull();
    expect(page.getByTestId('rich-text-insert-block').query()).toBeNull();
  });
});

describe('the blocks of a page in the Markdown editor', () => {
  it('change a status the cursor is in', async () => {
    const onChange = vi.fn();
    render(MarkdownEditor, { content: 'A {{status:gray:Todo}} b', onChange, preview: vi.fn() } as any);

    const field = page.getByRole('textbox');
    await field.click();
    (field.element() as HTMLTextAreaElement).setSelectionRange(5, 5);
    await userEvent.selectOptions(page.getByTestId('wiki-insert-block'), 'status');
    await expect.element(page.getByTestId('wiki-block-label')).toHaveValue('Todo');
    await userEvent.fill(page.getByTestId('wiki-block-label'), 'Shipped');
    await userEvent.selectOptions(page.getByTestId('wiki-block-color'), 'purple');
    await page.getByTestId('wiki-block-apply').click();

    await vi.waitFor(() => expect(onChange).toHaveBeenLastCalledWith('A {{status:purple:Shipped}} b'));
  });
});

describe('a report of pages and an included page', () => {
  const pageLinks = [
    { id: '0198a8b2-7c1e-7d0a-9a3f-2b6c4d5e6f70', title: 'Terms', url: '/wiki/0198a8b2-7c1e-7d0a-9a3f-2b6c4d5e6f70' },
  ];

  it('are made from choices, each as a paragraph of its own', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Body', onChange, fullPage: true, pageLinks, labelNames: ['Ops', 'Docs'] } as any);

    await body().click();
    await userEvent.selectOptions(page.getByTestId('rich-text-insert-block'), 'report');
    await userEvent.selectOptions(page.getByTestId('wiki-block-report-label'), 'Ops');
    await userEvent.selectOptions(page.getByTestId('wiki-block-report-review'), 'overdue');
    await userEvent.selectOptions(page.getByTestId('wiki-block-report-owner'), 'me');
    await page.getByTestId('wiki-block-apply').click();
    await vi.waitFor(() => expect(paragraphs(onChange)).toEqual(['{{report:label=Ops;review=overdue;owner=me}}']));

    await userEvent.selectOptions(page.getByTestId('rich-text-insert-block'), 'include');
    await expect.element(page.getByTestId('wiki-block-apply')).toBeDisabled();
    await userEvent.selectOptions(page.getByTestId('wiki-block-page'), pageLinks[0].id);
    await page.getByTestId('wiki-block-apply').click();
    await vi.waitFor(() =>
      expect(paragraphs(onChange)).toEqual([
        '{{report:label=Ops;review=overdue;owner=me}}',
        `{{include:${pageLinks[0].id}}}`,
      ]),
    );
  });

  it('are changed where the cursor is, and the properties block is put in as it is', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, {
      label: 'Body',
      onChange,
      fullPage: true,
      labelNames: ['Ops'],
      content: '<p>{{report:label=Ops}}</p>',
    } as any);

    await body().click();
    await userEvent.selectOptions(page.getByTestId('rich-text-insert-block'), 'report');
    await expect.element(page.getByTestId('wiki-block-report-label')).toHaveValue('Ops');
    await userEvent.selectOptions(page.getByTestId('wiki-block-report-review'), 'due');
    await page.getByTestId('wiki-block-apply').click();
    await vi.waitFor(() => expect(paragraphs(onChange)).toEqual(['{{report:label=Ops;review=due}}']));

    await userEvent.selectOptions(page.getByTestId('rich-text-insert-block'), 'properties');
    await vi.waitFor(() => expect(paragraphs(onChange)).toEqual(['{{report:label=Ops;review=due}}', '{{properties}}']));
  });

  it('are made in the Markdown editor too', async () => {
    const onChange = vi.fn();
    render(MarkdownEditor, { content: 'Hello', onChange, preview: vi.fn(), pageLinks } as any);

    await userEvent.selectOptions(page.getByTestId('wiki-insert-block'), 'include');
    await userEvent.selectOptions(page.getByTestId('wiki-block-page'), pageLinks[0].id);
    await page.getByTestId('wiki-block-apply').click();

    await vi.waitFor(() => expect(onChange.mock.lastCall?.[0]).toContain(`{{include:${pageLinks[0].id}}}`));
  });
});
