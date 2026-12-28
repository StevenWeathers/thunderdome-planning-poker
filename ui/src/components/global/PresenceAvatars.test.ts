import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import PresenceAvatars from './PresenceAvatars.svelte';

const people = [{ id: 'a', name: 'Sam Smith', color: '#2563eb' }];

describe('PresenceAvatars component', () => {
  it('shows nothing when no one else is here', () => {
    render(PresenceAvatars, { people: [] });

    expect(page.getByTestId('presence').query()).toBeNull();
  });

  it('shows who is here where no one can be followed', async () => {
    render(PresenceAvatars, { people });

    await expect.element(page.getByRole('img', { name: 'Sam Smith' })).toHaveTextContent('SA');
    expect(page.getByRole('button').query()).toBeNull();
  });

  it('follows someone', async () => {
    const onFollow = vi.fn();
    render(PresenceAvatars, { people, onFollow });

    await userEvent.click(page.getByRole('button', { name: 'Follow Sam Smith' }));

    expect(onFollow).toHaveBeenCalledWith('a');
  });

  it('stops following the one followed', async () => {
    const onFollow = vi.fn();
    render(PresenceAvatars, { people, following: 'a', onFollow });

    await userEvent.click(page.getByRole('button', { name: 'Stop following Sam Smith' }));

    expect(onFollow).toHaveBeenCalledWith(null);
  });
});
