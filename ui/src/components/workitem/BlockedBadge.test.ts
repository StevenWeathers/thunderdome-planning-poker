import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import BlockedBadge from './BlockedBadge.svelte';

const blocker = (itemKey: string, title: string, restricted = false) =>
  ({ id: itemKey, itemKey, title, restricted }) as any;

describe('BlockedBadge', () => {
  it('only says blocked when the blocker is not known', async () => {
    render(BlockedBadge);

    await expect.element(page.getByTestId('item-blocked')).toHaveTextContent('Blocked');
  });

  it('names the upstream blocker', async () => {
    render(BlockedBadge, { by: [blocker('APP-4', 'Set up the database')] });

    const badge = page.getByTestId('item-blocked');
    await expect.element(badge).toHaveTextContent('Blocked by APP-4');
    await expect.element(badge).toHaveAttribute('title', 'APP-4 Set up the database');
  });

  it('names the first two and counts the rest', async () => {
    render(BlockedBadge, { by: [blocker('APP-1', 'a'), blocker('APP-2', 'b'), blocker('APP-3', 'c')] });

    await expect.element(page.getByTestId('item-blocked')).toHaveTextContent('Blocked by APP-1, APP-2 +1');
  });

  it('gives only the key of a blocker the viewer can not open', async () => {
    render(BlockedBadge, { by: [blocker('SEC-9', '', true)] });

    const badge = page.getByTestId('item-blocked');
    await expect.element(badge).toHaveTextContent('Blocked by SEC-9');
    await expect.element(badge).toHaveAttribute('title', 'SEC-9');
  });
});
