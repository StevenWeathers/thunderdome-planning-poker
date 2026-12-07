import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import LabelInput from './LabelInput.svelte';
import { projectLabelColors, projectLabelNames } from './labelColors';

function setup({ labels = [] as string[], suggestions = [] as string[] } = {}) {
  const onChange = vi.fn();
  render(LabelInput, { id: 'labels', labels, suggestions, onChange });

  return { onChange, input: page.getByRole('combobox') };
}

describe('LabelInput', () => {
  beforeEach(() => {
    projectLabelNames.set(['Service Desk', 'Tech Debt']);
    projectLabelColors.set({ 'service desk': 'blue', 'tech debt': 'red' });
  });

  it('lists the managed labels that match what is typed', async () => {
    const { input } = setup({ suggestions: ['tech debt', 'ui'] });
    await input.fill('tech');

    await expect.element(page.getByRole('option', { name: 'Tech Debt' })).toBeVisible();
    expect(page.getByRole('option', { name: 'Service Desk' }).query()).toBeNull();
    // the managed spelling wins over a used one
    expect(page.getByRole('option', { name: 'debt' }).elements()).toHaveLength(1);
  });

  it('offers to create a label that does not exist yet', async () => {
    const { input } = setup();
    await input.fill('brand new');

    await expect.element(page.getByRole('option', { name: 'Create new label “brand new”' })).toBeVisible();
  });

  it('does not offer to create a label that exists', async () => {
    const { input } = setup();
    await input.fill('service desk');

    await expect.element(page.getByRole('option', { name: 'Service Desk' })).toBeVisible();
    expect(page.getByText('Create new label').query()).toBeNull();
  });

  it('adds the managed label when it is chosen', async () => {
    const { input, onChange } = setup();
    await input.fill('serv');
    await page.getByRole('option', { name: 'Service Desk' }).click();

    expect(onChange).toHaveBeenCalledWith(['Service Desk']);
  });

  it('adds the highlighted label with the keyboard', async () => {
    const { input, onChange } = setup();
    await input.click();
    await userEvent.keyboard('{ArrowDown}{ArrowDown}{Enter}');

    expect(onChange).toHaveBeenCalledWith(['Tech Debt']);
  });

  it('adds a new label as typed', async () => {
    const { input, onChange } = setup();
    await input.fill('brand new');
    await userEvent.keyboard('{Enter}');

    expect(onChange).toHaveBeenCalledWith(['brand new']);
  });

  it('does not offer labels already on the item', async () => {
    const { input } = setup({ labels: ['Tech Debt'] });
    await input.click();

    await expect.element(page.getByRole('option', { name: 'Service Desk' })).toBeVisible();
    expect(page.getByRole('option', { name: 'Tech Debt' }).query()).toBeNull();
  });
});
