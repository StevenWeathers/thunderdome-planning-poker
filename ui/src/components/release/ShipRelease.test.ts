import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ShipRelease from './ShipRelease.svelte';

const release = { id: 'r1', name: '1.0', progress: { toDo: 0, inProgress: 0 } } as any;

describe('ShipRelease', () => {
  const show = (hasDraft: boolean, onShip = vi.fn()) => {
    render(ShipRelease, { release, targets: [], toggleClose: vi.fn(), onShip, hasDraft });
    return onShip;
  };

  it('offers to publish draft release notes, off until asked for', async () => {
    const onShip = show(true);

    await userEvent.click(page.getByRole('checkbox', { name: 'Publish release notes now' }));
    await userEvent.click(page.getByTestId('release-ship-confirm'));

    expect(onShip).toHaveBeenCalledWith('keep', '', true);
  });

  it('does not offer it without a draft that can be published', async () => {
    const onShip = show(false);

    await userEvent.click(page.getByTestId('release-ship-confirm'));

    expect(page.getByRole('checkbox').query()).toBeNull();
    expect(onShip).toHaveBeenCalledWith('keep', '', false);
  });
});
