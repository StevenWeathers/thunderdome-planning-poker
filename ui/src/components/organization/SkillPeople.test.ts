import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import SkillPeople from './SkillPeople.svelte';

const person = (id: string, name: string, level = '', mentor = false) => ({
  id,
  name,
  avatar: 'identicon',
  gravatarHash: '',
  pictureUrl: '',
  level,
  mentor,
});

const url = '/api/organizations/o1/skills/s1';

function setup() {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const xfetch = vi.fn((path: string) => {
    if (path === url) {
      return Promise.resolve(new Response(JSON.stringify({ data: { id: 's1', name: 'Go', status: 'active' } })));
    }
    let data = [person('u1', 'Ada Lovelace', 'expert', true)];
    let count = 2;
    if (path.includes('learning=true')) [data, count] = [[], 0];
    else if (path.includes('offset=1')) data = [person('u2', 'Grace Hopper')];

    return Promise.resolve(new Response(JSON.stringify({ data, meta: { count } })));
  });
  render(SkillPeople, {
    props: { xfetch: xfetch as any, notifications: notifications as any, organizationId: 'o1', skillId: 's1' },
  });

  return { xfetch };
}

describe('SkillPeople', () => {
  it('lists who has a skill a page at a time, and who wants to learn it', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByTestId('skill-title')).toHaveTextContent('Go');
    await expect.element(page.getByTestId('skill-holders')).toHaveTextContent('Expert');
    await expect.element(page.getByTestId('skill-learners')).toHaveTextContent('No one yet.');

    await page.getByRole('button', { name: 'Show more' }).click();

    await expect.element(page.getByText('Grace Hopper')).toBeVisible();
    expect(xfetch).toHaveBeenCalledWith(`${url}/people?learning=false&limit=30&offset=1`);
    expect(page.getByRole('button', { name: 'Show more' }).elements()).toHaveLength(0);
  });
});
