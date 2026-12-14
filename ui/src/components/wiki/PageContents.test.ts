import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import PageContents from './PageContents.svelte';

function setup(html: string) {
  const root = document.createElement('div');
  root.innerHTML = html;
  document.body.append(root);
  render(PageContents, { root, html });

  return { root, contents: page.getByRole('navigation', { name: 'On this page' }) };
}

describe('the contents of a wiki page', () => {
  it('lists the headings, indented from the biggest used, and goes to one', async () => {
    const { root, contents } = setup('<h2>Setup</h2><p>a</p><h3>Keys</h3><h2> </h2><h2>Release</h2>');

    const names = () =>
      contents
        .getByRole('button')
        .elements()
        .map(button => [button.textContent!.trim(), button.parentElement!.style.paddingInlineStart]);
    await vi.waitFor(() =>
      expect(names()).toEqual([
        ['Setup', '0rem'],
        ['Keys', '1rem'],
        ['Release', '0rem'],
      ]),
    );

    const release = root.querySelectorAll('h2')[2];
    const scrolled = vi.spyOn(release, 'scrollIntoView');
    await contents.getByRole('button', { name: 'Release' }).click();

    expect(scrolled).toHaveBeenCalled();
    expect(document.activeElement).toBe(release);
    root.remove();
  });

  it('is left out of a short page', async () => {
    const { root, contents } = setup('<h2>One</h2><h2>Two</h2>');

    await new Promise(done => setTimeout(done, 50));
    expect(contents.query()).toBeNull();
    root.remove();
  });
});
