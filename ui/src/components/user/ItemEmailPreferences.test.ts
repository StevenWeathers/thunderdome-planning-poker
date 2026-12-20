import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import ItemEmailPreferences from './ItemEmailPreferences.svelte';
import { AppConfig } from '../../config';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('ItemEmailPreferences', () => {
  const everything = {
    assigned: true,
    mentioned: true,
    watched: true,
    replies: true,
    roadmaps: true,
    wiki: true,
    wikiAutoWatch: true,
    retros: true,
    digests: true,
  };

  it('lists what can be emailed, as chosen', async () => {
    const xfetch = vi.fn(() => respond({ ...everything, mentioned: false }));
    render(ItemEmailPreferences, { xfetch, notifications: { success: vi.fn(), danger: vi.fn() }, userId: 'u1' } as any);

    await expect.element(page.getByLabelText('When I am assigned to a work item')).toBeChecked();
    await expect.element(page.getByLabelText('When I am mentioned')).not.toBeChecked();
    expect(xfetch).toHaveBeenCalledWith('/api/users/u1/notifications/email-preferences');
  });

  it('groups the choices by the feature they are about', async () => {
    const xfetch = vi.fn(() => respond(everything));
    render(ItemEmailPreferences, { xfetch, notifications: { success: vi.fn(), danger: vi.fn() }, userId: 'u1' } as any);

    const work = page.getByRole('group', { name: 'Work items and roadmaps' });
    const retros = page.getByRole('group', { name: 'Retrospectives' });
    await expect.element(work.getByLabelText('When I am mentioned')).toBeInTheDocument();
    await expect.element(work.getByLabelText('Status updates on roadmaps I follow or administer')).toBeInTheDocument();
    await expect.element(retros.getByLabelText(/When a retro I joined is completed/)).toBeInTheDocument();
    expect(work.getByLabelText(/When a retro I joined/).query()).toBeNull();
  });

  it('lets wiki changes and watching by default be turned off', async () => {
    const xfetch = vi.fn(() => respond(everything));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ItemEmailPreferences, { xfetch, notifications, userId: 'u1' } as any);

    const wiki = page.getByRole('group', { name: 'Wiki' });
    await expect.element(wiki.getByLabelText(/Changes to wiki pages I watch/)).toBeChecked();
    await userEvent.click(wiki.getByLabelText(/Watch the wiki pages I write/));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/u1/notifications/email-preferences', {
      method: 'PUT',
      body: { ...everything, wikiAutoWatch: false },
    });
  });

  it('saves a change', async () => {
    const xfetch = vi.fn(() => respond(everything));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ItemEmailPreferences, { xfetch, notifications, userId: 'u1' } as any);

    await userEvent.click(page.getByLabelText('When someone replies to my comment'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/u1/notifications/email-preferences', {
      method: 'PUT',
      body: { ...everything, replies: false },
    });
  });

  it('lets roadmap updates be left out', async () => {
    const xfetch = vi.fn(() => respond(everything));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ItemEmailPreferences, { xfetch, notifications, userId: 'u1' } as any);

    const choice = page.getByLabelText('Status updates on roadmaps I follow or administer');
    await expect.element(choice).toBeChecked();
    await userEvent.click(choice);

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/u1/notifications/email-preferences', {
      method: 'PUT',
      body: { ...everything, roadmaps: false },
    });
  });

  it('lets retro completion emails be turned off', async () => {
    const xfetch = vi.fn(() => respond(everything));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ItemEmailPreferences, { xfetch, notifications, userId: 'u1' } as any);

    const choice = page.getByLabelText('When a retro I joined is completed, with its items and actions');
    await expect.element(choice).toBeChecked();
    await userEvent.click(choice);

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenLastCalledWith('/api/users/u1/notifications/email-preferences', {
      method: 'PUT',
      body: { ...everything, retros: false },
    });
  });

  it('leaves out the team digests where email is not set up', async () => {
    render(ItemEmailPreferences, {
      xfetch: vi.fn(() => respond(everything)),
      notifications: { success: vi.fn(), danger: vi.fn() },
      userId: 'u1',
    } as any);

    await expect.element(page.getByLabelText('When I am mentioned')).toBeVisible();
    expect(page.getByRole('group', { name: 'Team digests' }).query()).toBeNull();
  });

  it('lists the team digests only where email is set up, and lets them be turned off', async () => {
    const xfetch = vi.fn(() => respond(everything));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    const config = AppConfig as any;
    config.TeamDigests = true;
    try {
      render(ItemEmailPreferences, { xfetch, notifications, userId: 'u1' } as any);
      const choice = page
        .getByRole('group', { name: 'Team digests' })
        .getByLabelText('Summaries of what happened in my teams');
      await expect.element(choice).toBeChecked();
      await userEvent.click(choice);

      await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
      expect(xfetch).toHaveBeenLastCalledWith('/api/users/u1/notifications/email-preferences', {
        method: 'PUT',
        body: { ...everything, digests: false },
      });
    } finally {
      config.TeamDigests = undefined;
    }
  });

  it('puts the choice back when saving fails', async () => {
    const xfetch = vi
      .fn()
      .mockImplementationOnce(() => respond(everything))
      .mockImplementationOnce(() => Promise.reject([new Error('nope'), { status: 500 }]));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ItemEmailPreferences, { xfetch, notifications, userId: 'u1' } as any);

    await userEvent.click(page.getByLabelText('When I am mentioned'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Error saving your email preferences'));
    await expect.element(page.getByLabelText('When I am mentioned')).toBeChecked();
  });
});
