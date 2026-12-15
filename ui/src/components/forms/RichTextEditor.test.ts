import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import RichTextEditor from './RichTextEditor.svelte';

function setup(content = '', uploadImage?: (file: File) => Promise<string>) {
  const onChange = vi.fn();
  render(RichTextEditor, { content, label: 'Description', onChange, uploadImage });

  return { onChange, textbox: page.getByRole('textbox', { name: 'Description' }) };
}

const latest = (onChange: ReturnType<typeof vi.fn>) => {
  const html = onChange.mock.lastCall?.[0] ?? '';
  const container = document.createElement('div');
  container.innerHTML = html;

  return { html, container };
};

const sam = '0f8fad5b-d9cb-469f-a165-70867728950e';
const people = [
  { id: '7c9e6679-7425-40de-944b-e07fc1f90ae7', name: 'Alex Kim' },
  { id: sam, name: 'Sam Lee' },
];

describe('RichTextEditor', () => {
  it('mentions the person chosen after typing @', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Description', onChange, people });
    const list = page.getByRole('listbox', { name: 'Mention a person' });

    await userEvent.click(page.getByRole('textbox', { name: 'Description' }));
    await userEvent.keyboard('Ask @');
    await expect.element(list.getByRole('option', { name: 'Alex Kim' })).toBeVisible();
    await userEvent.keyboard('sam');
    expect(list.getByRole('option').elements()).toHaveLength(1);
    await userEvent.keyboard('{Enter}please');

    await vi.waitFor(() => {
      const mention = latest(onChange).container.querySelector('[data-mention]');
      expect(mention?.getAttribute('data-mention')).toBe(sam);
      expect(mention?.textContent).toBe('@Sam Lee');
      expect(latest(onChange).container.textContent).toBe('Ask @Sam Lee please');
    });
    expect(list.query()).toBeNull();
  });

  it('offers them under the cursor in the page editor, which is too tall to list them below', async () => {
    render(RichTextEditor, { label: 'Description', people, fullPage: true });
    const textbox = page.getByRole('textbox', { name: 'Description' });

    await userEvent.click(textbox);
    await userEvent.keyboard('Ask @');
    const list = page.getByRole('listbox', { name: 'Mention a person' });
    await expect.element(list).toBeVisible();

    await vi.waitFor(() => {
      const line = textbox.element().querySelector('p')!.getBoundingClientRect();
      const offered = list.element().getBoundingClientRect();
      expect(offered.top).toBeGreaterThanOrEqual(line.top);
      expect(offered.top - line.bottom).toBeLessThan(20);
    });
  });

  it('leaves an @ as typed once dismissed, or in an address', async () => {
    const onChange = vi.fn();
    render(RichTextEditor, { label: 'Description', onChange, people });
    const list = page.getByRole('listbox', { name: 'Mention a person' });

    await userEvent.click(page.getByRole('textbox', { name: 'Description' }));
    await userEvent.keyboard('me@sam');
    expect(list.query()).toBeNull();
    await userEvent.keyboard(' @sam');
    await expect.element(list).toBeVisible();
    await userEvent.keyboard('{Escape}');

    expect(list.query()).toBeNull();
    await vi.waitFor(() => expect(latest(onChange).container.textContent).toBe('me@sam @sam'));
    expect(latest(onChange).container.querySelector('[data-mention]')).toBeNull();
  });

  it('keeps a mention through an edit', async () => {
    const { onChange, textbox } = setup(`<p>Hi <span data-mention="${sam}">@Sam Lee</span></p><p>end</p>`);
    await expect.element(textbox.getByText('end')).toBeVisible();

    await userEvent.click(textbox.getByText('end'));
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(latest(onChange).container.textContent).toContain('end!'));
    expect(latest(onChange).container.querySelector(`[data-mention="${sam}"]`)?.textContent).toBe('@Sam Lee');
  });

  it('reports typed text as HTML, and nothing once emptied', async () => {
    const { onChange, textbox } = setup();

    await userEvent.click(textbox);
    await userEvent.keyboard('Hello');
    await vi.waitFor(() => expect(latest(onChange).container.querySelector('p')?.textContent).toBe('Hello'));

    await userEvent.keyboard('{Control>}a{/Control}{Backspace}');
    await vi.waitFor(() => expect(latest(onChange).html).toBe(''));
  });

  it('applies formatting from the toolbar', async () => {
    const { onChange, textbox } = setup();

    await userEvent.click(textbox);
    await userEvent.click(page.getByRole('button', { name: 'Bold' }));
    await userEvent.click(textbox);
    await userEvent.keyboard('strong words');

    await vi.waitFor(() =>
      expect(latest(onChange).container.querySelector('b, strong')?.textContent).toBe('strong words'),
    );
  });

  it('keeps existing formatting through an edit', async () => {
    const { onChange, textbox } = setup(
      '<h2>Title</h2><p><strong>bold</strong> <em>italic</em> <u>under</u> <s>struck</s> ' +
        '<a href="https://example.com">link</a></p><ul><li>one</li></ul><ol><li>first</li></ol>' +
        '<blockquote>quoted</blockquote><pre>code()</pre>',
    );
    await expect.element(textbox.getByText('quoted')).toBeVisible();
    // loading is not a change
    expect(onChange.mock.calls.every(([html]) => html.includes('Title'))).toBe(true);

    await userEvent.click(textbox.getByText('Title'));
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(latest(onChange).container.querySelector('h2')?.textContent).toContain('!'));
    const { container } = latest(onChange);
    const text = (selector: string) => container.querySelector(selector)?.textContent;
    expect(text('b, strong')).toBe('bold');
    expect(text('i, em')).toBe('italic');
    expect(text('u')).toBe('under');
    expect(text('s')).toBe('struck');
    expect(container.querySelector('a')?.getAttribute('href')).toBe('https://example.com');
    expect(text('ul li')).toBe('one');
    expect(text('ol li')).toBe('first');
    expect(text('blockquote')).toBe('quoted');
    expect(text('pre')).toBe('code()');
  });

  it('inserts a table and changes its rows and columns', async () => {
    const { onChange, textbox } = setup();
    const cells = () => latest(onChange).container.querySelectorAll('th, td').length;
    const rows = () => latest(onChange).container.querySelectorAll('tr').length;

    await userEvent.click(textbox);
    await userEvent.click(page.getByRole('button', { name: 'Insert table' }));
    await userEvent.keyboard('Name');
    await vi.waitFor(() => expect(latest(onChange).container.querySelector('th')?.textContent).toBe('Name'));
    expect(rows()).toBe(3);
    expect(cells()).toBe(9);
    await expect.element(page.getByRole('button', { name: 'Insert table' })).toBeDisabled();

    await userEvent.click(page.getByRole('button', { name: 'Add row' }));
    await vi.waitFor(() => expect(rows()).toBe(4));
    await userEvent.click(page.getByRole('button', { name: 'Add column' }));
    await vi.waitFor(() => expect(cells()).toBe(16));
    await userEvent.click(page.getByRole('button', { name: 'Delete table' }));
    await vi.waitFor(() => expect(latest(onChange).container.querySelector('table')).toBeNull());
  });

  it('keeps an existing table through an edit', async () => {
    const { onChange, textbox } = setup(
      '<p>before</p><table><tbody><tr><th>Step</th><th>Result</th></tr>' +
        '<tr><td>Sign in</td><td colspan="1">Works</td></tr></tbody></table>',
    );

    await userEvent.click(textbox.getByText('before'));
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(latest(onChange).container.querySelector('p')?.textContent).toBe('before!'));
    const { container } = latest(onChange);
    const texts = (selector: string) => [...container.querySelectorAll(selector)].map(cell => cell.textContent);
    expect(texts('th')).toEqual(['Step', 'Result']);
    expect(texts('td')).toEqual(['Sign in', 'Works']);
  });

  it('colors and highlights the selection, and can remove the color', async () => {
    const { onChange, textbox } = setup('<p>warning</p>');
    const style = () => latest(onChange).container.querySelector<HTMLElement>('span')?.style;

    await userEvent.click(textbox.getByText('warning'));
    await userEvent.keyboard('{Control>}a{/Control}');
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Text color' }), 'Red');
    await vi.waitFor(() => expect(style()?.color).toBe('rgb(220, 38, 38)'));
    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Highlight' }), 'Yellow');
    await vi.waitFor(() => expect(style()?.backgroundColor).toBe('rgba(250, 204, 21, 0.4)'));

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Text color' }), 'Default color');
    await vi.waitFor(() => expect(style()?.color).toBe(''));
    expect(style()?.backgroundColor).toBe('rgba(250, 204, 21, 0.4)');
  });

  it('keeps existing colors through an edit', async () => {
    const { onChange, textbox } = setup(
      '<p><span style="color: rgb(220, 38, 38)">red <strong style="color: rgb(22, 163, 74)">green</strong></span></p>' +
        '<p><u style="background-color: rgba(250, 204, 21, 0.4)">marked</u> plain</p>',
    );

    await userEvent.click(textbox.getByText('plain'));
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(latest(onChange).container.textContent).toContain('plain!'));
    const styled = [...latest(onChange).container.querySelectorAll<HTMLElement>('span, strong')];
    const of = (text: string) => styled.find(element => element.textContent === text)?.style;
    expect(of('red ')?.color).toBe('rgb(220, 38, 38)');
    expect(of('green')?.color).toBe('rgb(22, 163, 74)');
    expect(of('marked')?.backgroundColor).toBe('rgba(250, 204, 21, 0.4)');
    expect(of(' plain!')?.color ?? '').toBe('');
  });

  const png = (name: string) => new File([new Uint8Array([137, 80, 78, 71])], name, { type: 'image/png' });

  it('offers no images without somewhere to store them', async () => {
    setup();

    await expect.element(page.getByRole('button', { name: 'Bold' })).toBeVisible();
    expect(page.getByRole('button', { name: 'Insert image' }).query()).toBeNull();
  });

  it('uploads a chosen file and inserts it with its description', async () => {
    const uploadImage = vi.fn(() => Promise.resolve('/api/projects/p/images/1'));
    const { onChange } = setup('', uploadImage);

    await userEvent.click(page.getByRole('button', { name: 'Insert image' }));
    await userEvent.fill(page.getByRole('textbox', { name: 'Image description' }), 'Sign in screen');
    await userEvent.upload(page.getByLabelText('Image file'), png('shot.png'));

    // an image alone is a description, not an empty one
    await vi.waitFor(() => {
      const image = latest(onChange).container.querySelector('img');
      expect(image?.getAttribute('src')).toBe('/api/projects/p/images/1');
      expect(image?.getAttribute('alt')).toBe('Sign in screen');
    });
    expect(uploadImage).toHaveBeenCalledOnce();
  });

  it('uploads a pasted image', async () => {
    const uploadImage = vi.fn(() => Promise.resolve('/api/projects/p/images/2'));
    const { onChange, textbox } = setup('', uploadImage);
    await userEvent.click(textbox);

    const clipboardData = new DataTransfer();
    clipboardData.items.add(png('image.png'));
    textbox.element().dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true }));

    await vi.waitFor(() => expect(latest(onChange).container.querySelector('img')?.getAttribute('alt')).toBe('image'));
  });

  it('inserts nothing when an upload fails', async () => {
    const uploadImage = vi.fn(() => Promise.reject(new Error('no')));
    const { onChange } = setup('', uploadImage);

    await userEvent.click(page.getByRole('button', { name: 'Insert image' }));
    await userEvent.upload(page.getByLabelText('Image file'), png('shot.png'));

    await vi.waitFor(() => expect(uploadImage).toHaveBeenCalled());
    expect(onChange).not.toHaveBeenCalledWith(expect.stringContaining('<img'));
  });

  it('keeps existing images through an edit, except unsafe sources', async () => {
    const { onChange, textbox } = setup(
      '<p>text <img src="/api/projects/p/images/3" alt="a" width="20"></p>' +
        '<p><img src="https://example.com/b.png" alt="b"><img src="data:image/png;base64,iVBORw0KGgo=" alt="c"></p>' +
        '<p><img src="//example.com/d.png" alt="d"><img src="javascript:alert(1)" alt="e"></p>',
    );

    await userEvent.click(textbox.getByText('text'));
    await userEvent.keyboard('{Home}!');

    await vi.waitFor(() => expect(latest(onChange).container.textContent).toContain('!'));
    const { container } = latest(onChange);
    expect([...container.querySelectorAll('img')].map(image => image.alt)).toEqual(['a', 'b', 'c']);
    expect(container.querySelector('img')?.getAttribute('width')).toBe('20');
  });

  it('adds web, mail and in app links', async () => {
    const { onChange, textbox } = setup('<p>docs</p>');

    await userEvent.click(textbox.getByText('docs'));
    await userEvent.keyboard('{Control>}a{/Control}');
    await userEvent.click(page.getByRole('button', { name: 'Link', exact: true }));
    const address = page.getByRole('textbox', { name: 'Link address' });
    await userEvent.fill(address, 'javascript:alert(1)');
    await userEvent.keyboard('{Enter}');
    await expect.element(address).toBeVisible();

    await userEvent.fill(address, 'https://example.com/docs');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() =>
      expect(latest(onChange).container.querySelector('a')?.getAttribute('href')).toBe('https://example.com/docs'),
    );
  });

  it('links to a path within the app, but not to another site without saying so', async () => {
    const { onChange, textbox } = setup('<p>docs</p>');

    await userEvent.click(textbox.getByText('docs'));
    await userEvent.keyboard('{Control>}a{/Control}');
    await userEvent.click(page.getByRole('button', { name: 'Link', exact: true }));
    const address = page.getByRole('textbox', { name: 'Link address' });
    for (const outside of ['//example.com', '/\\example.com']) {
      await userEvent.fill(address, outside);
      await userEvent.keyboard('{Enter}');
      await expect.element(address).toBeVisible();
    }

    await userEvent.fill(address, '/projects/1/wiki');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() =>
      expect(latest(onChange).container.querySelector('a')?.getAttribute('href')).toBe('/projects/1/wiki'),
    );
  });

  it('adds a divider from the toolbar, and keeps one through an edit', async () => {
    const { onChange, textbox } = setup('<p>above</p><hr><p>below</p>');

    await userEvent.click(textbox.getByText('below'));
    await userEvent.keyboard('{End}!');
    await vi.waitFor(() => expect(latest(onChange).container.textContent).toContain('below!'));
    expect(latest(onChange).container.querySelectorAll('hr')).toHaveLength(1);

    await userEvent.click(page.getByRole('button', { name: 'Insert divider' }));
    await vi.waitFor(() => expect(latest(onChange).container.querySelectorAll('hr')).toHaveLength(2));
  });

  describe('code blocks', () => {
    const code = (onChange: ReturnType<typeof vi.fn>) => latest(onChange).container.querySelector('pre');

    it('saves the language chosen, and the code as text alone', async () => {
      const { onChange, textbox } = setup();

      await userEvent.click(textbox);
      await userEvent.selectOptions(page.getByRole('combobox', { name: 'Paragraph style' }), 'Code block');
      await userEvent.selectOptions(page.getByRole('combobox', { name: 'Code language' }), 'Go');
      await userEvent.keyboard('func main() {{}{Enter}return');

      await vi.waitFor(() => expect(code(onChange)?.textContent).toBe('func main() {}\nreturn'));
      expect(code(onChange)?.dataset.language).toBe('go');
      expect(code(onChange)?.children).toHaveLength(0);
      // while it is being written the words are colored
      expect(textbox.element().querySelector('.token.keyword')?.textContent).toBe('func');
    });

    it('keeps the language, lines and opening blank line through an edit', async () => {
      const { onChange, textbox } = setup('<p>intro</p><pre data-language="go">\n\nfunc a()\n\tb()</pre>');

      await userEvent.click(textbox.getByText('intro'));
      await userEvent.keyboard('{End}!');

      await vi.waitFor(() => expect(latest(onChange).container.querySelector('p')?.textContent).toBe('intro!'));
      expect(code(onChange)?.textContent).toBe('\nfunc a()\n\tb()');
      expect(code(onChange)?.dataset.language).toBe('go');
      expect(latest(onChange).html).toContain('<pre');
      expect(latest(onChange).html).toMatch(/<pre[^>]*>\n\n/);
    });

    it('leaves a block naming no language plain', async () => {
      const { onChange, textbox } = setup('<p>intro</p><pre>const a = 1</pre>');

      await userEvent.click(textbox.getByText('intro'));
      await userEvent.keyboard('{End}!');

      await vi.waitFor(() => expect(latest(onChange).container.querySelector('p')?.textContent).toBe('intro!'));
      expect(code(onChange)?.textContent).toBe('const a = 1');
      expect(code(onChange)?.dataset.language).toBeUndefined();
    });
  });

  describe('commands', () => {
    const list = () => page.getByRole('listbox', { name: 'Insert block' });

    it('turns the line into the block chosen after typing /', async () => {
      const { onChange, textbox } = setup();

      await userEvent.click(textbox);
      await userEvent.keyboard('/head');
      expect(list().getByRole('option').elements()).toHaveLength(6);
      await userEvent.keyboard('{ArrowDown}{Enter}Plan');

      await vi.waitFor(() => expect(latest(onChange).container.querySelector('h2')?.textContent).toBe('Plan'));
      expect(latest(onChange).container.textContent).toBe('Plan');
      expect(list().query()).toBeNull();
    });

    it.each([
      ['/todo', 'li[role="checkbox"]'],
      ['/ul', 'ul > li'],
      ['/code', 'pre'],
      ['/quote', 'blockquote'],
    ])('makes a block with %s', async (typed, selector) => {
      const { onChange, textbox } = setup();

      await userEvent.click(textbox);
      await userEvent.keyboard(`${typed}{Enter}done`);

      await vi.waitFor(() => expect(latest(onChange).container.querySelector(selector)?.textContent).toBe('done'));
    });

    it.each([
      ['/diagram', 'mermaid', 'flowchart LR', 'svg'],
      ['/math', 'math', 'frac', '.katex'],
    ])('inserts a block with %s, drawn beside the page as it is written', async (typed, language, source, drawnAs) => {
      const { onChange, textbox } = setup();

      await userEvent.click(textbox);
      await userEvent.keyboard(`${typed}{Enter}`);

      await vi.waitFor(() => expect(latest(onChange).container.querySelector('pre')?.dataset.language).toBe(language));
      expect(latest(onChange).container.querySelector('pre')?.textContent).toContain(source);
      await vi.waitFor(
        () => expect(page.getByTestId('drawn-preview').element().querySelector(drawnAs)).not.toBeNull(),
        { timeout: 15000 },
      );
    });

    it('says in the preview when what is written cannot be drawn', async () => {
      const { textbox } = setup('<pre data-language="mermaid">flowchart LR\nA --&gt; B</pre>');

      await userEvent.click(textbox);
      await userEvent.keyboard('{Control>}a{/Control}nonsense');
      await vi.waitFor(
        () => expect(page.getByTestId('drawn-preview').element().querySelector('[data-drawn="error"]')).not.toBeNull(),
        { timeout: 15000 },
      );
    });

    it('inserts a table by clicking it', async () => {
      const { onChange, textbox } = setup();

      await userEvent.click(textbox);
      await userEvent.keyboard('/tab');
      await userEvent.click(list().getByRole('option', { name: 'Insert table' }));

      await vi.waitFor(() => expect(latest(onChange).container.querySelectorAll('tr')).toHaveLength(3));
      expect(latest(onChange).container.textContent).toBe('');
    });

    it('opens the image fields', async () => {
      const { textbox } = setup('', () => Promise.resolve('/x'));

      await userEvent.click(textbox);
      await userEvent.keyboard('/img{Enter}');

      await expect.element(page.getByRole('textbox', { name: 'Image description' })).toBeVisible();
    });

    it('leaves a / as typed once dismissed, within a word, or in code', async () => {
      const { onChange, textbox } = setup();

      await userEvent.click(textbox);
      await userEvent.keyboard('and/or');
      expect(list().query()).toBeNull();
      await userEvent.keyboard(' /code');
      await expect.element(list()).toBeVisible();
      await userEvent.keyboard('{Escape}');
      expect(list().query()).toBeNull();
      await vi.waitFor(() => expect(latest(onChange).container.textContent).toBe('and/or /code'));

      await userEvent.selectOptions(page.getByRole('combobox', { name: 'Paragraph style' }), 'Code block');
      await userEvent.keyboard('{End} /');
      expect(list().query()).toBeNull();
    });
  });

  it('sets subscript and superscript from the toolbar', async () => {
    const { onChange, textbox } = setup('<p>H2O x2</p>');

    await userEvent.click(textbox.getByText('H2O x2'));
    await userEvent.keyboard('{Control>}a{/Control}');
    const subscript = page.getByRole('button', { name: 'Subscript' });
    await userEvent.click(subscript);
    await expect.element(subscript).toHaveAttribute('aria-pressed', 'true');
    await vi.waitFor(() => expect(latest(onChange).container.querySelector('sub')?.textContent).toBe('H2O x2'));

    // a text can't be both, so the other button replaces it
    await userEvent.click(page.getByRole('button', { name: 'Superscript' }));
    await vi.waitFor(() => expect(latest(onChange).container.querySelector('sup')?.textContent).toBe('H2O x2'));
    expect(latest(onChange).container.querySelector('sub')).toBeNull();
  });

  it('indents and outdents a paragraph from the toolbar', async () => {
    const { onChange, textbox } = setup('<p>step</p>');

    await userEvent.click(textbox.getByText('step'));
    await userEvent.click(page.getByRole('button', { name: 'Increase indent' }));
    await vi.waitFor(() =>
      expect(latest(onChange).container.querySelector('p')?.style.paddingInlineStart).toBe('40px'),
    );

    await userEvent.click(page.getByRole('button', { name: 'Decrease indent' }));
    await vi.waitFor(() => expect(latest(onChange).container.querySelector('p')?.style.paddingInlineStart).toBe(''));
  });

  it('nests a list item when indented', async () => {
    const { onChange, textbox } = setup('<ul><li>one</li><li>two</li></ul>');

    await userEvent.click(textbox.getByText('two'));
    await userEvent.click(page.getByRole('button', { name: 'Increase indent' }));

    await vi.waitFor(() => expect(latest(onChange).container.querySelector('ul ul li')?.textContent).toBe('two'));
  });

  it('keeps the alignment, indent and sub/superscript of Quill content through an edit', async () => {
    const { onChange, textbox } = setup(
      '<p class="ql-align-center">mid</p><p class="ql-indent-2">deep</p>' +
        '<ul><li>a</li><li class="ql-indent-1">b</li></ul><p>H<sub>2</sub>O x<sup>2</sup></p>',
    );
    await expect.element(textbox.getByText('mid')).toBeVisible();

    await userEvent.click(textbox.getByText('mid'));
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(latest(onChange).container.textContent).toContain('mid!'));
    const { container } = latest(onChange);
    const paragraphs = container.querySelectorAll<HTMLElement>('p');
    expect(paragraphs[0].style.textAlign).toBe('center');
    expect(paragraphs[1].style.paddingInlineStart).toBe('80px');
    expect(container.querySelector('ul ul li')?.textContent).toBe('b');
    expect(container.querySelector('sub')?.textContent).toBe('2');
    expect(container.querySelector('sup')?.textContent).toBe('2');
  });

  it('keeps the direction of right to left content', async () => {
    const { onChange, textbox } = setup('<p class="ql-direction-rtl ql-align-right">مرحبا</p>');
    await expect.element(textbox.getByText('مرحبا')).toBeVisible();

    await userEvent.click(textbox.getByText('مرحبا'));
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(latest(onChange).container.textContent).toContain('!'));
    const paragraph = latest(onChange).container.querySelector<HTMLElement>('p');
    expect(paragraph?.getAttribute('dir')).toBe('rtl');
    expect(paragraph?.style.textAlign).toBe('right');
  });

  it('can fill the card around it, without its own border', async () => {
    const framed = render(RichTextEditor, { label: 'Framed' });
    const frame = (label: string) => page.getByRole('textbox', { name: label }).element().closest('div.bg-white');
    expect(frame('Framed')?.classList.contains('border')).toBe(true);
    framed.unmount();

    render(RichTextEditor, { label: 'Flush', flush: true });
    expect(frame('Flush')?.classList.contains('border')).toBe(false);
    expect(frame('Flush')?.classList.contains('rounded-lg')).toBe(false);
  });

  describe('Markdown shortcuts', () => {
    const typed = async (text: string) => {
      const { onChange, textbox } = setup();
      await userEvent.click(textbox);
      await userEvent.keyboard(text);

      return onChange;
    };

    it.each([
      ['## Plan', 'h2', 'Plan'],
      ['# Plan', 'h1', 'Plan'],
      ['#### Plan', 'h4', 'Plan'],
      ['### Notes', 'h3', 'Notes'],
      ['- one', 'ul > li', 'one'],
      ['1. one', 'ol > li', 'one'],
      ['> said', 'blockquote', 'said'],
    ])('turns %s into its block', async (text, selector, content) => {
      const onChange = await typed(text);

      await vi.waitFor(() => expect(latest(onChange).container.querySelector(selector)?.textContent).toBe(content));
    });

    it('keeps adding items to a list', async () => {
      const onChange = await typed('- one{Enter}two');

      await vi.waitFor(() => expect(latest(onChange).container.querySelectorAll('ul > li')).toHaveLength(2));
    });

    it('makes a divider from ---', async () => {
      const onChange = await typed('--- after');

      await vi.waitFor(() => {
        const { container } = latest(onChange);
        expect(container.querySelector('hr')).not.toBeNull();
        expect(container.textContent).toBe('after');
      });
    });

    it('formats text between markers', async () => {
      const onChange = await typed('a **bold** and *italic* and ~~gone~~ and `code` ');

      await vi.waitFor(() => {
        const { container } = latest(onChange);
        expect(container.querySelector('strong')?.textContent).toBe('bold');
        expect(container.querySelector('em')?.textContent).toBe('italic');
        expect(container.querySelector('s')?.textContent).toBe('gone');
        expect(container.querySelector('code')?.textContent).toBe('code');
      });
    });

    it('starts a checklist with - [ ]', async () => {
      const onChange = await typed('- [[ ] first{Enter}second');

      await vi.waitFor(() => {
        const items = [...latest(onChange).container.querySelectorAll('li[role="checkbox"]')];
        expect(items.map(item => item.getAttribute('aria-checked'))).toEqual(['false', 'false']);
      });
    });

    it('makes only the item typed as a checkbox one, below bullets', async () => {
      const onChange = await typed('- plain{Enter}[[x] done');

      await vi.waitFor(() => {
        const { container } = latest(onChange);
        expect(container.querySelectorAll('ul > li:not([role])')).toHaveLength(1);
        expect(container.querySelector('li[role="checkbox"]')?.getAttribute('aria-checked')).toBe('true');
      });
    });

    it('keeps which checklist items are ticked through an edit', async () => {
      const onChange = vi.fn();
      render(RichTextEditor, {
        content:
          '<ul><li role="checkbox" aria-checked="true">done</li><li role="checkbox" aria-checked="false">todo</li></ul>',
        label: 'Saved',
        onChange,
      });
      await userEvent.click(page.getByRole('textbox', { name: 'Saved' }));
      await userEvent.keyboard('!');

      await vi.waitFor(() => {
        const items = [...latest(onChange).container.querySelectorAll('li[role="checkbox"]')];
        expect(items.map(item => item.getAttribute('aria-checked'))).toEqual(['true', 'false']);
      });
    });

    it('starts a checklist from the toolbar', async () => {
      const { onChange, textbox } = setup();

      await userEvent.click(textbox);
      await userEvent.click(page.getByRole('button', { name: 'Checklist' }));
      await userEvent.click(textbox);
      await userEvent.keyboard('ship it');

      await vi.waitFor(() =>
        expect(latest(onChange).container.querySelector('li[role="checkbox"]')?.textContent).toBe('ship it'),
      );
    });
  });
});
