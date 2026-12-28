import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import CreateProject from './CreateProject.svelte';
import ProjectTemplateSettings from './ProjectTemplateSettings.svelte';
import SaveProjectTemplate from './SaveProjectTemplate.svelte';

const template = (id: string, name: string, extra: object = {}) => ({
  id,
  name,
  itemCount: 2,
  disabledFeatures: [],
  inherited: false,
  createdAt: '',
  updatedAt: '',
  ...extra,
});

const reply = (data: unknown) => Promise.resolve({ ok: true, json: () => Promise.resolve({ data }) } as Response);
const fail = (status: number, error: string) =>
  Promise.reject([new Error(), { status, json: () => Promise.resolve({ error }) }]);
const notifications = () => ({ success: vi.fn(), danger: vi.fn() }) as any;

describe('CreateProject templates', () => {
  it('starts from a template, with its features still adjustable', async () => {
    const xfetch = vi.fn((url: string, init?: { method?: string }) =>
      init?.method === 'POST'
        ? reply({ id: 'p1' })
        : reply([template('t1', 'Sprint kit', { disabledFeatures: ['sprints'] })]),
    );
    render(CreateProject, {
      xfetch: xfetch as any,
      notifications: notifications(),
      apiPrefix: '/api/teams/t1',
      teamId: 't1',
      projectKey: 'ABC',
      projectName: 'Apollo',
    });

    await page.getByRole('radio', { name: 'Sprint kit' }).click();
    await expect.element(page.getByRole('checkbox', { name: 'Sprints', exact: true })).not.toBeChecked();
    await page.getByRole('checkbox', { name: 'Releases' }).click();
    await page.getByRole('button', { name: 'Create Project' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/project-templates');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/projects', {
      method: 'POST',
      body: {
        projectKey: 'ABC',
        name: 'Apollo',
        isPublic: false,
        color: 'gray',
        teamId: 't1',
        templateId: 't1',
        disabledFeatures: ['sprints', 'releases'],
        enabledFeatures: ['tests'],
      },
    });
  });

  it('sends an empty feature list for a template that turns none off', async () => {
    const xfetch = vi.fn((url: string, init?: { method?: string }) =>
      init?.method === 'POST' ? reply({ id: 'p1' }) : reply([template('t1', 'Kit')]),
    );
    render(CreateProject, {
      xfetch: xfetch as any,
      notifications: notifications(),
      apiPrefix: '/api/teams/t1',
      teamId: 't1',
      projectKey: 'ABC',
      projectName: 'Apollo',
    });

    await page.getByRole('radio', { name: 'Kanban' }).click();
    await page.getByRole('radio', { name: 'Kit' }).click();
    await page.getByRole('button', { name: 'Create Project' }).click();

    const body = (xfetch.mock.calls.find(call => call[1]?.method === 'POST')?.[1] as any).body;
    expect(body.templateId).toBe('t1');
    expect(body.disabledFeatures).toEqual([]);
  });

  it('goes back to a pattern, leaving the template out', async () => {
    const xfetch = vi.fn((url: string, init?: { method?: string }) =>
      init?.method === 'POST' ? reply({ id: 'p1' }) : reply([template('t1', 'Kit')]),
    );
    render(CreateProject, {
      xfetch: xfetch as any,
      notifications: notifications(),
      apiPrefix: '/api/teams/t1',
      teamId: 't1',
      projectKey: 'ABC',
      projectName: 'Apollo',
    });

    await page.getByRole('radio', { name: 'Kit' }).click();
    await page.getByRole('radio', { name: 'Scrum' }).click();
    await page.getByRole('button', { name: 'Create Project' }).click();

    const body = (xfetch.mock.calls.find(call => call[1]?.method === 'POST')?.[1] as any).body;
    expect(body.templateId).toBeUndefined();
  });

  it("doesn't offer templates to an owner without a subscription", async () => {
    const xfetch = vi.fn(() => reply([template('t1', 'Kit')]));
    render(CreateProject, {
      xfetch: xfetch as any,
      notifications: notifications(),
      apiPrefix: '/api/teams/t1',
      teamId: 't1',
      templatesAvailable: false,
    });

    expect(xfetch).not.toHaveBeenCalled();
    expect(page.getByTestId('project-templates').elements()).toHaveLength(0);
  });

  it("doesn't ask the admin page for templates", async () => {
    const xfetch = vi.fn(() => reply([]));
    render(CreateProject, { xfetch: xfetch as any, notifications: notifications(), apiPrefix: '/api/admin' });

    expect(xfetch).not.toHaveBeenCalled();
  });
});

describe('ProjectTemplateSettings', () => {
  const setup = (templates: object[], isEntityAdmin = true, canRename = true) => {
    const xfetch = vi.fn((url: string, init?: { method?: string }) => (init?.method ? reply({}) : reply(templates)));
    const notes = notifications();
    render(ProjectTemplateSettings, {
      xfetch: xfetch as any,
      notifications: notes,
      apiPrefix: '/api/teams/t1',
      isEntityAdmin,
      canRename,
    });

    return { xfetch, notes };
  };

  it('says there are none', async () => {
    setup([]);

    await expect.element(page.getByText('There are no project templates yet.')).toBeVisible();
  });

  it('only changes the templates the owner has, not those inherited', async () => {
    setup([template('t1', 'Own'), template('t2', 'Parent kit', { inherited: true })]);

    await expect.element(page.getByText('Parent kit')).toBeVisible();
    expect(page.getByTestId('project-template-rename').elements()).toHaveLength(1);
    expect(page.getByTestId('project-template-delete').elements()).toHaveLength(1);
    await expect.element(page.getByTestId('project-template-inherited')).toBeVisible();
  });

  it('shows members the list without changing it', async () => {
    setup([template('t1', 'Own')], false);

    await expect.element(page.getByText('Own')).toBeVisible();
    expect(page.getByTestId('project-template-rename').elements()).toHaveLength(0);
  });

  it("can't rename without a subscription, but can still delete", async () => {
    setup([template('t1', 'Own')], true, false);

    await expect.element(page.getByText('Own')).toBeVisible();
    expect(page.getByTestId('project-template-rename').elements()).toHaveLength(0);
    expect(page.getByTestId('project-template-delete').elements()).toHaveLength(1);
  });

  it('renames a template', async () => {
    const { xfetch, notes } = setup([template('t1', 'Own')]);

    await page.getByTestId('project-template-rename').click();
    await page.getByRole('textbox', { name: 'Name' }).fill('Better');
    await page.getByRole('button', { name: 'Save' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/project-templates/t1', {
      method: 'PUT',
      body: { name: 'Better' },
    });
    await vi.waitFor(() => expect(notes.success).toHaveBeenCalled());
  });

  it('deletes a template after asking', async () => {
    const { xfetch } = setup([template('t1', 'Own')]);

    await page.getByTestId('project-template-delete').click();
    await page.getByRole('button', { name: 'Delete' }).last().click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/project-templates/t1', { method: 'DELETE' }),
    );
  });
});

describe('SaveProjectTemplate', () => {
  const setup = (options: { paid?: boolean; tooMany?: boolean; items?: object[] } = {}) => {
    let rejected = false;
    const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
      if (init?.method && options.tooMany && !init.body.itemIds && !rejected) {
        rejected = true;
        return fail(409, 'PROJECT_TEMPLATE_TOO_MANY_ITEMS');
      }
      if (init?.method) {
        return reply({});
      }
      if (url.includes('/items')) {
        return reply(options.items ?? []);
      }

      return reply([template('t1', 'Own'), template('t2', 'Parent kit', { inherited: true })]);
    });
    const notes = notifications();
    render(SaveProjectTemplate, {
      xfetch: xfetch as any,
      notifications: notes,
      projectId: 'p1',
      ownerPrefix: '/api/teams/t1',
      paid: options.paid ?? true,
    });

    return { xfetch, notes };
  };

  it('saves the project under a name', async () => {
    const { xfetch, notes } = setup();

    await page.getByRole('textbox', { name: 'Template name' }).fill(' Sprint kit ');
    await page.getByTestId('project-template-save-button').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/project-templates', {
      method: 'POST',
      body: { name: 'Sprint kit' },
    });
    await vi.waitFor(() => expect(notes.success).toHaveBeenCalled());
  });

  it('offers to replace the templates the owner has, not inherited ones', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByText('Own')).toBeVisible();
    expect(page.getByTestId('project-template-replace').elements()).toHaveLength(1);

    await page.getByTestId('project-template-replace').click();

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/project-templates/t1', { method: 'PUT', body: {} });
  });

  it('asks which work items to keep when there are too many, then saves them', async () => {
    const items = [
      { id: 'i1', itemKey: 'ABC-1', title: 'First' },
      { id: 'i2', itemKey: 'ABC-2', title: 'Second' },
    ];
    const { xfetch } = setup({ tooMany: true, items });

    await page.getByRole('textbox', { name: 'Template name' }).fill('Kit');
    await page.getByTestId('project-template-save-button').click();
    await expect.element(page.getByTestId('project-template-items')).toBeVisible();
    await expect.element(page.getByTestId('project-template-items-save')).toBeDisabled();

    await page.getByRole('checkbox', { name: /Second/ }).click();
    await expect.element(page.getByTestId('project-template-kept')).toHaveTextContent('1 of 100 chosen');
    await page.getByTestId('project-template-items-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/project-templates', {
        method: 'POST',
        body: { name: 'Kit', itemIds: ['i2'] },
      }),
    );
  });

  it('says a name is taken', async () => {
    const xfetch = vi.fn((url: string, init?: { method?: string }) =>
      init?.method ? fail(409, 'PROJECT_TEMPLATE_EXISTS') : reply([]),
    );
    const notes = notifications();
    render(SaveProjectTemplate, {
      xfetch: xfetch as any,
      notifications: notes,
      projectId: 'p1',
      ownerPrefix: '/api/teams/t1',
    });

    await page.getByRole('textbox', { name: 'Template name' }).fill('Kit');
    await page.getByTestId('project-template-save-button').click();

    await vi.waitFor(() => expect(notes.danger).toHaveBeenCalledWith('A template with that name already exists'));
  });

  it("doesn't offer to save without a subscription", async () => {
    setup({ paid: false });

    expect(page.getByTestId('project-template-save-button').elements()).toHaveLength(0);
  });
});
