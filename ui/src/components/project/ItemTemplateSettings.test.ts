import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemTemplateSettings from './ItemTemplateSettings.svelte';

const base = '/api/projects/p1/item-templates';

const template = {
  id: 't1',
  projectId: 'p1',
  name: 'Bug report',
  typeId: '',
  priorityId: '',
  titlePrefix: 'Bug: ',
  description: '',
  labels: [],
  storyPoints: '',
  subItems: ['Reproduce'],
  checklist: ['Add a test'],
  isForm: false,
  formIntro: '',
  formFields: [],
  createdAt: '',
  updatedAt: '',
};

const lookup = { id: 'bug', name: 'Defect', key: 'bug', hidden: false, hierarchyLevel: 1, isGlobal: false };

const customField = { id: 'f1', name: 'Customer', type: 'text', options: [], sortOrder: 0, createdAt: '' };

function setup(options: { templates?: object[]; paid?: boolean; failWith?: string } = {}) {
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (options.failWith && init?.method) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: options.failWith }) }]);
    }
    if (url === base && !init?.method) {
      return reply(options.templates ?? []);
    }
    if (url.endsWith('/custom-fields')) {
      return reply([customField]);
    }
    if (url.endsWith('/item-options')) {
      return reply({ types: [lookup], priorities: [], statuses: [] });
    }

    return reply(template);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ItemTemplateSettings, { xfetch, notifications, projectId: 'p1', paid: options.paid ?? true });

  return { xfetch, notifications };
}

describe('ItemTemplateSettings', () => {
  it('says there are none and offers to add one', async () => {
    setup();

    await expect.element(page.getByText('This project has no item templates yet.')).toBeVisible();
    await expect.element(page.getByTestId('item-template-add')).toBeVisible();
  });

  it('adds a template with sub-items one to a line', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('item-template-add').click();
    await page.getByTestId('template-name').fill('  Bug report ');
    await page.getByTestId('template-prefix').fill('Bug: ');
    await userEvent.selectOptions(page.getByTestId('template-type'), 'bug');
    await page.getByTestId('template-sub-items').fill('Reproduce\nFix');
    await page.getByTestId('template-checklist').fill('Add a test\n\nUpdate the docs');
    await page.getByTestId('template-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        base,
        expect.objectContaining({
          method: 'POST',
          body: expect.objectContaining({
            name: 'Bug report',
            titlePrefix: 'Bug: ',
            typeId: 'bug',
            subItems: ['Reproduce', 'Fix'],
            checklist: ['Add a test', '', 'Update the docs'],
          }),
        }),
      ),
    );
    expect(notifications.success).toHaveBeenCalledWith('The template was saved');
  });

  it('keeps the form from saving without a name', async () => {
    setup();

    await page.getByTestId('item-template-add').click();
    await expect.element(page.getByTestId('template-save')).toBeDisabled();
  });

  it('tells when the name is taken', async () => {
    const { notifications } = setup({ failWith: 'ITEM_TEMPLATE_EXISTS' });

    await page.getByTestId('item-template-add').click();
    await page.getByTestId('template-name').fill('Bug report');
    await page.getByTestId('template-save').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('A template with that name exists'));
  });

  it('lists templates and changes one', async () => {
    const { xfetch } = setup({ templates: [template] });

    await expect.element(page.getByTestId('item-template-name')).toHaveTextContent('Bug report');
    await page.getByTestId('item-template-edit').click();
    await expect.element(page.getByTestId('template-name')).toHaveValue('Bug report');
    await expect.element(page.getByTestId('template-sub-items')).toHaveValue('Reproduce');
    await expect.element(page.getByTestId('template-checklist')).toHaveValue('Add a test');
    await page.getByTestId('template-name').fill('Defect report');
    await page.getByTestId('template-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        `${base}/t1`,
        expect.objectContaining({ method: 'PUT', body: expect.objectContaining({ name: 'Defect report' }) }),
      ),
    );
  });

  it('saves a template as an intake form with what it asks for', async () => {
    const { xfetch } = setup();

    await page.getByTestId('item-template-add').click();
    await page.getByTestId('template-name').fill('Report a bug');
    await page.getByTestId('template-is-form').click();
    // a form needs a type, which keeps it from being saved
    await expect.element(page.getByTestId('template-form-type-required')).toBeVisible();
    await expect.element(page.getByTestId('template-save')).toBeDisabled();
    await userEvent.selectOptions(page.getByTestId('template-type'), 'bug');
    await page.getByTestId('template-form-intro').fill('Tell us what broke');
    await page.getByTestId('template-field-storyPoints').click();
    await page.getByTestId('template-field-description').click();
    await page.getByTestId('template-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        base,
        expect.objectContaining({
          method: 'POST',
          body: expect.objectContaining({
            isForm: true,
            formIntro: 'Tell us what broke',
            formFields: expect.arrayContaining(['description', 'storyPoints']),
          }),
        }),
      ),
    );
  });

  it('presets custom fields, and lets a form ask for them', async () => {
    const { xfetch } = setup();

    await page.getByTestId('item-template-add').click();
    await page.getByTestId('template-name').fill('Customer work');
    await page.getByLabelText('Customer').fill('Acme');
    await userEvent.selectOptions(page.getByTestId('template-type'), 'bug');
    await page.getByTestId('template-is-form').click();
    await page.getByTestId('template-field-cf.f1').click();
    await page.getByTestId('template-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        base,
        expect.objectContaining({
          method: 'POST',
          body: expect.objectContaining({ customFields: { f1: 'Acme' }, formFields: ['cf.f1'] }),
        }),
      ),
    );
  });

  it('shows a form with a link to it', async () => {
    setup({ templates: [{ ...template, isForm: true, formFields: ['labels'] }] });

    await expect.element(page.getByTestId('item-template-form-badge')).toBeVisible();
    await expect
      .element(page.getByTestId('item-template-form-link'))
      .toHaveAttribute('href', expect.stringMatching(/\/projects\/p1\/forms\/t1$/));
  });

  it('deletes a template after it is confirmed', async () => {
    const { xfetch } = setup({ templates: [template] });

    await page.getByTestId('item-template-delete').click();
    expect(xfetch).not.toHaveBeenCalledWith(`${base}/t1`, { method: 'DELETE' });
    await page.getByRole('button', { name: 'Delete' }).last().click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/t1`, { method: 'DELETE' }));
  });

  it('asks a project without a subscription to subscribe, but lets it remove what it has', async () => {
    setup({ templates: [template], paid: false });

    await expect.element(page.getByText('Item templates are for subscribed projects.')).toBeVisible();
    await expect.element(page.getByTestId('item-template-delete')).toBeVisible();
    expect(page.getByTestId('item-template-add').query()).toBeNull();
    expect(page.getByTestId('item-template-edit').query()).toBeNull();
  });
});
