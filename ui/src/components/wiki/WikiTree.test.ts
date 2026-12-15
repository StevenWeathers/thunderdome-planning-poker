import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiTree from './WikiTree.svelte';

import type { WikiPageSummary } from '../../types/wiki';

const row = (id: string, parentId: string | null, position: number): WikiPageSummary => ({
  id,
  parentId,
  title: id.toUpperCase(),
  position,
  icon: '',
});

// A, B (with B1, B2), C
const pages = [row('a', null, 0), row('b', null, 1), row('b1', 'b', 0), row('b2', 'b', 1), row('c', null, 2)];

function setup(props: Record<string, unknown> = {}) {
  const onMove = vi.fn(() => Promise.resolve(true));
  render(WikiTree, { pages, basePath: '/wiki', selected: 'a', canMove: true, onMove, ...props } as any);

  return { onMove };
}

const rowOf = (title: string) => page.getByRole('link', { name: title, exact: true });

describe('WikiTree', () => {
  it('lists the pages of the tree as links', async () => {
    setup();

    await expect.element(rowOf('B1')).toHaveAttribute('href', '/wiki/b1');
    await expect.element(rowOf('A')).toHaveAttribute('aria-current', 'page');
  });

  it('lets pages be dragged only by those who can move them', async () => {
    setup({ canMove: false });

    await expect.element(rowOf('A')).not.toHaveAttribute('draggable');
    await expect.element(rowOf('A')).not.toHaveAttribute('aria-keyshortcuts');
  });

  it('puts a page dropped on another under it', async () => {
    const { onMove } = setup();

    await userEvent.dragAndDrop(rowOf('A'), rowOf('C'));

    expect(onMove).toHaveBeenCalledWith('a', { parentId: 'c', position: 0 });
  });

  it('puts a page dropped on the edge of another beside it', async () => {
    const { onMove } = setup();

    const target = rowOf('C').element().getBoundingClientRect();
    await userEvent.dragAndDrop(rowOf('A'), rowOf('C'), {
      targetPosition: { x: target.width / 2, y: 2 },
    });

    expect(onMove).toHaveBeenCalledWith('a', { parentId: null, position: 1 });
  });

  it('does not drop a page under one of its own subpages', async () => {
    const { onMove } = setup();

    await userEvent.dragAndDrop(rowOf('B'), rowOf('B1'));

    expect(onMove).not.toHaveBeenCalled();
  });

  it('moves a page with Alt and Shift and the arrow keys, and says where it went', async () => {
    const { onMove } = setup();

    rowOf('B').element().focus();
    await userEvent.keyboard('{Alt>}{Shift>}{ArrowDown}{/Shift}{/Alt}');

    expect(onMove).toHaveBeenCalledWith('b', { parentId: null, position: 2 });
    await expect
      .element(page.getByTestId('wiki-tree-announcement'))
      .toHaveTextContent('Moved B to position 3 of 3 at the top level.');
  });

  it('names the page it went under', async () => {
    const { onMove } = setup();

    rowOf('B').element().focus();
    await userEvent.keyboard('{Alt>}{Shift>}{ArrowRight}{/Shift}{/Alt}');

    expect(onMove).toHaveBeenCalledWith('b', { parentId: 'a', position: 0 });
    await expect
      .element(page.getByTestId('wiki-tree-announcement'))
      .toHaveTextContent('Moved B to position 1 of 1, under A.');
  });

  it('says nothing of a move that was refused', async () => {
    setup({ onMove: vi.fn(() => Promise.resolve(false)) });

    rowOf('B').element().focus();
    await userEvent.keyboard('{Alt>}{Shift>}{ArrowUp}{/Shift}{/Alt}');

    await expect.element(page.getByTestId('wiki-tree-announcement')).toHaveTextContent('');
  });

  it('leaves the keys alone for those who cannot move pages', async () => {
    const { onMove } = setup({ canMove: false });

    rowOf('B').element().focus();
    await userEvent.keyboard('{Alt>}{Shift>}{ArrowUp}{/Shift}{/Alt}');

    expect(onMove).not.toHaveBeenCalled();
  });
});

describe('WikiTree restricted pages', () => {
  it('marks the pages that only some can read or change', async () => {
    render(WikiTree, {
      pages: [{ ...row('a', null, 0), restricted: true }, row('b', null, 1)],
      basePath: '/wiki',
    } as any);

    await expect
      .element(page.getByRole('link', { name: 'A', exact: false }).getByLabelText('Restricted'))
      .toBeVisible();
    expect(rowOf('B').element().querySelector('svg')).toBeNull();
  });
});
