import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import ProjectIntakeForm from './ProjectIntakeForm.svelte';

const json = (data: unknown, meta: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data, meta }) });

const form = {
  id: 't1',
  projectId: 'p1',
  name: 'Report a bug',
  typeId: 'bug',
  priorityId: '',
  titlePrefix: 'Bug: ',
  description: '',
  labels: [],
  storyPoints: '',
  subItems: [],
  isForm: true,
  formIntro: 'Tell us what broke',
  formFields: ['priority', 'storyPoints'],
  createdAt: '',
  updatedAt: '',
};

const priorities = [
  { id: 'high', name: 'High', key: 'high', hidden: false, isGlobal: false },
  { id: 'old', name: 'Old', key: 'old', hidden: true, isGlobal: false },
];

const projectFields = [
  { id: 'f-customer', name: 'Customer', type: 'text', options: [], sortOrder: 0, createdAt: '' },
  { id: 'f-internal', name: 'Internal', type: 'text', options: [], sortOrder: 1, createdAt: '' },
];

function setup(options: { templates?: object[]; paid?: boolean; failWith?: { status: number; error: string } } = {}) {
  user.create({ id: 'u1', name: 'Viewer', rank: 'REGISTERED' } as any);
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    if (init?.method === 'POST') {
      if (options.failWith) {
        return Promise.reject([
          new Error(),
          { status: options.failWith.status, json: () => Promise.resolve({ error: options.failWith!.error }) },
        ]);
      }
      return json({ id: 'i1', itemKey: 'APP-7' });
    }
    if (url === '/api/projects/p1') {
      return json({ id: 'p1', name: 'Mobile' }, { role: 'VIEWER', paid: options.paid ?? true });
    }
    if (url === '/api/projects/p1/item-templates') return json(options.templates ?? [form]);
    if (url === '/api/projects/p1/custom-fields') return json(projectFields);
    if (url === '/api/projects/p1/item-options') return json({ types: [], statuses: [], priorities });
    return json(null);
  });
  const notifications = { danger: vi.fn(), success: vi.fn() } as any;
  render(ProjectIntakeForm, {
    xfetch: xfetch as any,
    router: { route: vi.fn() },
    notifications,
    projectId: 'p1',
    templateId: 't1',
  });

  return { xfetch, notifications };
}

describe('ProjectIntakeForm', () => {
  it('asks for the title and what the form says, and nothing else', async () => {
    setup();

    await expect.element(page.getByTestId('item-form-intro')).toHaveTextContent('Tell us what broke');
    await expect.element(page.getByTestId('item-form-title')).toBeVisible();
    await expect.element(page.getByTestId('item-form-priority')).toBeVisible();
    await expect.element(page.getByTestId('item-form-points')).toBeVisible();
    expect(page.getByLabelText('Labels').query()).toBeNull();
    expect(page.getByLabelText('Description').query()).toBeNull();
    // a hidden priority isn't offered
    expect(page.getByRole('option', { name: 'Old' }).query()).toBeNull();
  });

  it('sends only what the form asks for, then offers the new work item', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByTestId('item-form-submit')).toBeDisabled();
    await page.getByTestId('item-form-title').fill('  Crash on start ');
    await page.getByTestId('item-form-points').fill('3');
    await page.getByTestId('item-form-submit').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-forms/t1', {
        method: 'POST',
        body: { title: 'Crash on start', priorityId: '', storyPoints: '3' },
      }),
    );
    await expect.element(page.getByTestId('item-form-sent')).toHaveTextContent('Thank you, it was added as APP-7.');
    await expect.element(page.getByTestId('item-form-view')).toHaveAttribute('href', '/projects/p1/items/i1');

    await page.getByTestId('item-form-another').click();
    await expect.element(page.getByTestId('item-form-title')).toHaveValue('');
  });

  it('asks whether it is tech debt when the form says so', async () => {
    const { xfetch } = setup({ templates: [{ ...form, formFields: ['techDebt'] }] });

    await page.getByTestId('item-form-title').fill('Replace the parser');
    await page.getByTestId('item-form-tech-debt').click();
    await page.getByTestId('item-form-submit').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-forms/t1', {
        method: 'POST',
        body: { title: 'Replace the parser', techDebt: true },
      }),
    );
  });

  it('asks for the custom fields the form names, and sends what was given for them', async () => {
    const { xfetch } = setup({ templates: [{ ...form, formFields: ['priority', 'cf.f-customer'] }] });

    await page.getByTestId('item-form-title').fill('Crash');
    await page.getByLabelText('Customer').fill('Acme');
    // a field the form doesn't name isn't asked for
    expect(page.getByLabelText('Internal').query()).toBeNull();
    await page.getByTestId('item-form-submit').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/item-forms/t1', {
        method: 'POST',
        body: { title: 'Crash', priorityId: '', customFields: { 'f-customer': 'Acme' } },
      }),
    );
  });

  it('says so when too many forms were sent', async () => {
    const { notifications } = setup({ failWith: { status: 429, error: 'ITEM_FORM_RATE_LIMITED' } });

    await page.getByTestId('item-form-title').fill('Again');
    await page.getByTestId('item-form-submit').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'You have sent a lot of forms to this project. Try again in a while.',
      ),
    );
    // what was typed is kept
    await expect.element(page.getByTestId('item-form-title')).toHaveValue('Again');
  });

  it('says a template that is not a form is not available', async () => {
    setup({ templates: [{ ...form, isForm: false }] });

    await expect.element(page.getByTestId('item-form-unavailable')).toBeVisible();
    expect(page.getByTestId('item-form').query()).toBeNull();
  });

  it('asks a project without a subscription to subscribe', async () => {
    setup({ paid: false });

    await expect.element(page.getByText('Intake forms are for subscribed projects.')).toBeVisible();
    expect(page.getByTestId('item-form').query()).toBeNull();
  });
});
