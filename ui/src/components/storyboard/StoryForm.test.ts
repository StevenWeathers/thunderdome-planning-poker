import { beforeEach, describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryForm from './StoryForm.svelte';
import StoryFormHarness from './StoryFormHarness.test.svelte';
import { AppConfig } from '../../config';

describe('StoryForm story points', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };

  const renderForm = (props: { points?: string; pointValues?: string[] }) => {
    const sendSocketEvent = vi.fn();
    const { container } = render(StoryForm, {
      notifications,
      sendSocketEvent,
      story: { ...story, points: props.points ?? '' },
      pointValues: props.pointValues,
    });
    return { sendSocketEvent, field: () => container.querySelector('[name="storyPoints"]') as HTMLSelectElement };
  };

  const optionValues = (select: HTMLSelectElement) => Array.from(select.options).map(option => option.value);

  it('uses a free text input without a point scale', async () => {
    const { field } = renderForm({ points: '4' });

    await vi.waitFor(() => expect(field().tagName).toBe('INPUT'));
    await expect.element(field()).toHaveValue('4');
  });

  it('selects points from the point scale', async () => {
    const { field, sendSocketEvent } = renderForm({ pointValues: ['S', 'M', 'L'] });

    await vi.waitFor(() => expect(field().tagName).toBe('SELECT'));
    expect(optionValues(field())).toEqual(['', 'S', 'M', 'L']);

    await userEvent.selectOptions(field(), 'M');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'update_story_points',
      JSON.stringify({ storyId: 'story-1', points: 'M' }),
    );
  });

  it('keeps existing points that are not in the point scale', async () => {
    const { field } = renderForm({ points: '4', pointValues: ['S', 'M'] });

    await vi.waitFor(() => expect(optionValues(field())).toEqual(['', '4', 'S', 'M']));
    await expect.element(field()).toHaveValue('4');
  });
});

describe('StoryForm layout', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };

  const renderForm = () => {
    const sendSocketEvent = vi.fn();
    const toggleStoryForm = vi.fn();
    render(StoryForm, { notifications, sendSocketEvent, toggleStoryForm, story });
    return { sendSocketEvent, toggleStoryForm };
  };

  it('shows no stray markup as text', async () => {
    renderForm();

    await expect.element(page.getByTestId('story-discussion')).toBeVisible();
    expect(document.body.textContent).not.toContain('/>');
  });

  it('shows all fields and the discussion without further clicks', async () => {
    renderForm();

    await expect.element(page.getByLabelText('Story Points')).toBeVisible();
    await expect.element(page.getByLabelText('Story Link')).toBeVisible();
    await expect.element(page.getByTestId('story-actions')).toBeVisible();
    await expect.element(page.getByTestId('story-discussion')).toBeVisible();
  });

  it('starts the description from the story template on request', async () => {
    const { sendSocketEvent } = renderForm();

    await userEvent.click(page.getByTestId('story-template-use'));

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'update_story_content',
      JSON.stringify({
        storyId: 'story-1',
        content: '<p>As a [persona],</p><p>I want [what you need],</p><p>so that [the benefit].</p>',
      }),
    );
  });

  it('sets the story status from the status field', async () => {
    const { sendSocketEvent } = renderForm();
    const field = page.getByLabelText('Story Status');

    await expect.element(field).toHaveValue('todo');
    await userEvent.selectOptions(field, 'In progress');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'update_story_status',
      JSON.stringify({ storyId: 'story-1', status: 'in_progress' }),
    );
  });

  it('deletes the story only after confirmation', async () => {
    const { sendSocketEvent, toggleStoryForm } = renderForm();
    sendSocketEvent.mockClear();

    await userEvent.click(page.getByTestId('story-actions'));
    await userEvent.click(page.getByRole('button', { name: 'Delete Story' }));
    expect(sendSocketEvent).not.toHaveBeenCalled();

    await userEvent.click(page.getByTestId('confirm-cancel'));
    expect(sendSocketEvent).not.toHaveBeenCalled();

    await userEvent.click(page.getByTestId('story-actions'));
    await userEvent.click(page.getByRole('button', { name: 'Delete Story' }));
    await userEvent.click(page.getByTestId('confirm-confirm'));

    expect(sendSocketEvent).toHaveBeenCalledWith('delete_story', 'story-1');
    expect(toggleStoryForm).toHaveBeenCalled();
  });
});

describe('StoryForm description editor', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };

  const lastContent = (sendSocketEvent: ReturnType<typeof vi.fn>) => {
    const calls = sendSocketEvent.mock.calls.filter(([event]) => event === 'update_story_content');
    const container = document.createElement('div');
    container.innerHTML = JSON.parse(calls.at(-1)?.[1] ?? '{"content":""}').content;

    return container;
  };

  it('sends what is written in the description', async () => {
    const sendSocketEvent = vi.fn();
    render(StoryForm, { notifications, sendSocketEvent, story });

    await userEvent.click(page.getByRole('textbox', { name: 'Enter story content' }));
    await userEvent.keyboard('As a user');

    await vi.waitFor(() => expect(lastContent(sendSocketEvent).querySelector('p')?.textContent).toBe('As a user'));
  });

  it('keeps the formatting of a description written in the old editor', async () => {
    const sendSocketEvent = vi.fn();
    const content = '<p class="ql-align-right">Notes</p><ol><li>a</li><li class="ql-indent-1">b</li></ol>';
    render(StoryForm, { notifications, sendSocketEvent, story: { ...story, content } });
    const textbox = page.getByRole('textbox', { name: 'Enter story content' });
    await expect.element(textbox.getByText('Notes')).toBeVisible();
    // loading is not a change
    expect(sendSocketEvent).not.toHaveBeenCalledWith('update_story_content', expect.anything());

    await userEvent.click(textbox.getByText('Notes'));
    await userEvent.keyboard('{End}!');

    await vi.waitFor(() => expect(lastContent(sendSocketEvent).querySelector('p')?.textContent).toBe('Notes!'));
    const saved = lastContent(sendSocketEvent);
    expect(saved.querySelector<HTMLElement>('p')?.style.textAlign).toBe('right');
    expect(saved.querySelector('ol ol li')?.textContent).toBe('b');
  });
});

describe('StoryForm project statuses', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    status_id: null,
    notes: [],
    sort_order: 'a',
    comments: [],
  };
  const status = (id: string, name: string, category: string, over: object = {}) => ({
    id,
    name,
    key: id,
    isGlobal: false,
    color: 'blue',
    sortOrder: 0,
    category,
    hidden: false,
    ...over,
  });
  const options = {
    statuses: [
      status('s-done', 'Shipped', 'done', { sortOrder: 3 }),
      status('s-review', 'In QA', 'in_progress', { sortOrder: 2 }),
      status('s-old', 'Retired', 'todo', { sortOrder: 1, hidden: true }),
      status('s-new', 'Triage', 'todo', { sortOrder: 0 }),
    ],
  };
  const optionLabels = (field: ReturnType<typeof page.getByLabelText>) =>
    Array.from((field.element() as HTMLSelectElement).options).map(option => option.text);

  // the issue links below the form read the session too, so only the project's options are answered specially
  const answering = (projectOptions?: object) =>
    vi.fn((path: string) => {
      if (!path.includes('item-options')) {
        return Promise.resolve({ json: () => Promise.resolve({ data: [] }) });
      }
      return projectOptions
        ? Promise.resolve({ json: () => Promise.resolve({ data: projectOptions }) })
        : Promise.reject([new Error(), { status: 403 }]);
    });

  const renderForm = (xfetch: any, over: object = {}) => {
    const sendSocketEvent = vi.fn();
    render(StoryFormHarness, { notifications, sendSocketEvent, xfetch, story, projectId: 'project-1', ...over });
    return { sendSocketEvent };
  };

  beforeEach(() => {
    (AppConfig as any).FeatureProject = true;
  });

  it("offers the statuses of the storyboard's project in their order", async () => {
    const xfetch = answering(options);
    const { sendSocketEvent } = renderForm(xfetch);
    const field = page.getByLabelText('Story Status');

    await vi.waitFor(() => expect(optionLabels(field)).toEqual(['To do', 'Triage', 'In QA', 'Shipped']));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/project-1/item-options');

    await userEvent.selectOptions(field, 'In QA');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'update_story_status',
      JSON.stringify({ storyId: 'story-1', statusId: 's-review' }),
    );
  });

  it('shows the project status the story was given', async () => {
    const xfetch = answering(options);
    renderForm(xfetch, { story: { ...story, status: 'done', status_id: 's-done' } });

    await expect.element(page.getByLabelText('Story Status')).toHaveValue('s-done');
  });

  it('keeps a status the project has hidden since', async () => {
    const xfetch = answering(options);
    renderForm(xfetch, { story: { ...story, status: 'todo', status_id: 's-old' } });
    const field = page.getByLabelText('Story Status');

    await vi.waitFor(() => expect(optionLabels(field)).toContain('Triage'));
    await expect.element(field).toHaveValue('s-old');
    expect(optionLabels(field)[0]).toBe('To do');
  });

  it('offers the default statuses when the project can not be read', async () => {
    const xfetch = answering(undefined);
    const { sendSocketEvent } = renderForm(xfetch);
    const field = page.getByLabelText('Story Status');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(optionLabels(field)).toEqual(['To do', 'In progress', 'Done']);

    await userEvent.selectOptions(field, 'Done');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'update_story_status',
      JSON.stringify({ storyId: 'story-1', status: 'done' }),
    );
  });

  it('offers the default statuses without a project', async () => {
    const xfetch = answering(options);
    renderForm(xfetch, { projectId: '' });

    expect(optionLabels(page.getByLabelText('Story Status'))).toEqual(['To do', 'In progress', 'Done']);
    expect(xfetch).not.toHaveBeenCalledWith(expect.stringContaining('item-options'));
  });
});

describe('StoryForm release', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    release_id: null,
    sort_order: 'a',
    comments: [],
  };
  const releases = [
    { id: 'r1', name: 'MVP', description: '', targetDate: '', sortOrder: 'a0' },
    { id: 'r2', name: 'Later', description: '', targetDate: '', sortOrder: 'a1' },
  ];
  const xfetch = vi.fn((_path: string) => Promise.resolve({ json: () => Promise.resolve({ data: [] }) }));
  const optionLabels = (field: ReturnType<typeof page.getByLabelText>) =>
    Array.from((field.element() as HTMLSelectElement).options).map(option => option.text);

  const renderForm = (over: object = {}) => {
    const sendSocketEvent = vi.fn();
    render(StoryFormHarness, { notifications, sendSocketEvent, xfetch, story, releases, projectId: '', ...over });
    return { sendSocketEvent };
  };

  it('schedules the story into a release', async () => {
    const { sendSocketEvent } = renderForm();
    const field = page.getByLabelText('Release');

    expect(optionLabels(field)).toEqual(['Unscheduled', 'MVP', 'Later']);
    await expect.element(field).toHaveValue('');

    await userEvent.selectOptions(field, 'Later');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'assign_story_release',
      JSON.stringify({ storyId: 'story-1', releaseId: 'r2' }),
    );
  });

  it('shows the release the story is in, and unschedules it', async () => {
    const { sendSocketEvent } = renderForm({ story: { ...story, release_id: 'r1' } });
    const field = page.getByLabelText('Release');

    await expect.element(field).toHaveValue('r1');
    await userEvent.selectOptions(field, 'Unscheduled');

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'assign_story_release',
      JSON.stringify({ storyId: 'story-1', releaseId: '' }),
    );
  });

  it('offers no release when the storyboard has none', async () => {
    renderForm({ releases: [] });

    await expect.element(page.getByLabelText('Story Status')).toBeVisible();
    expect(page.getByLabelText('Release').query()).toBeNull();
  });
});

describe('StoryForm story data', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };
  const xfetch = vi.fn((_path: string) => Promise.resolve({ json: () => Promise.resolve({ data: [] }) }));

  it('has a place for the people, labels, criteria, dependencies and notes of a story', async () => {
    const sendSocketEvent = vi.fn();
    render(StoryFormHarness, { notifications, sendSocketEvent, xfetch, story, projectId: '' });

    await expect.element(page.getByLabelText('Assignee')).toBeInTheDocument();
    await expect.element(page.getByLabelText('Due date')).toBeInTheDocument();
    await expect.element(page.getByTestId('story-labels')).toBeInTheDocument();
    await expect.element(page.getByTestId('story-criteria-section')).toBeInTheDocument();
    await expect.element(page.getByTestId('story-dependencies-section')).toBeInTheDocument();
    await expect.element(page.getByTestId('story-notes-section')).toBeInTheDocument();
  });

  it('asks the server for the files of the story when attachments are on', async () => {
    (AppConfig as any).FeatureStoryboardAttachments = true;
    const sendSocketEvent = vi.fn();
    try {
      render(StoryFormHarness, { notifications, sendSocketEvent, xfetch, story, projectId: '' });

      await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/storyboards/sb1/stories/story-1/attachments'));
    } finally {
      (AppConfig as any).FeatureStoryboardAttachments = false;
    }
  });

  it("offers to edit and delete others' comments only to one who moderates them", async () => {
    const commented = {
      ...story,
      comments: [
        {
          id: 'comment-1',
          story_id: 'story-1',
          user_id: 'someone-else',
          comment: '<p>Mine to keep</p>',
          created_date: new Date().toISOString(),
          updated_date: new Date().toISOString(),
          reactions: [],
        },
      ],
    };
    const discussion = page.getByTestId('story-discussion');

    const reader = render(StoryFormHarness, {
      notifications,
      sendSocketEvent: vi.fn(),
      xfetch,
      story: commented,
      projectId: '',
    });
    await expect.element(discussion.getByText('Mine to keep')).toBeVisible();
    expect(discussion.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(0);
    reader.unmount();

    render(StoryFormHarness, {
      notifications,
      sendSocketEvent: vi.fn(),
      xfetch,
      story: commented,
      projectId: '',
      moderatesComments: true,
    });
    await expect.element(discussion.getByRole('button', { name: 'Edit' })).toBeVisible();
    await expect.element(discussion.getByRole('button', { name: 'Delete' })).toBeVisible();
  });

  it('copies a link that opens the story', async () => {
    const writeText = vi.fn(() => Promise.resolve());
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
    const success = vi.fn();
    render(StoryFormHarness, {
      notifications: { ...notifications, success },
      sendSocketEvent: vi.fn(),
      xfetch,
      story,
      projectId: '',
    });

    await userEvent.click(page.getByTestId('story-copy-link'));

    await vi.waitFor(() =>
      expect(writeText).toHaveBeenCalledWith(`${window.location.origin}/storyboard/sb1?story=story-1`),
    );
    expect(success).toHaveBeenCalledWith('The link was copied.');
  });
});

describe('StoryForm in a workshop', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };

  it('lets the others see that the story is open while it is, and not once it is closed', async () => {
    const sendSocketEvent = vi.fn();
    const { unmount } = render(StoryForm, { notifications, sendSocketEvent, story });

    expect(sendSocketEvent).toHaveBeenCalledWith(
      'editing_story',
      JSON.stringify({ storyId: 'story-1', editing: true }),
    );

    unmount();

    expect(sendSocketEvent).toHaveBeenLastCalledWith(
      'editing_story',
      JSON.stringify({ storyId: 'story-1', editing: false }),
    );
  });
});

describe('StoryForm links', () => {
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() } as any;
  const story = {
    id: 'story-1',
    name: 'Story',
    content: '',
    color: 'gray',
    points: '',
    closed: false,
    link: '',
    status: 'todo',
    notes: [],
    sort_order: 'a',
    comments: [],
  };
  const xfetch = vi.fn((path: string) =>
    Promise.resolve({
      json: () => Promise.resolve({ data: path.endsWith('/links') ? { links: [], restricted: 0 } : [] }),
    }),
  );

  beforeEach(() => xfetch.mockClear());

  it('offers to link to the story those who may edit it', async () => {
    (AppConfig as any).FeatureDiagram = true;
    try {
      render(StoryFormHarness, { notifications, sendSocketEvent: vi.fn(), xfetch, story, projectId: '' });

      await expect.element(page.getByTestId('session-link')).toBeVisible();
      expect(xfetch).toHaveBeenCalledWith('/api/storyboards/sb1/stories/story-1/links');
    } finally {
      (AppConfig as any).FeatureDiagram = false;
    }
  });

  it('has no links when nothing that can be linked is on', async () => {
    render(StoryFormHarness, { notifications, sendSocketEvent: vi.fn(), xfetch, story, projectId: '' });

    await expect.element(page.getByTestId('story-criteria-section')).toBeInTheDocument();
    await expect.element(page.getByTestId('session-links')).not.toBeInTheDocument();
    expect(xfetch).not.toHaveBeenCalledWith('/api/storyboards/sb1/stories/story-1/links');
  });
});
