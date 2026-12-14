import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';
import RichText from '../workitem/RichText.svelte';

const PIXEL = 'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7';

const body = () => page.getByRole('textbox', { name: 'Body' });

function savedImage(onChange: ReturnType<typeof vi.fn>) {
  const html = onChange.mock.lastCall?.[0] ?? '';

  return new DOMParser().parseFromString(html, 'text/html').querySelector('img');
}

describe('the size and caption of an image', () => {
  it('are set by clicking it in a page', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, {
      label: 'Body',
      content: `<p><img src="${PIXEL}" alt="Chart" width="300" height="200"></p>`,
      onChange,
      fullPage: true,
    });

    await body().getByAltText('Chart').click();
    await page.getByRole('combobox', { name: 'Image width' }).selectOptions('50%');
    const caption = page.getByRole('textbox', { name: 'Caption' });
    await caption.click();
    await userEvent.keyboard('Sales by month');

    await vi.waitFor(() => expect(savedImage(onChange)?.getAttribute('title')).toBe('Sales by month'));
    expect(savedImage(onChange)?.getAttribute('width')).toBe('50%');
    expect(savedImage(onChange)?.hasAttribute('height')).toBe(false);
    // typing the caption stayed in its field, and it shows under the image
    await expect.element(caption).toHaveFocus();
    await expect.element(body().getByText('Sales by month')).toBeInTheDocument();
  });

  it('are not offered outside a page', async () => {
    render(RichTextEditor, {
      label: 'Body',
      content: `<p><img src="${PIXEL}" alt="Chart" width="100" height="100"></p>`,
    });

    await body().getByAltText('Chart').click();

    expect(page.getByRole('combobox', { name: 'Image width' }).query()).toBeNull();
  });

  it('are shown to a reader', async () => {
    render(RichText, {
      html: `<p><img src="${PIXEL}" alt="Chart" width="50%" title="Sales by month"></p>`,
      testid: 'shown',
    });

    const frame = () => page.getByTestId('shown').element().querySelector<HTMLElement>('.image-figure');
    await vi.waitFor(() => expect(frame()?.textContent).toBe('Sales by month'));
    expect(frame()!.style.width).toBe('50%');
  });
});
