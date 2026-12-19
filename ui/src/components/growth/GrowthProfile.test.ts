import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import GrowthProfile from './GrowthProfile.svelte';

const action = {
  id: 'a1',
  title: 'Give a talk',
  note: '',
  competencyId: '',
  competencyName: '',
  dueDate: '',
  doneDate: '',
  canDelete: true,
};
const profile = (changes = {}) => ({
  userId: 'u1',
  userName: 'Dan',
  own: true,
  canWrite: true,
  canRate: true,
  competencies: [
    {
      id: 'c1',
      name: 'Delivery',
      description: '',
      levels: ['a', 'b', 'c'],
      self: 1,
      ratings: [{ raterName: 'Ann', level: 2, mine: false }],
    },
  ],
  roles: [
    { id: 'r1', name: 'Engineer', departmentName: '', mine: true, expected: [{ competencyId: 'c1', level: 2 }] },
    { id: 'r2', name: 'Staff', departmentName: '', mine: false, expected: [{ competencyId: 'c1', level: 3 }] },
  ],
  actions: [action],
  ...changes,
});
const notifications = { success: vi.fn(), danger: vi.fn() } as any;

function api(data: object) {
  return vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) })) as any;
}

describe('GrowthProfile', () => {
  it('compares with another role and keeps a rating of oneself', async () => {
    const xfetch = api(profile());
    render(GrowthProfile, { xfetch, notifications, organizationId: 'o1' });

    await expect.element(page.getByTestId('growth-expected')).toHaveTextContent('Level 2');
    await page.getByLabelText('Compare with role').selectOptions('r2');
    await expect.element(page.getByTestId('growth-expected')).toHaveTextContent('Level 3');
    // the lead's rating is only read
    expect(page.getByLabelText("Lead's rating: Delivery").query()).toBeNull();
    await page.getByLabelText('My rating: Delivery').selectOptions('Level 3');

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/growth/ratings', {
      method: 'PUT',
      body: { competencyId: 'c1', level: 3 },
    });
  });

  it('adds to the plan of someone else', async () => {
    const xfetch = api(profile({ own: false }));
    render(GrowthProfile, { xfetch, notifications, organizationId: 'o1', userId: 'u2' });

    await page.getByLabelText('New action').fill('Lead a release');
    await page.getByRole('button', { name: 'Add action' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/growth/actions', {
      method: 'POST',
      body: { userId: 'u2', title: 'Lead a release', note: '', competencyId: '', dueDate: '' },
    });
    await expect.element(page.getByLabelText("Lead's rating: Delivery")).toBeVisible();
  });

  it('gives a reader no way to change anything', async () => {
    const xfetch = api(
      profile({ own: false, canWrite: false, canRate: false, actions: [{ ...action, canDelete: false }] }),
    );
    render(GrowthProfile, { xfetch, notifications, organizationId: 'o1', userId: 'u2' });

    await expect.element(page.getByLabelText('Done: Give a talk')).toBeDisabled();
    expect(page.getByRole('button', { name: 'Add action' }).query()).toBeNull();
    expect(page.getByLabelText("Lead's rating: Delivery").query()).toBeNull();
  });

  it('points an action at a skill and shows who offers to mentor it', async () => {
    const pointing = { ...action, skillId: 's1', skillName: 'Go', mentors: [{ id: 'u2', name: 'Ann' }] };
    const xfetch = api(
      profile({
        actions: [pointing, { ...pointing, id: 'a2', title: 'Alone', skillName: 'SQL', mentors: [] }],
        skills: [{ id: 's1', name: 'Go', category: '' }],
      }),
    );
    render(GrowthProfile, { xfetch, notifications, organizationId: 'o1' });

    const skills = page.getByTestId('growth-action-skill');
    await expect.element(skills.nth(0)).toHaveTextContent('Go · Offering to mentor: Ann');
    await expect.element(skills.nth(1)).toHaveTextContent('SQL · Nobody offers to mentor it yet.');
    await expect
      .element(page.getByRole('link', { name: 'Ann', exact: true }))
      .toHaveAttribute('href', '/organization/o1/people/u2');

    await page.getByLabelText('New action').fill('Learn Go');
    await page.getByLabelText('Skill', { exact: true }).selectOptions('s1');
    await page.getByRole('button', { name: 'Add action' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/growth/actions', {
      method: 'POST',
      body: { title: 'Learn Go', note: '', competencyId: '', skillId: 's1', dueDate: '' },
    });
  });
});
