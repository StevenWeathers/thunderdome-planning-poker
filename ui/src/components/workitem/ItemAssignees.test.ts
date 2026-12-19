import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';

import ItemAssignees from './ItemAssignees.svelte';

const person = (name: string, disabled?: boolean) => ({
  id: name,
  name,
  avatar: 'warrior',
  gravatarHash: '',
  pictureUrl: '',
  disabled,
});

describe('ItemAssignees', () => {
  it('marks only the disabled', async () => {
    render(ItemAssignees, { assignees: [person('Ada', true), person('Bo')], showNames: true });

    await expect.element(page.getByTestId('member-disabled')).toHaveTextContent('Disabled');
  });

  it('tells screen readers when names are hidden', async () => {
    render(ItemAssignees, { assignees: [person('Ada', true)] });

    await expect.element(page.getByText('(Disabled)')).toBeInTheDocument();
    await expect.element(page.getByRole('listitem')).toHaveAttribute('title', 'Ada (Disabled)');
  });
});
