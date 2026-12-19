import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import CompetencyLibrary from './CompetencyLibrary.svelte';

const competency = { id: 'c1', name: 'Delivery', description: '', levels: ['Ships with help', 'Ships alone'] };
const role = (changes = {}) => ({
  id: 'r1',
  name: 'Engineer',
  departmentId: '',
  departmentName: '',
  mine: true,
  canManage: false,
  expected: [{ competencyId: 'c1', level: 2 }],
  ...changes,
});
const notifications = { success: vi.fn(), danger: vi.fn() } as any;

function api(library: object) {
  return vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: library }) })) as any;
}

describe('CompetencyLibrary', () => {
  it('shows a member what their role expects, with nothing to change', async () => {
    const xfetch = api({ canManage: false, competencies: [competency], roles: [role()] });
    render(CompetencyLibrary, { xfetch, notifications, organizationId: 'o1' });

    await expect.element(page.getByTestId('role-expectation')).toHaveTextContent('Level 2');
    await expect.element(page.getByTestId('role-expectation')).toHaveTextContent('Ships alone');
    expect(page.getByRole('button', { name: 'Add competency' }).query()).toBeNull();
    expect(page.getByRole('button', { name: 'Save' }).query()).toBeNull();
  });

  it("saves a department's role through the department", async () => {
    const xfetch = api({
      canManage: false,
      competencies: [competency],
      roles: [role({ departmentId: 'd1', departmentName: 'Eng', canManage: true })],
    });
    render(CompetencyLibrary, { xfetch, notifications, organizationId: 'o1' });

    await page.getByLabelText('Level: Delivery').selectOptions('Level 1');
    await page.getByRole('button', { name: 'Save' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/departments/d1/roles/r1/competencies', {
      method: 'PUT',
      body: { expected: [{ competencyId: 'c1', level: 1 }] },
    });
  });

  it('keeps a picked level while a competency is added', async () => {
    const xfetch = api({ canManage: true, competencies: [competency], roles: [role({ canManage: true })] });
    render(CompetencyLibrary, { xfetch, notifications, organizationId: 'o1' });

    await page.getByLabelText('Level: Delivery').selectOptions('Level 1');
    await page.getByRole('button', { name: 'Add competency' }).click();
    await page.getByLabelText('Name').fill('Mentoring');
    await page.getByLabelText('Level 1', { exact: true }).fill('a');
    await page.getByLabelText('Level 2', { exact: true }).fill('b');
    await page.getByRole('dialog').getByRole('button', { name: 'Save' }).click();

    await expect.element(page.getByLabelText('Level: Delivery')).toHaveValue('1');
  });

  it('adds a competency with its levels', async () => {
    const xfetch = api({ canManage: true, competencies: [], roles: [] });
    render(CompetencyLibrary, { xfetch, notifications, organizationId: 'o1' });

    await page.getByRole('button', { name: 'Add competency' }).click();
    await page.getByLabelText('Name').fill('Mentoring');
    await page.getByLabelText('Level 1').fill('Answers questions');
    await page.getByLabelText('Level 2').fill('Coaches others');
    await page.getByRole('button', { name: 'Save' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/competencies', {
      method: 'POST',
      body: { name: 'Mentoring', description: '', levels: ['Answers questions', 'Coaches others'] },
    });
  });

  it('lists related skills and saves them with their levels', async () => {
    const go = { id: 's1', name: 'Go', category: '', retired: false, level: 'expert' };
    const xfetch = api({
      canManage: true,
      competencies: [{ ...competency, skills: [go] }],
      roles: [],
      skills: [
        { id: 's1', name: 'Go', category: '' },
        { id: 's2', name: 'SQL', category: '' },
      ],
    });
    render(CompetencyLibrary, { xfetch, notifications, organizationId: 'o1' });

    await expect.element(page.getByTestId('competency-skills')).toHaveTextContent('Go · Expert');
    await page.getByRole('button', { name: 'Edit Delivery' }).click();
    await page.getByRole('combobox', { name: 'Add a skill' }).selectOptions('s2');
    await page.getByLabelText('Expected level of SQL').selectOptions('beginner');
    await page.getByRole('button', { name: 'Remove Go' }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Save' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/competencies/c1', {
      method: 'PUT',
      body: {
        name: 'Delivery',
        description: '',
        levels: competency.levels,
        skills: [{ skillId: 's2', level: 'beginner' }],
      },
    });
  });
});
