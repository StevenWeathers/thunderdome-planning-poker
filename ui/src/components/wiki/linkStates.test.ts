import { describe, expect, it } from 'vitest';
import { linkTargetOf, showLinkStates } from './linkStates';

const id = '11111111-1111-4111-8111-111111111111';
const item = '22222222-2222-4222-8222-222222222222';
const text = { deleted: 'Deleted', restricted: 'No access' };

describe('linkTargetOf', () => {
  it.each([
    [`/team/t/wiki/${id}`, { kind: 'page', id }],
    [`/thunderdome/retro/${id}?x=1`, { kind: 'retro', id }],
    [`/storyboard/${id}#top`, { kind: 'storyboard', id }],
    [`/game/${id}`, { kind: 'game', id }],
    [`/battle/${id}`, { kind: 'game', id }],
    [`/projects/${id}/items/${item}`, { kind: 'item', id: item }],
  ])('reads %s', (address, expected) => {
    expect(linkTargetOf(address)).toEqual(expected);
  });

  it('reads nothing of other addresses', () => {
    expect(linkTargetOf('https://example.com/wiki')).toBeNull();
    expect(linkTargetOf(`/retro/${id}0`)).toBeNull();
  });
});

describe('showLinkStates', () => {
  it('leaves links that open, with the title as a hint, and stops those that do not', () => {
    const root = document.createElement('div');
    root.innerHTML = `<a href="/retro/${id}">One</a><a href="/game/${id}">Two</a><a href="/storyboard/${id}">Three</a><a href="https://x.dev">Four</a>`;

    showLinkStates(
      root,
      [
        { kind: 'retro', id, text: 'One', state: 'ok', title: 'Sprint retro' },
        { kind: 'game', id, text: 'Two', state: 'deleted', title: '' },
        { kind: 'storyboard', id, text: 'Three', state: 'restricted', title: '' },
      ],
      text,
    );

    const anchors = root.querySelectorAll('a');
    expect(anchors).toHaveLength(2);
    expect(anchors[0].title).toBe('Sprint retro');
    expect(anchors[1].textContent).toBe('Four');
    expect(root.querySelector('[data-link-state="deleted"]')?.getAttribute('title')).toBe('Deleted');
    expect(root.querySelector('[data-link-state="restricted"]')?.getAttribute('title')).toBe('No access');
    expect(root.textContent).toBe('OneTwoThreeFour');
  });
});
