import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import RiskPicker from './RiskPicker.svelte';

const risk = (id: string, title: string) => ({ id, title, likelihood: 4, impact: 3, score: 12, band: 'medium' });
const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };

const show = (canAdd: boolean) => {
  const xfetch = vi.fn((url: string) => {
    let data: unknown = [];
    if (url === '/api/teams/t1/risks?state=open') {
      data = { risks: [risk('r1', 'Vendor slips')], canAdd };
    }
    if (url === '/api/teams/t1/risks') {
      data = risk('r2', 'Data is lost');
    }

    return Promise.resolve({ json: () => Promise.resolve({ data }) });
  });
  const onChange = vi.fn();
  const onOuterSubmit = vi.fn();
  const { container } = render(RiskPicker, {
    xfetch: xfetch as never,
    notifications,
    apiPrefix: '/api/teams/t1',
    onChange,
  });
  container.addEventListener('submit', onOuterSubmit);

  return { onChange, onOuterSubmit };
};

describe('RiskPicker', () => {
  it('tells that nothing is picked as it opens, so nothing unchecked is sent', async () => {
    const { onChange } = show(false);

    await expect.element(page.getByRole('checkbox', { name: /Vendor slips/ })).not.toBeChecked();
    expect(onChange).toHaveBeenCalledWith([]);
  });

  it('tells of the open risks picked', async () => {
    const { onChange } = show(false);

    await page.getByRole('checkbox', { name: /Vendor slips/ }).click();

    expect(onChange).toHaveBeenLastCalledWith(['r1']);
    expect(page.getByRole('button', { name: 'Add risk' }).query()).toBeNull();
  });

  it('adds a risk and picks it, without submitting the form around it', async () => {
    const { onChange, onOuterSubmit } = show(true);

    await page.getByRole('button', { name: 'Add risk' }).click();
    await page.getByLabelText('Title').fill('Data is lost');
    await page.getByTestId('risk-save').click();

    await expect.element(page.getByRole('checkbox', { name: /Data is lost/ })).toBeChecked();
    expect(onChange).toHaveBeenLastCalledWith(['r2']);
    expect(onOuterSubmit).not.toHaveBeenCalled();
  });
});
