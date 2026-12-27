import { describe, it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import { user } from '../../stores';
import ColumnForm from '../retrotemplate/ColumnForm.svelte';
import GroupNameForm from './GroupNameForm.svelte';
import ItemForm from './ItemForm.svelte';
import MoveToGroup from './MoveToGroup.svelte';
import RetroFeedbackItem from './RetroFeedbackItem.svelte';
import RetroParticipants from './RetroParticipants.svelte';

const signIn = () => user.create({ id: 'user-1', name: 'Alex Doe', rank: 'warrior', locale: 'en' } as any);

describe('retro form labels', () => {
  it('names the textarea for new feedback after its column', async () => {
    signIn();
    render(ItemForm, { itemType: 'worked', newItemPlaceholder: 'What went well...' });

    await expect.element(page.getByRole('textbox', { name: 'What went well' })).toBeVisible();
  });

  it('names the group name input', async () => {
    signIn();
    render(GroupNameForm, { groupId: 'g1', groupName: 'Tooling' });

    await expect.element(page.getByRole('textbox', { name: 'Group Name' })).toHaveValue('Tooling');
  });

  it('names the comment count button with its count', async () => {
    signIn();
    render(RetroFeedbackItem, {
      phase: 'group',
      item: {
        id: 'i1',
        type: 'worked',
        content: 'Hi',
        userId: 'user-1',
        groupId: 'g',
        comments: [{}, {}],
        reactions: [],
      },
    });

    await expect.element(page.getByRole('button', { name: 'Comments (2)' })).toBeVisible();
  });

  it('names the ready toggle and says whether it is on', async () => {
    signIn();
    render(RetroParticipants, {
      users: [{ id: 'user-1', name: 'Alex Doe', active: true }],
      phase: 'brainstorm',
      readyUsers: ['user-1'],
    });

    const toggle = page.getByRole('button', { name: 'Done brainstorming?' });
    await expect.element(toggle).toHaveAttribute('aria-pressed', 'true');
  });

  it('describes how another user is getting on', async () => {
    signIn();
    render(RetroParticipants, { users: [{ id: 'user-2', name: 'Sam Roe', active: true }], phase: 'brainstorm' });

    await page.getByRole('button', { name: 'Participants (1)' }).click();
    await expect.element(page.getByRole('img', { name: 'Still brainstorming' })).toBeVisible();
  });

  it('labels the column form in the user language', async () => {
    render(ColumnForm, { format: { columns: [{ name: 'good', label: 'Good', color: '', icon: '' }] } });

    await expect.element(page.getByRole('heading', { name: 'Manage Columns' })).toBeVisible();
    await expect.element(page.getByRole('option', { name: 'Red' }).first()).toBeInTheDocument();
    await expect
      .element(page.getByText('You must have at least 2 columns and can have up to 5 columns.'))
      .toBeVisible();
  });
});

describe('MoveToGroup', () => {
  it('is left out when there is nowhere to move to', () => {
    const { container } = render(MoveToGroup, { targets: [], canSplit: false });

    expect(container.querySelector('select')).toBeNull();
  });
});
