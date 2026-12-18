import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import ContactFieldsForm from './ContactFieldsForm.svelte';
import MemberContactsForm from './MemberContactsForm.svelte';
import Directory from '../team/Directory.svelte';

const notifications = () => ({
  show: vi.fn(),
  success: vi.fn(),
  danger: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
  removeToast: vi.fn(),
});

const reply = (data: unknown) => Promise.resolve(new Response(JSON.stringify({ data })));

const field = {
  id: 'f1',
  name: 'Work email',
  type: 'email',
  visibility: 'members',
  memberEditable: false,
  value: 'ada@work.io',
  hidden: false,
  editable: false,
  updatedByName: 'Grace',
  updatedAt: '2026-01-02T00:00:00Z',
};
const mobile = { ...field, id: 'f2', name: 'Mobile', type: 'phone', value: '', memberEditable: true, editable: true };

describe('MemberContactsForm', () => {
  it('lets a member change and hide only what they may edit', async () => {
    const xfetch = vi.fn((_url: string, _options?: any) =>
      reply({ fields: [field, mobile], externalId: '', isAdmin: false }),
    );
    render(MemberContactsForm, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/organizations/o1',
      userId: 'u1',
      name: 'Ada',
      isSelf: true,
    });

    await expect.element(page.getByLabelText('Work email')).toBeDisabled();
    await expect.element(page.getByText('External ID')).not.toBeInTheDocument();
    await page.getByLabelText('Mobile').fill('555 0100');
    await page.getByLabelText('Hide from other members').click();
    await page.getByTestId('member-contacts-save').click();

    expect(xfetch).toHaveBeenLastCalledWith('/api/organizations/o1/users/u1/contacts', {
      method: 'PUT',
      body: { fields: [{ fieldId: 'f2', value: '555 0100', hidden: true }] },
    });
  });

  it('says what is wrong beside the field and tidies what is right', async () => {
    const xfetch = vi.fn((_url: string, _options?: any) => reply({ fields: [mobile], externalId: '', isAdmin: false }));
    render(MemberContactsForm, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/organizations/o1',
      userId: 'u1',
      name: 'Ada',
      isSelf: true,
    });

    await page.getByLabelText('Mobile').fill('555');
    await page.getByLabelText('Mobile').fill('call me');
    await page.getByTestId('member-contacts-save').click();
    await expect.element(page.getByRole('alert')).toHaveTextContent('phone number');
    expect(xfetch).toHaveBeenCalledTimes(1);

    await page.getByLabelText('Mobile').fill('+۹۸ ۲۱ ۱۲۳۴ ۵۶۷۸');
    await page.getByTestId('member-contacts-save').click();
    expect(xfetch).toHaveBeenLastCalledWith('/api/organizations/o1/users/u1/contacts', {
      method: 'PUT',
      body: { fields: [{ fieldId: 'f2', value: '+98 21 1234 5678', hidden: false }] },
    });
  });

  it('gives an admin the external ID', async () => {
    const xfetch = vi.fn((_url: string, _options?: any) => reply({ fields: [], externalId: 'E1', isAdmin: true }));
    render(MemberContactsForm, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/organizations/o1',
      userId: 'u1',
      name: 'Ada',
    });

    await page.getByLabelText('External ID').fill('E2');
    await page.getByTestId('member-contacts-save').click();

    expect(xfetch).toHaveBeenLastCalledWith('/api/organizations/o1/users/u1/contacts', {
      method: 'PUT',
      body: { fields: [], externalId: 'E2' },
    });
  });
});

describe('MemberContactsForm for about fields', () => {
  it('edits only those, without the external ID', async () => {
    const pronouns = { ...mobile, id: 'a1', name: 'Pronouns', type: 'text', section: 'about' };
    const xfetch = vi.fn((_url: string, _options?: any) =>
      reply({ fields: [field, pronouns], externalId: 'E1', isAdmin: true }),
    );
    render(MemberContactsForm, {
      xfetch,
      notifications: notifications(),
      apiPrefix: '/api/organizations/o1',
      userId: 'u1',
      name: 'Ada',
      section: 'about',
    });

    await page.getByLabelText('Pronouns').fill('they/them');
    await expect.element(page.getByLabelText('Work email')).not.toBeInTheDocument();
    await expect.element(page.getByText('External ID')).not.toBeInTheDocument();
    await page.getByTestId('member-contacts-save').click();

    expect(xfetch).toHaveBeenLastCalledWith('/api/organizations/o1/users/u1/contacts', {
      method: 'PUT',
      body: { fields: [{ fieldId: 'a1', value: 'they/them', hidden: false }] },
    });
  });
});

describe('ContactFieldsForm', () => {
  it('adds a field', async () => {
    const xfetch = vi.fn((_url: string, _options?: any) => reply([field]));
    render(ContactFieldsForm, { xfetch, notifications: notifications(), apiPrefix: '/api/organizations/o1' });

    const form = page.getByTestId('contact-field-new');
    await form.getByLabelText('Field name').fill('Desk');
    await form.getByLabelText('Members can edit their own').click();
    await page.getByTestId('contact-field-add').click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/contact-fields', {
      method: 'POST',
      body: { name: 'Desk', type: 'text', visibility: 'members', memberEditable: true, section: 'contact' },
    });
  });

  it('lists about fields apart, moving each among its own', async () => {
    const about = { ...field, id: 'a1', name: 'Pronouns', section: 'about' };
    const hobbies = { ...about, id: 'a2', name: 'Hobbies' };
    const xfetch = vi.fn((_url: string, _options?: any) => reply([about, field, hobbies]));
    render(ContactFieldsForm, { xfetch, notifications: notifications(), apiPrefix: '/api/organizations/o1' });

    await expect.element(page.getByTestId('contact-fields-warning')).toHaveTextContent('sensitive');
    await expect.element(page.getByRole('region', { name: 'About' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Move Work email up' })).toBeDisabled();
    await page.getByRole('button', { name: 'Move Hobbies up' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/contact-fields/order', {
      method: 'PUT',
      body: { fieldIds: ['a2', 'f1', 'a1'] },
    });
  });
});

describe('Directory contact details', () => {
  it('shows what the viewer is given and offers editing when allowed', async () => {
    const person = {
      id: 'u1',
      name: 'Ada',
      avatar: 'identicon',
      gravatarHash: '',
      title: '',
      orgRole: '',
      skills: [],
      timezone: '',
      askMeAbout: '',
      teams: [],
      contacts: [{ fieldId: 'f1', name: 'Work email', type: 'email', value: 'ada@work.io' }],
      canEditContacts: true,
    };
    const xfetch = vi.fn((url: string) => reply(url.includes('/directory?') ? [person] : []));
    render(Directory, { xfetch, notifications: notifications(), apiPrefix: '/api/organizations/o1' });

    await expect.element(page.getByRole('link', { name: 'ada@work.io' })).toHaveAttribute('href', 'mailto:ada@work.io');
    await expect.element(page.getByRole('button', { name: 'Edit contact details of Ada' })).toBeVisible();
  });
});
