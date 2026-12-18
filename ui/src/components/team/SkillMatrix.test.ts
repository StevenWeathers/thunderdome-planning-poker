import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import SkillMatrix from './SkillMatrix.svelte';

const prefix = '/api/organizations/o1/teams/t1';

function setup(data: object) {
  const xfetch = vi.fn((_url: string) => Promise.resolve(new Response(JSON.stringify({ data }))));
  render(SkillMatrix, { xfetch, notifications: {} as any, apiPrefix: prefix });

  return { xfetch };
}

const matrix = {
  skills: [{ id: 's1', name: 'Go', category: '', holders: 1, learners: 3 }],
  people: [
    { id: 'u1', name: 'Amy', cells: [{ skillId: 's1', learning: false, level: 'expert', mentor: true }] },
    { id: 'u2', name: 'Ben', cells: [{ skillId: 's1', learning: true, level: '', mentor: false }] },
  ],
  skillTotal: 1,
  peopleTotal: 60,
  categories: ['', 'Languages'],
  manyLearners: 3,
  canExport: true,
};

describe('SkillMatrix', () => {
  it('shows people against skills, marking what is thin and wanted', async () => {
    setup(matrix);

    const skill = page.getByTestId('skill-matrix-skill');
    await expect.element(skill).toHaveTextContent('Only one person');
    await expect.element(skill).toHaveTextContent('Many want to learn');
    await expect.element(page.getByRole('row', { name: /Amy/ })).toHaveTextContent('Expert');
    await expect.element(page.getByRole('row', { name: /Ben/ })).toHaveTextContent('Want to learn');
  });

  it('narrows, pages and exports what is narrowed to', async () => {
    const { xfetch } = setup(matrix);
    const first = `${prefix}/directory/matrix?limit=50&offset=0&skillLimit=20&skillOffset=0`;
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(first));

    await userEvent.click(page.getByTestId('skill-matrix-people-next'));
    expect(xfetch).toHaveBeenLastCalledWith(first.replace('offset=0&', 'offset=50&'));

    // skills without a category are a choice apart from all of them
    await userEvent.selectOptions(page.getByLabelText('Category'), 'Uncategorized');
    expect(xfetch).toHaveBeenLastCalledWith(first.replace('?', '?category=&'));
    await expect
      .element(page.getByTestId('skill-matrix-export'))
      .toHaveAttribute('href', expect.stringMatching(/matrix\/export\?category=$/));
  });

  it('offers no export to members and says when there is nothing', async () => {
    setup({ ...matrix, skills: [], people: [], canExport: false });

    await expect.element(page.getByTestId('skill-matrix-empty')).toBeVisible();
    expect(page.getByTestId('skill-matrix-export').query()).toBeNull();
  });
});
