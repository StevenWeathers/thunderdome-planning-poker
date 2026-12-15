import { render } from 'vitest-browser-svelte';
import { describe, expect, it, vi } from 'vitest';
import RichText from './RichText.svelte';

describe('RichText diagrams and equations', () => {
  it('draws a block of mermaid as a diagram', async () => {
    const { container } = await render(RichText, {
      html: '<pre data-language="mermaid">flowchart LR\nA[Start] --&gt; B[Done]</pre>',
    });

    await vi.waitFor(() => expect(container.querySelector('[data-drawn="diagram"] svg')).not.toBeNull(), {
      timeout: 15000,
    });
    expect(container.querySelector('[data-drawn="diagram"]')?.getAttribute('aria-label')).toBe('Diagram');
    expect(container.textContent).toContain('Start');
    expect(container.querySelector('pre')).toBeNull();
  });

  it('shows an error where a diagram cannot be drawn, with its source', async () => {
    const { container } = await render(RichText, {
      html: '<pre data-language="mermaid">not a diagram at all</pre>',
    });

    await vi.waitFor(() => expect(container.querySelector('[data-drawn="error"]')).not.toBeNull(), {
      timeout: 15000,
    });
    expect(container.querySelector('[data-drawn="error"]')?.textContent).toContain('Can’t be drawn');
    expect(container.querySelector('[data-drawn="error"] pre')?.textContent).toBe('not a diagram at all');
  });

  it('keeps script in a diagram from running or being drawn', async () => {
    (window as unknown as Record<string, unknown>).drawnRan = false;
    const { container } = await render(RichText, {
      html:
        '<pre data-language="mermaid">flowchart LR\nA["&lt;img src=x onerror=window.drawnRan=true&gt;"] --&gt; B\n' +
        'click A call alert(1)\nclick B "javascript:alert(1)"</pre>',
    });

    await vi.waitFor(() => expect(container.querySelector('[data-drawn]')).not.toBeNull(), { timeout: 15000 });
    await new Promise(resolve => setTimeout(resolve, 300));
    expect((window as unknown as Record<string, unknown>).drawnRan).toBe(false);
    expect(container.querySelector('img[onerror], script, a[href^="javascript:"]')).toBeNull();
  });

  it('draws a block of math as an equation', async () => {
    const { container } = await render(RichText, { html: '<pre data-language="math">x = \\frac{a}{b}</pre>' });

    await vi.waitFor(() => expect(container.querySelector('[data-drawn="equation"] .katex-display')).not.toBeNull());
    expect(container.querySelector('pre')).toBeNull();
  });

  it('draws an equation between dollar signs, leaving prices and code alone', async () => {
    const { container } = await render(RichText, {
      html: '<p>It is $x^2 + y_1$ here, costs $5 and $6, and <code>$a$</code></p><pre>$b$</pre>',
    });

    await vi.waitFor(() => expect(container.querySelectorAll('p [data-drawn="equation"] .katex').length).toBe(1));
    expect(container.querySelector('p')?.textContent).toContain('costs $5 and $6');
    expect(container.querySelector('code')?.textContent).toBe('$a$');
    expect(container.querySelector('pre')?.textContent).toBe('$b$');
  });

  it('says why an equation cannot be drawn, and keeps what was written', async () => {
    const { container } = await render(RichText, {
      html: '<pre data-language="math">\\frac{</pre><p>$\\undefinedmacro$</p>',
    });

    await vi.waitFor(() => expect(container.querySelector('div[data-drawn="error"]')).not.toBeNull());
    await vi.waitFor(() => expect(container.querySelector('p .drawn-error')?.textContent).toBe('$\\undefinedmacro$'));
  });

  it('does not run what an equation links or styles', async () => {
    const { container } = await render(RichText, {
      html: '<p>$\\href{javascript:alert(1)}{click}$ and $\\htmlClass{x}{y}$</p>',
    });

    await vi.waitFor(() => expect(container.querySelectorAll('[data-drawn="equation"] .katex').length).toBe(2));
    // KaTeX writes what it won't do as plain text, so there is no link or class to follow
    expect(container.querySelector('a, .x, [href]')).toBeNull();
  });

  it('leaves text with nothing to draw alone', async () => {
    const { container } = await render(RichText, { html: '<p>Plain words and a <b>bold</b> one</p>' });

    expect(container.innerHTML).toContain('Plain words and a <b>bold</b> one');
    expect(container.querySelector('[data-drawn]')).toBeNull();
  });
});
