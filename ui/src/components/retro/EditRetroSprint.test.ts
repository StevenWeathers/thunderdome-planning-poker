import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import EditRetro from './EditRetro.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

const current = {
  id: 's1',
  name: 'Sprint 1',
  projectId: 'project-1',
  projectName: 'Apollo',
  state: 'completed' as const,
  startDate: '',
  endDate: '',
};

describe('EditRetro sprint', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const xfetch = vi.fn(() =>
    Promise.resolve({
      json: () => Promise.resolve({ data: [{ ...current, id: 's2', name: 'Sprint 2' }] }),
    } as Response),
  );
  const features = { project: AppConfig.FeatureProject, retro: AppConfig.FeatureRetro };

  beforeEach(() => {
    AppConfig.FeatureProject = true;
    AppConfig.FeatureRetro = true;
    user.create({ id: 'user-1', name: 'Alex Doe', rank: 'WARRIOR', locale: 'en' } as any);
  });

  afterEach(() => {
    AppConfig.FeatureProject = features.project;
    AppConfig.FeatureRetro = features.retro;
    user.delete();
    vi.clearAllMocks();
  });

  const open = () => {
    const handleRetroEdit = vi.fn();
    render(EditRetro, { handleRetroEdit, retroName: 'Retro', sprint: current, xfetch, notifications });
    return handleRetroEdit;
  };
  const picker = () => page.getByRole('combobox', { name: /sprint/i });
  const save = () => page.getByRole('button', { name: 'Save' }).click();

  it('keeps a sprint that is no longer offered, and leaves it unsent', async () => {
    const handleRetroEdit = open();

    await expect.element(page.getByRole('option', { name: 'Sprint 2 (Apollo)' })).toBeInTheDocument();
    await expect.element(picker()).toHaveValue('s1');
    await save();

    expect(handleRetroEdit).toHaveBeenCalledWith(expect.not.objectContaining({ sprintId: expect.anything() }));
  });

  it('sends a changed or cleared sprint', async () => {
    const handleRetroEdit = open();
    await expect.element(page.getByRole('option', { name: 'Sprint 2 (Apollo)' })).toBeInTheDocument();

    await userEvent.selectOptions(picker(), 's2');
    await save();
    expect(handleRetroEdit).toHaveBeenLastCalledWith(expect.objectContaining({ sprintId: 's2' }));

    await page.getByTestId('sprint-clear').click();
    await save();
    expect(handleRetroEdit).toHaveBeenLastCalledWith(expect.objectContaining({ sprintId: '' }));
  });
});
