import { flushSync, mount, unmount } from 'svelte';
import { render } from 'vitest-browser-svelte';
import { describe, expect, it, vi } from 'vitest';
import RichText from './RichText.svelte';

describe('RichText', () => {
  it('colors the code that names its language, keeping its text', async () => {
    const { container, rerender } = await render(RichText, {
      html: '<pre data-language="go">func a()\nreturn "&lt;b&gt;"</pre><pre>const plain = 1</pre>',
    });
    const blocks = () => container.querySelectorAll('pre');

    await vi.waitFor(() => expect(blocks()[0].querySelector('.token.keyword')?.textContent).toBe('func'));
    expect(blocks()[0].textContent).toBe('func a()\nreturn "<b>"');
    // what is written as code stays text
    expect(blocks()[0].querySelector('b')).toBeNull();
    expect(blocks()[1].querySelector('.token')).toBeNull();

    await rerender({ html: '<pre data-language="js">const b = 2</pre>' });
    await vi.waitFor(() => expect(container.querySelector('.token.keyword')?.textContent).toBe('const'));
  });

  it('leaves a language it does not know as it was', async () => {
    const { container } = await render(RichText, { html: '<pre data-language="cobol">MOVE A TO B</pre>' });

    await import('../forms/codeHighlight');
    expect(container.querySelector('pre')?.innerHTML).toBe('MOVE A TO B');
  });

  it('can be removed before the highlighter has arrived', async () => {
    const view = mount(RichText, { target: document.body, props: { html: '<pre data-language="go">func a()</pre>' } });
    flushSync();
    unmount(view);

    // an error thrown once it arrives fails the run
    await import('../forms/codeHighlight');
    await new Promise(resolve => setTimeout(resolve));
  });
});
