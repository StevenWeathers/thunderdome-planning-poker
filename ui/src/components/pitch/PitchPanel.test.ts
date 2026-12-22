import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import PitchPanel from './PitchPanel.svelte';
import type { ItemPitch } from '../../types/workitem';

const pitch: ItemPitch = {
  solution: '<p>Saved cards</p>',
  rabbitHoles: '',
  noGos: '',
  appetite: 'big',
  state: 'shaping',
};

const open = (values: Partial<ItemPitch> = {}, on = true) => {
  const onSave = vi.fn(() => Promise.resolve(true));
  render(PitchPanel, {
    pitch: { ...pitch, ...values },
    on,
    people: [],
    projectPrefix: '/api/projects/p1',
    onSave,
    onDirty: vi.fn(),
    xfetch: vi.fn() as any,
    notifications: {} as any,
  });

  return onSave;
};

describe('PitchPanel', () => {
  it('marks a pitch being shaped ready, and changes its appetite', async () => {
    const onSave = open();

    await expect.element(page.getByTestId('pitch-state')).toHaveTextContent('Shaping');
    await page.getByTestId('pitch-ready').click();
    expect(onSave).toHaveBeenLastCalledWith({ state: 'ready' });

    await page.getByLabelText('Appetite').selectOptions('small');
    expect(onSave).toHaveBeenLastCalledWith({ appetite: 'small' });
  });

  it('sends one that was not bet back to shaping', async () => {
    const onSave = open({ state: 'notBet' });

    await page.getByTestId('pitch-shaping').click();

    expect(onSave).toHaveBeenCalledWith({ state: 'shaping' });
  });

  it('offers no change of state to one that is bet', async () => {
    open({ state: 'bet' });

    await expect.element(page.getByTestId('pitch-state')).toHaveTextContent('Bet');
    expect(page.getByTestId('pitch-ready').query()).toBeNull();
    expect(page.getByTestId('pitch-shaping').query()).toBeNull();
  });

  it('shows only the text there is, read only, with pitches off', async () => {
    open({}, false);

    await expect.element(page.getByTestId('item-solution')).toHaveTextContent('Saved cards');
    expect(page.getByTestId('pitch-state').query()).toBeNull();
    expect(page.getByTestId('item-solution-edit').query()).toBeNull();
    expect(page.getByText('Rabbit holes').query()).toBeNull();
  });
});
