import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import ProjectFeatureSettings from './ProjectFeatureSettings.svelte';
import { AppConfig } from '../../config';

const open = (disabled: string[] = []) => {
  const onSaved = vi.fn();
  const xfetch = vi.fn((_url: string, config: any) =>
    Promise.resolve({ json: () => Promise.resolve({ data: config.body }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectFeatureSettings, { xfetch, notifications, projectId: 'p1', disabled, onSaved } as any);

  return { xfetch, onSaved };
};

const box = (name: string) => page.getByRole('checkbox', { name, exact: true });

describe('ProjectFeatureSettings', () => {
  beforeEach(() => {
    Object.assign(AppConfig, { FeaturePoker: true, FeatureRetro: false, FeatureStoryboard: true });
  });

  it('saves what is turned off', async () => {
    const { xfetch, onSaved } = open(['timeline']);
    await expect.element(box('Timeline')).not.toBeChecked();

    await userEvent.click(box('Releases'));
    await userEvent.click(page.getByTestId('project-features-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/features', {
      method: 'PUT',
      body: { disabled: ['timeline', 'releases'] },
    });
    await expect.poll(() => onSaved.mock.calls[0]?.[0]).toEqual(['timeline', 'releases']);
  });

  it('keeps sprints on while they run as cycles', async () => {
    open();

    await expect.element(box('Sprints')).toBeDisabled();
    await expect.element(box('Sprints')).toBeChecked();

    await userEvent.click(box('Run sprints as cycles'));
    await userEvent.click(box('Sprints'));

    await expect.element(box('Sprints')).not.toBeChecked();
    await expect.element(box('Run sprints as cycles')).toBeDisabled();
  });

  it('keeps sprints without the backlog', async () => {
    open(['cycles']);

    await userEvent.click(box('Backlog'));

    await expect.element(box('Sprints')).toBeEnabled();
    await expect.element(box('Sprints')).toBeChecked();
  });

  it('offers the newer features, each on its own', async () => {
    Object.assign(AppConfig, { FeatureFeedbackPortal: true });
    const { xfetch } = open();

    await userEvent.click(box('Services'));
    await userEvent.click(box('Dependencies'));
    await userEvent.click(box('Feedback'));
    await userEvent.click(page.getByTestId('project-features-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/features', {
      method: 'PUT',
      body: { disabled: ['services', 'dependencies', 'feedback'] },
    });
    await expect.element(box('Incidents')).toBeChecked();
    await expect.element(box('Traceability')).toBeChecked();
  });

  it('has no traceability or incidents without the reports', async () => {
    open();

    await userEvent.click(box('Reports'));

    for (const name of ['Traceability', 'Incidents']) {
      await expect.element(box(name)).toBeDisabled();
      await expect.element(box(name)).not.toBeChecked();
    }
  });

  it('leaves out what the instance does not have, keeping how it was set', async () => {
    const { xfetch } = open(['retros']);
    expect(box('Retrospectives').query()).toBeNull();

    await userEvent.click(page.getByTestId('project-features-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/features', {
      method: 'PUT',
      body: { disabled: ['retros'] },
    });
  });
});
