import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import RetroActionForm from './RetroActionForm.svelte';

const field = () => page.getByPlaceholder('Action item...');

describe('RetroActionForm component', () => {
  it('sends the action item and clears the form', async () => {
    const onsubmit = vi.fn();
    render(RetroActionForm, { onsubmit });

    await userEvent.fill(field(), 'Fix the deploys');
    await userEvent.keyboard('{Enter}');

    expect(onsubmit).toHaveBeenCalledWith('Fix the deploys', { dueDate: '', groupId: '', assignees: [] });
    await expect.element(field()).toHaveValue('');
  });

  it('starts with the text it is given and puts the cursor after it', async () => {
    const onsubmit = vi.fn();
    render(RetroActionForm, { onsubmit, draft: { text: 'Deploys: ' } });

    await expect.element(field()).toHaveValue('Deploys: ');
    await expect.element(field()).toHaveFocus();
    await userEvent.keyboard('make them faster{Enter}');

    expect(onsubmit).toHaveBeenCalledWith('Deploys: make them faster', { dueDate: '', groupId: '', assignees: [] });
  });

  it('starts over each time it is given text', async () => {
    const view = render(RetroActionForm, { onsubmit: vi.fn(), draft: { text: 'Deploys: ' } });
    await userEvent.fill(field(), 'something else');

    await view.rerender({ draft: { text: 'Deploys: ' } });

    await expect.element(field()).toHaveValue('Deploys: ');
  });

  it('sends the due date and clears it with the rest of the form', async () => {
    const onsubmit = vi.fn();
    render(RetroActionForm, { onsubmit });

    await userEvent.fill(page.getByLabelText('Due date'), '2027-03-01');
    await userEvent.fill(field(), 'Fix the deploys');
    await userEvent.keyboard('{Enter}');

    expect(onsubmit).toHaveBeenCalledWith('Fix the deploys', { dueDate: '2027-03-01', groupId: '', assignees: [] });
    await expect.element(page.getByLabelText('Due date')).toHaveValue('');
  });

  it('offers no group choice when there are no groups', async () => {
    render(RetroActionForm, { onsubmit: vi.fn() });

    await expect.element(page.getByLabelText('From group')).not.toBeInTheDocument();
  });

  it('picks the group a draft comes from and sends it', async () => {
    const onsubmit = vi.fn();
    const groups = [
      { id: 'g1', name: 'Slow CI' },
      { id: 'g2', name: 'Meetings' },
    ];
    render(RetroActionForm, { onsubmit, groups, draft: { text: 'Slow CI: ', groupId: 'g1' } });

    await expect.element(page.getByLabelText('From group')).toHaveValue('g1');
    await userEvent.keyboard('cache it{Enter}');

    expect(onsubmit).toHaveBeenCalledWith('Slow CI: cache it', { dueDate: '', groupId: 'g1', assignees: [] });
    await expect.element(page.getByLabelText('From group')).toHaveValue('');
  });

  it('lets the group be chosen without a draft and ignores a draft group that is gone', async () => {
    const onsubmit = vi.fn();
    const groups = [{ id: 'g2', name: 'Meetings' }];
    render(RetroActionForm, { onsubmit, groups, draft: { text: 'x: ', groupId: 'gone' } });

    await expect.element(page.getByLabelText('From group')).toHaveValue('');
    await page.getByLabelText('From group').selectOptions('g2');
    await userEvent.keyboard('go{Enter}');

    expect(onsubmit).toHaveBeenCalledWith('x: go', { dueDate: '', groupId: 'g2', assignees: [] });
  });

  describe('assignees', () => {
    const people = [
      { id: 'u1', name: 'Ada', avatar: '', gravatarHash: '' },
      { id: 'u2', name: 'Grace', avatar: '', gravatarHash: '' },
    ];

    it('offers no one to assign when there is no one', async () => {
      render(RetroActionForm, { onsubmit: vi.fn() });

      await expect.element(page.getByTestId('action-form-assignee')).not.toBeInTheDocument();
    });

    it('sends who the action item is given to and clears them with the rest', async () => {
      const onsubmit = vi.fn();
      render(RetroActionForm, { onsubmit, users: people });

      const ada = page.getByRole('button', { name: 'Ada' });
      const grace = page.getByRole('button', { name: 'Grace' });
      await ada.click();
      await grace.click();
      await grace.click();
      await expect.element(ada).toHaveAttribute('aria-pressed', 'true');
      await expect.element(grace).toHaveAttribute('aria-pressed', 'false');
      await userEvent.fill(field(), 'Fix the deploys');
      await userEvent.keyboard('{Enter}');

      expect(onsubmit).toHaveBeenCalledWith('Fix the deploys', { dueDate: '', groupId: '', assignees: ['u1'] });
      await expect.element(ada).toHaveAttribute('aria-pressed', 'false');
    });

    it('does not send someone who has since left the list', async () => {
      const onsubmit = vi.fn();
      const view = render(RetroActionForm, { onsubmit, users: people });

      await page.getByRole('button', { name: 'Ada' }).click();
      await view.rerender({ users: [people[1]] });
      await userEvent.fill(field(), 'Fix the deploys');
      await userEvent.keyboard('{Enter}');

      expect(onsubmit).toHaveBeenCalledWith('Fix the deploys', { dueDate: '', groupId: '', assignees: [] });
    });
  });
});
