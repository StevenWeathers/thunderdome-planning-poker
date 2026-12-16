import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import OnboardingChecklist from './OnboardingChecklist.svelte';
import OnboardingInProgress from './OnboardingInProgress.svelte';
import OnboardingTemplateForm from './OnboardingTemplateForm.svelte';
import MyOnboarding from './MyOnboarding.svelte';
import { onboardingLocation } from './onboarding';
import { user } from '../../stores';

const person = (id: string, name: string) => ({ id, name, avatar: 'identicon', gravatarHash: '', pictureUrl: '' });

const step = (id: string, text: string, extra: Record<string, any> = {}) => ({
  id,
  position: 0,
  text,
  link: '',
  dueOn: '',
  done: false,
  doneAt: null,
  doneBy: null,
  overdue: false,
  workItemId: '',
  projectId: '',
  ...extra,
});

const checklist = (extra: Record<string, any> = {}) => ({
  id: 'o1',
  teamId: 't1',
  teamName: 'Platform',
  organizationId: '',
  departmentId: '',
  title: 'First week',
  templateId: 'tp1',
  member: person('u2', 'Mia'),
  buddy: person('u3', 'Ben'),
  startedBy: person('u1', 'Sam'),
  startedAt: '2026-12-01T00:00:00Z',
  completedAt: null,
  steps: [
    step('s1', 'Read the handbook', { link: '/team/t1/wiki/p1' }),
    step('s2', 'Set up your laptop', { dueOn: '2020-01-02', overdue: true }),
  ],
  stepsTotal: 2,
  stepsDone: 0,
  stepsOverdue: 1,
  ...extra,
});

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('onboardingLocation', () => {
  it('finds the API and page of each owner', () => {
    expect(onboardingLocation({ teamId: 't1' })).toMatchObject({
      kind: 'team',
      api: '/api/teams/t1/onboarding',
      path: '/team/t1/onboarding',
    });
    expect(onboardingLocation({ organizationId: 'o1', departmentId: 'd1', teamId: 't1' }).api).toBe(
      '/api/organizations/o1/departments/d1/teams/t1/onboarding',
    );
    expect(onboardingLocation({ organizationId: 'o1', departmentId: 'd1' })).toMatchObject({
      kind: 'department',
      api: '/api/organizations/o1/departments/d1/onboarding',
      path: '/organization/o1/department/d1/onboarding',
    });
    expect(onboardingLocation({ organizationId: 'o1' })).toMatchObject({
      kind: 'organization',
      api: '/api/organizations/o1/onboarding',
    });
  });
});

describe('OnboardingChecklist', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('shows who it is for, the buddy, the progress and what is overdue', async () => {
    render(OnboardingChecklist, { onboarding: checklist() as any });

    await expect.element(page.getByRole('heading', { name: 'Mia' })).toBeVisible();
    await expect.element(page.getByTestId('onboarding-buddy')).toHaveTextContent('Buddy: Ben');
    await expect.element(page.getByTestId('onboarding-progress')).toHaveTextContent('0 of 2 steps done');
    await expect.element(page.getByTestId('onboarding-overdue-count')).toHaveTextContent('1 overdue');
    await expect.element(page.getByTestId('onboarding-step-overdue')).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Open' })).toHaveAttribute('href', '/team/t1/wiki/p1');
  });

  it('tells the buddy they are one', async () => {
    user.create({ id: 'u3', name: 'Ben', rank: 'REGISTERED' } as any);
    render(OnboardingChecklist, { onboarding: checklist() as any });

    await expect.element(page.getByTestId('onboarding-buddy')).toHaveTextContent('You are their buddy');
  });

  it('checks a step off for those who may', async () => {
    const onCheck = vi.fn();
    render(OnboardingChecklist, { onboarding: checklist() as any, canCheck: true, onCheck });

    await page.getByRole('checkbox', { name: 'Read the handbook' }).click();
    expect(onCheck).toHaveBeenCalledWith('s1', true);
  });

  it('leaves the steps be for those who may not', async () => {
    render(OnboardingChecklist, { onboarding: checklist() as any, canCheck: false });

    await expect.element(page.getByRole('checkbox', { name: 'Read the handbook' })).toBeDisabled();
  });

  it('puts back a step that is done', async () => {
    const onCheck = vi.fn();
    const onboarding = checklist({ steps: [step('s1', 'Read the handbook', { done: true })], stepsDone: 1 });
    render(OnboardingChecklist, { onboarding: onboarding as any, canCheck: true, onCheck });

    await expect.element(page.getByRole('checkbox', { name: 'Read the handbook' })).toBeChecked();
    await page.getByRole('checkbox', { name: 'Read the handbook' }).click();
    expect(onCheck).toHaveBeenCalledWith('s1', false);
  });

  it('only offers removing to those who may', async () => {
    render(OnboardingChecklist, { onboarding: checklist() as any, canRemove: false });

    expect(page.getByTestId('onboarding-remove').query()).toBeNull();
  });
});

describe('OnboardingInProgress', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  const setup = (props: Record<string, any> = {}, list: unknown[] = [checklist()]) => {
    const xfetch = vi.fn((_url: string, _init?: any) => respond(list));
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(OnboardingInProgress, {
      xfetch: xfetch as any,
      notifications: notifications as any,
      teamApi: '/api/teams/t1',
      templates: [{ id: 'tp1', name: 'First week', steps: [], scope: 'team', autoStart: false }] as any,
      canManage: true,
      ...props,
    });

    return { xfetch, notifications };
  };

  it('lists the checklists with how many are overdue', async () => {
    const { xfetch } = setup();

    await expect.element(page.getByTestId('onboarding-checklist')).toBeVisible();
    await expect.element(page.getByTestId('onboarding-summary')).toHaveTextContent('In progress: 1. Overdue steps: 1.');
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/onboarding');
  });

  it('checks a step through the API and shows the result', async () => {
    const { xfetch } = setup();
    xfetch.mockImplementation((_url: string, init?: any) =>
      respond(
        init?.method === 'PUT'
          ? checklist({ steps: [step('s1', 'Read the handbook', { done: true }), step('s2', 'x')], stepsDone: 1 })
          : [checklist()],
      ),
    );
    await page.getByRole('checkbox', { name: 'Read the handbook' }).first().click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/onboarding/o1/steps/s1', {
        method: 'PUT',
        body: { done: true },
      }),
    );
  });

  it('lets a member who is not the new member or buddy only read', async () => {
    user.create({ id: 'u9', name: 'Zed', rank: 'REGISTERED' } as any);
    setup({ canManage: false });

    await expect.element(page.getByRole('checkbox', { name: 'Read the handbook' })).toBeDisabled();
    expect(page.getByTestId('onboarding-start').query()).toBeNull();
  });

  it('asks for a template before one can be started', async () => {
    setup({ templates: [] }, []);

    await expect.element(page.getByText('Add a template below to start a checklist for a new member.')).toBeVisible();
    await expect.element(page.getByTestId('onboarding-start')).toBeDisabled();
  });

  it('starts a checklist for a member with a buddy', async () => {
    const { xfetch } = setup();
    xfetch.mockImplementation((url: string, init?: any) => {
      if (url.endsWith('/users?limit=100&offset=0')) {
        return respond([person('u2', 'Mia'), person('u3', 'Ben')]);
      }
      return respond(init?.method === 'POST' ? checklist() : []);
    });

    await page.getByTestId('onboarding-start').click();
    await page.getByLabelText('New member').selectOptions('u2');
    await page.getByLabelText('Buddy').selectOptions('u3');
    await page.getByTestId('onboarding-start-submit').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/onboarding', {
        method: 'POST',
        body: { templateId: 'tp1', userId: 'u2', buddyId: 'u3', projectId: '' },
      }),
    );
  });
});

describe('OnboardingTemplateForm', () => {
  const setup = (template: unknown = null) => {
    const xfetch = vi.fn((_url: string, _init?: any) => respond({}));
    const handleSaved = vi.fn();
    render(OnboardingTemplateForm, {
      template: template as any,
      api: '/api/teams/t1/onboarding',
      xfetch: xfetch as any,
      notifications: { success: vi.fn(), danger: vi.fn() } as any,
      handleSaved,
    });

    return { xfetch, handleSaved };
  };

  it('makes a template of steps with a link and a due offset', async () => {
    const { xfetch, handleSaved } = setup();

    await page.getByLabelText('Name', { exact: true }).fill('First week');
    await page.getByTestId('onboarding-step-add').click();
    await page.getByLabelText('Step 1', { exact: true }).fill('Read the handbook');
    await page.getByLabelText('Link of step 1').fill('/wiki/handbook');
    await page.getByLabelText('Days until step 1 is due').fill('3');
    await page.getByTestId('onboarding-template-save').click();

    await vi.waitFor(() => expect(handleSaved).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/onboarding/templates', {
      method: 'POST',
      body: {
        name: 'First week',
        description: '',
        autoStart: false,
        steps: [{ id: '', text: 'Read the handbook', link: '/wiki/handbook', dueOffsetDays: 3 }],
      },
    });
  });

  it('cannot be saved without a name or with an empty step', async () => {
    setup();

    await expect.element(page.getByTestId('onboarding-template-save')).toBeDisabled();
    await page.getByLabelText('Name', { exact: true }).fill('First week');
    await expect.element(page.getByTestId('onboarding-template-save')).toBeEnabled();
    await page.getByTestId('onboarding-step-add').click();
    await expect.element(page.getByTestId('onboarding-template-save')).toBeDisabled();
  });

  it('changes a template, keeping the step IDs and moving a step', async () => {
    const { xfetch, handleSaved } = setup({
      id: 'tp1',
      name: 'First week',
      description: '',
      autoStart: true,
      scope: 'team',
      steps: [
        { id: 'a', text: 'One', link: '', dueOffsetDays: 0 },
        { id: 'b', text: 'Two', link: '', dueOffsetDays: 2 },
      ],
    });

    await page.getByRole('button', { name: 'Move step 2 up' }).click();
    await page.getByTestId('onboarding-template-save').click();

    await vi.waitFor(() => expect(handleSaved).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith(
      '/api/teams/t1/onboarding/templates/tp1',
      expect.objectContaining({
        method: 'PUT',
        body: expect.objectContaining({
          autoStart: true,
          steps: [
            { id: 'b', text: 'Two', link: '', dueOffsetDays: 2 },
            { id: 'a', text: 'One', link: '', dueOffsetDays: 0 },
          ],
        }),
      }),
    );
  });

  it('removes a step', async () => {
    setup({
      id: 'tp1',
      name: 'x',
      description: '',
      autoStart: false,
      scope: 'team',
      steps: [{ id: 'a', text: 'One', link: '', dueOffsetDays: 0 }],
    });

    await page.getByRole('button', { name: 'Remove step 1' }).click();
    expect(page.getByTestId('onboarding-template-step').query()).toBeNull();
  });
});

describe('MyOnboarding', () => {
  beforeEach(() => {
    user.create({ id: 'u2', name: 'Mia', rank: 'REGISTERED' } as any);
  });

  it('shows what is left of the onboarding of the person, across teams', async () => {
    const xfetch = vi.fn(() => respond([checklist()]));
    render(MyOnboarding, { xfetch: xfetch as any, notifications: { success: vi.fn(), danger: vi.fn() } as any });

    await expect.element(page.getByTestId('my-onboarding')).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Platform' })).toHaveAttribute('href', '/team/t1/onboarding');
    expect(xfetch).toHaveBeenCalledWith('/api/users/u2/onboarding');
  });

  it('is left out when there is no onboarding', async () => {
    const xfetch = vi.fn(() => respond([]));
    render(MyOnboarding, { xfetch: xfetch as any, notifications: { success: vi.fn(), danger: vi.fn() } as any });
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());

    expect(page.getByTestId('my-onboarding').query()).toBeNull();
  });

  it('checks a step through the team of the checklist', async () => {
    const xfetch = vi.fn((_url: string, init?: any) => respond(init?.method === 'PUT' ? checklist() : [checklist()]));
    render(MyOnboarding, { xfetch: xfetch as any, notifications: { success: vi.fn(), danger: vi.fn() } as any });

    await userEvent.click(page.getByRole('checkbox', { name: 'Set up your laptop' }));
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/onboarding/o1/steps/s2', {
        method: 'PUT',
        body: { done: true },
      }),
    );
  });
});
