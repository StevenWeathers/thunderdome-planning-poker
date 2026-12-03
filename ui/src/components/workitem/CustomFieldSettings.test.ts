import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import CustomFieldSettings from './CustomFieldSettings.svelte';
import type { CustomField } from '../../types/workitem';

const fields: CustomField[] = [
  { id: 'f1', name: 'Customer', type: 'text', options: [], sortOrder: 10 },
  { id: 'f2', name: 'Risk', type: 'select', options: ['Low', 'High'], sortOrder: 20 },
];

function setup(isEntityAdmin: boolean, failure?: string) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (failure && config?.method) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: failure }) }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data: fields }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(CustomFieldSettings, { xfetch, notifications, isEntityAdmin, apiPrefix: '/api/organizations/o1' });

  return { xfetch, notifications };
}

describe('CustomFieldSettings', () => {
  it('lists the fields with their types and choices, to those who may not change them too', async () => {
    const { xfetch } = setup(false);

    await expect.element(page.getByText('Customer', { exact: true })).toBeVisible();
    await expect.element(page.getByText('Low, High')).toBeVisible();
    await expect.element(page.getByRole('cell', { name: 'Choice list' })).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/custom-fields');
    expect(page.getByTestId('custom-field-create').query()).toBeNull();
    expect(page.getByTestId('custom-field-edit').query()).toBeNull();
  });

  it('adds a choice list, one choice to a line', async () => {
    const { xfetch, notifications } = setup(true);
    await expect.element(page.getByText('Customer', { exact: true })).toBeVisible();

    await userEvent.click(page.getByTestId('custom-field-create'));
    const dialog = page.getByRole('dialog');
    await userEvent.fill(dialog.getByLabelText('Name'), 'Impact');
    await userEvent.selectOptions(dialog.getByLabelText('Type'), 'select');
    await userEvent.fill(dialog.getByLabelText('Choices'), 'Small\n Large \n\n');
    await userEvent.click(page.getByTestId('custom-field-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/custom-fields', {
      method: 'POST',
      body: { name: 'Impact', type: 'select', options: ['Small', 'Large'], sortOrder: 30 },
    });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Custom field saved.'));
  });

  it("keeps a field's type when editing it", async () => {
    const { xfetch } = setup(true);
    await expect.element(page.getByText('Customer', { exact: true })).toBeVisible();

    await userEvent.click(page.getByTestId('custom-field-edit').first());
    const dialog = page.getByRole('dialog');
    await expect.element(dialog.getByLabelText('Type')).toBeDisabled();
    await userEvent.fill(dialog.getByLabelText('Name'), 'Client');
    await userEvent.click(page.getByTestId('custom-field-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/custom-fields/f1', {
      method: 'PUT',
      body: { name: 'Client', type: 'text', options: [], sortOrder: 10 },
    });
  });

  it('says when the name is taken', async () => {
    const { notifications } = setup(true, 'CUSTOM_FIELD_EXISTS');
    await expect.element(page.getByText('Customer', { exact: true })).toBeVisible();

    await userEvent.click(page.getByTestId('custom-field-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Name'), 'Customer');
    await userEvent.click(page.getByTestId('custom-field-save'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('A custom field with that name already exists.'),
    );
  });

  it('removes a field once confirmed', async () => {
    const { xfetch } = setup(true);
    await expect.element(page.getByText('Customer', { exact: true })).toBeVisible();

    await userEvent.click(page.getByTestId('custom-field-delete').first());
    await userEvent.click(page.getByRole('button', { name: 'Remove' }));

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/custom-fields/f1', { method: 'DELETE' });
  });
});
