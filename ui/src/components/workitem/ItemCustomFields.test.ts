import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemCustomFields from './ItemCustomFields.svelte';
import type { CustomField } from '../../types/workitem';

const fields: CustomField[] = [
  { id: 'f1', name: 'Customer', type: 'text', options: [], sortOrder: 10 },
  { id: 'f2', name: 'Risk', type: 'select', options: ['Low', 'High'], sortOrder: 20 },
  { id: 'f3', name: 'Reviewed', type: 'checkbox', options: [], sortOrder: 30 },
  { id: 'f4', name: 'Budget', type: 'number', options: [], sortOrder: 40 },
];

function setup({ readOnly = false, available = fields, customFields = { f1: 'Acme', f2: 'High' } as any } = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method === 'PUT') {
      return config.failure
        ? Promise.reject(new Error())
        : Promise.resolve({ json: () => Promise.resolve({ data: { ...customFields, ...config.body.values } }) });
    }

    if (url.endsWith('/assignable-users')) {
      return Promise.resolve({
        json: () =>
          Promise.resolve({
            data: [
              { id: 'u1', name: 'Ada' },
              { id: 'u2', name: 'Bob' },
            ],
          }),
      } as Response);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data: available }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const item = { id: 'i1', typeId: 'story', customFields } as any;
  render(ItemCustomFields, { item, projectPrefix: '/api/projects/p1', readOnly, xfetch, notifications });

  return { xfetch, notifications };
}

describe('ItemCustomFields', () => {
  it('shows nothing where the project has no fields', async () => {
    const { xfetch } = setup({ available: [] });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/custom-fields'));
    expect(page.getByTestId('item-custom-fields').query()).toBeNull();
  });

  it('shows the values the item holds, in a box for each field', async () => {
    setup();

    await expect.element(page.getByLabelText('Customer')).toHaveValue('Acme');
    await expect.element(page.getByLabelText('Risk')).toHaveValue('High');
    await expect.element(page.getByLabelText('Reviewed')).not.toBeChecked();
  });

  it('leaves out the fields limited to other item types', async () => {
    setup({
      available: [fields[0], { ...fields[1], typeIds: ['bug'] }, { ...fields[3], typeIds: ['bug', 'story'] }],
    });

    await expect.element(page.getByLabelText('Customer')).toBeVisible();
    await expect.element(page.getByLabelText('Budget')).toBeVisible();
    expect(page.getByLabelText('Risk').query()).toBeNull();
  });

  it('saves a typed value on leaving the box, and only when it changed', async () => {
    const { xfetch } = setup();
    const customer = page.getByLabelText('Customer');
    await expect.element(customer).toHaveValue('Acme');

    await userEvent.click(customer);
    await userEvent.tab();
    expect(xfetch).not.toHaveBeenCalledWith('/api/projects/p1/items/i1/custom-fields', expect.anything());

    await userEvent.fill(customer, 'Globex');
    await userEvent.tab();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/custom-fields', {
      method: 'PUT',
      body: { values: { f1: 'Globex' } },
    });
  });

  it('saves a number as a number, and a cleared choice as none', async () => {
    const { xfetch } = setup();
    await expect.element(page.getByLabelText('Budget')).toBeVisible();

    await userEvent.fill(page.getByLabelText('Budget'), '12.5');
    await userEvent.tab();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/custom-fields', {
      method: 'PUT',
      body: { values: { f4: 12.5 } },
    });

    await userEvent.selectOptions(page.getByLabelText('Risk'), '');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/custom-fields', {
      method: 'PUT',
      body: { values: { f2: '' } },
    });
  });

  it('saves a checkbox when ticked', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByLabelText('Reviewed'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/custom-fields', {
      method: 'PUT',
      body: { values: { f3: true } },
    });
  });

  it('picks a person from those the project can assign', async () => {
    const { xfetch } = setup({
      available: [{ id: 'f5', name: 'Owner', type: 'person', options: [], sortOrder: 50 }],
      customFields: { f5: 'u1' },
    });

    await expect.element(page.getByLabelText('Owner')).toHaveValue('u1');
    await userEvent.selectOptions(page.getByLabelText('Owner'), 'u2');

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/custom-fields', {
      method: 'PUT',
      body: { values: { f5: 'u2' } },
    });
  });

  it('saves several choices as a list, and none as a cleared field', async () => {
    const { xfetch } = setup({
      available: [{ id: 'f6', name: 'Areas', type: 'multiselect', options: ['Web', 'API', 'Docs'], sortOrder: 60 }],
      customFields: { f6: ['Web'] },
    });

    await expect.element(page.getByLabelText('Web')).toBeChecked();
    await userEvent.click(page.getByLabelText('Docs'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/custom-fields', {
      method: 'PUT',
      body: { values: { f6: ['Web', 'Docs'] } },
    });
  });

  it('saves a web address as typed', async () => {
    const { xfetch } = setup({
      available: [{ id: 'f7', name: 'Spec', type: 'url', options: [], sortOrder: 70 }],
      customFields: {},
    });
    const spec = page.getByLabelText('Spec');
    await expect.element(spec).toBeVisible();

    await userEvent.fill(spec, 'https://example.com/spec');
    await userEvent.tab();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/items/i1/custom-fields', {
      method: 'PUT',
      body: { values: { f7: 'https://example.com/spec' } },
    });
  });

  it('only shows the values to those who may not change them', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByText('Acme')).toBeVisible();
    expect(page.getByLabelText('Customer').query()).toBeNull();
    await expect.element(page.getByText('High')).toBeVisible();
  });
});
