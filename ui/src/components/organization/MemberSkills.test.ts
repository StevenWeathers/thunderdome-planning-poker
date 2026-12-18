import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import MemberSkills from './MemberSkills.svelte';

const entries = [
  { skillId: 's1', name: 'Go', category: '', learning: false, level: 'expert', mentor: true },
  { skillId: 's2', name: 'Rust', category: '', learning: true, level: '', mentor: false },
];

function setup(profile: Record<string, unknown>) {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const xfetch = vi.fn((_url: string, _options?: any) =>
    Promise.resolve({ json: () => Promise.resolve({ data: { skills: [] } }) }),
  );
  const handleShow = vi.fn();
  render(MemberSkills, {
    props: {
      xfetch: xfetch as any,
      notifications: notifications as any,
      orgPrefix: '/api/organizations/o1',
      profile: { id: 'u1', isSelf: false, isAdmin: false, showSkills: true, skillEntries: entries, ...profile } as any,
      handleChanged: vi.fn(),
      handleShow,
    },
  });

  return { xfetch, handleShow };
}

const url = '/api/organizations/o1/users/u1/profile/skills';

describe('MemberSkills', () => {
  it('shows someone else with no way to change their skills', async () => {
    setup({});

    await expect.element(page.getByText('Happy to mentor')).toBeVisible();
    await expect.element(page.getByTestId('member-skills-learn')).toHaveTextContent('Rust');
    await expect.element(page.getByRole('button', { name: 'Remove Go' })).not.toBeInTheDocument();
    await expect.element(page.getByTestId('member-skill-save')).not.toBeInTheDocument();
  });

  it('lets people add a skill and hide the section', async () => {
    const { xfetch, handleShow } = setup({ isSelf: true });

    await userEvent.fill(page.getByLabelText('Skill', { exact: true }), 'Zig');
    await page.getByLabelText('Level').selectOptions('beginner');
    await page.getByTestId('member-skill-save').click();
    expect(xfetch).toHaveBeenCalledWith(url, {
      method: 'POST',
      body: { name: 'Zig', learning: false, level: 'beginner', mentor: false },
    });

    await page.getByRole('checkbox', { name: 'Show my skills' }).click();
    expect(handleShow).toHaveBeenCalledWith(false);
  });

  it('asks an admin to confirm a removal', async () => {
    const { xfetch } = setup({ isAdmin: true });

    await page.getByRole('button', { name: 'Remove Go' }).click();
    await expect.element(page.getByText(/The person is told/)).toBeVisible();
    expect(xfetch).not.toHaveBeenCalled();
  });
});
