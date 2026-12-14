import { render } from 'vitest-browser-svelte';
import { describe, expect, it } from 'vitest';
import Modal from '../global/Modal.svelte';
import { reachable } from './shortcuts';

describe('stacked dialogs', () => {
  it('puts the one opened last on top, though it sits earlier in the page', () => {
    // where the header's dialogs sit, ahead of the item's
    const header = document.body.appendChild(document.createElement('div'));
    const host = document.body.appendChild(document.createElement('div'));

    render(Modal, { target: host, props: { ariaLabel: 'Item' } });
    render(Modal, { target: header, props: { ariaLabel: 'Help' } });

    const help = header.querySelector('[role="dialog"]')!;
    const box = help.getBoundingClientRect();
    expect(help.contains(document.elementFromPoint(box.x + box.width / 2, box.y + 4))).toBe(true);
    // and the item's keys rest while it is there
    expect(reachable(() => host.querySelector<HTMLElement>('[role="dialog"]')!)).toBe(false);
    expect(reachable(() => help as HTMLElement)).toBe(true);
  });
});
