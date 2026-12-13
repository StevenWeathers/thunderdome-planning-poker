import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import ImportMapping from './ImportMapping.svelte';
import { AppConfig } from '../../../config';
import type { ProjectImport } from '../../../types/projectimport';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const failure = (error: string) => Promise.reject([new Error(), { json: () => Promise.resolve({ error }) }]);

const lookup = (id: string, name: string, extra = {}) => ({
  id,
  name,
  key: id,
  isGlobal: false,
  hierarchyLevel: 1,
  ...extra,
});

const options = {
  suggested: {
    types: { Task: 't-story', Epic: 't-epic' },
    statuses: { Backlog: 's-todo', Closed: '' },
    priorities: { High: 'p-high', Highest: '' },
    people: { a: 'user-ada' },
  },
  saved: null,
  types: [lookup('t-epic', 'Epic', { hierarchyLevel: 0 }), lookup('t-story', 'Story')],
  statuses: [lookup('s-todo', 'To do'), lookup('s-done', 'Done')],
  priorities: [lookup('p-high', 'High'), lookup('p-low', 'Low')],
  canCreate: false,
  users: [
    { id: 'user-ada', name: 'Ada' },
    { id: 'user-bob', name: 'Bob' },
  ],
};

const imported = (change: Partial<ProjectImport> = {}): ProjectImport => ({
  id: 'i1',
  projectId: 'p1',
  containerKey: 'ABC',
  state: 'ready',
  reason: '',
  scanned: 7,
  mapping: null,
  progress: null,
  summary: {
    total: 7,
    truncated: false,
    types: [
      { name: 'Task', count: 5 },
      { name: 'Epic', count: 2 },
    ],
    statuses: [
      { name: 'Backlog', count: 6, category: 'todo' },
      { name: 'Closed', count: 1, category: 'done' },
    ],
    priorities: [
      { name: 'High', count: 3 },
      { name: 'Highest', count: 1 },
    ],
    people: [{ id: 'a', name: 'Ada Lovelace', email: 'ada@example.com', count: 4 }],
    findings: [
      { code: 'TITLE_CUT', count: 2 },
      { code: 'HIERARCHY_TOO_DEEP', count: 1 },
    ],
  },
  ...change,
});

const base = '/api/projects/p1/imports/i1';

function setup(
  answers: Record<string, () => Promise<unknown>> = {},
  projectImport = imported(),
  changeOptions: Partial<typeof options> = {},
) {
  const xfetch = vi.fn((url: string, init?: { method?: string }) => {
    const key = `${init?.method ?? 'GET'} ${url}`;
    if (answers[key]) return answers[key]();
    if (key === `GET ${base}/mapping`) return json({ ...options, ...changeOptions });
    if (key === `PUT ${base}/mapping`) return json({ create: 7, parentDropped: 1, peopleMatched: 1, peopleAsText: 0 });
    return json(null);
  });
  const props = {
    projectId: 'p1',
    projectImport,
    onrun: vi.fn(),
    oncancel: vi.fn(),
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  };
  render(ImportMapping, props);

  return { xfetch, ...props };
}

const calls = (xfetch: ReturnType<typeof vi.fn>, method: string) =>
  (xfetch.mock.calls as any[]).filter(call => call[1]?.method === method);

describe('ImportMapping', () => {
  it('starts from the suggested match, which every choice can change', async () => {
    setup();

    await expect.element(page.getByTestId('map-type-Task')).toHaveValue('t-story');
    await expect.element(page.getByTestId('map-status-Backlog')).toHaveValue('s-todo');
    await expect.element(page.getByTestId('map-priority-High')).toHaveValue('p-high');
    await expect.element(page.getByTestId('map-person-a')).toHaveValue('user-ada');
    // no suggestion is a choice still to be made
    await expect.element(page.getByTestId('map-status-Closed')).toHaveValue('');
  });

  it('says what changes to fit, and how many issues there are', async () => {
    setup();

    await expect.element(page.getByText('Found 7 issues in ABC.', { exact: false })).toBeInTheDocument();
    await expect.element(page.getByTestId('import-findings')).toHaveTextContent('2 titles are over 255 characters');
    await expect.element(page.getByTestId('import-findings')).toHaveTextContent('1 issues are nested deeper');
  });

  it('can not be previewed until every type and status has a match', async () => {
    setup();
    await expect.element(page.getByTestId('map-status-Closed')).toBeInTheDocument();

    await expect.element(page.getByTestId('import-preview-button')).toBeDisabled();
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');

    await expect.element(page.getByTestId('import-preview-button')).toBeEnabled();
  });

  it('previews what was chosen, and imports only after that', async () => {
    const { xfetch, onrun } = setup();
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');
    await expect.element(page.getByTestId('import-run')).toBeDisabled();

    await userEvent.click(page.getByTestId('import-preview-button'));

    await expect.element(page.getByTestId('import-preview')).toHaveTextContent('7 work items will be made.');
    await expect
      .element(page.getByTestId('import-preview'))
      .toHaveTextContent('1 issues can not stay under their parent');
    expect(calls(xfetch, 'PUT')[0][1].body).toEqual({
      types: { Task: 't-story', Epic: 't-epic' },
      statuses: { Backlog: 's-todo', Closed: 's-done' },
      priorities: { High: 'p-high', Highest: '' },
      people: { a: 'user-ada' },
      fields: {},
      includeAttachments: false,
      includeArchived: false,
    });

    await userEvent.click(page.getByTestId('import-run'));

    await vi.waitFor(() => expect(onrun).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith(`${base}/run`, { method: 'POST' });
  });

  it('asks for a new preview when a choice is changed', async () => {
    setup();
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');
    await userEvent.click(page.getByTestId('import-preview-button'));
    await expect.element(page.getByTestId('import-run')).toBeEnabled();

    await userEvent.selectOptions(page.getByTestId('map-person-a'), 'user-bob');

    expect(page.getByTestId('import-preview').query()).toBeNull();
    await expect.element(page.getByTestId('import-run')).toBeDisabled();
  });

  it('shows the choices made before, rather than the suggestion', async () => {
    setup({}, imported(), {
      saved: {
        types: { Task: 't-epic', Epic: 't-epic' },
        statuses: { Backlog: 's-done', Closed: 's-done' },
        priorities: {},
        people: {},
      },
    });

    await expect.element(page.getByTestId('map-type-Task')).toHaveValue('t-epic');
    await expect.element(page.getByTestId('map-person-a')).toHaveValue('');
  });

  it('keeps people as names when no user is chosen, and offers no priorities that issues do not use', async () => {
    setup({}, imported({ summary: { ...imported().summary!, priorities: [], people: [] } }));

    await expect.element(page.getByTestId('map-type-Task')).toBeInTheDocument();
    expect(page.getByTestId('map-person-a').query()).toBeNull();
    expect(page.getByTestId('map-priority-High').query()).toBeNull();
  });

  it('warns when the project has more issues than are read', async () => {
    setup({}, imported({ summary: { ...imported().summary!, truncated: true } }));

    await expect.element(page.getByTestId('import-truncated')).toBeInTheDocument();
  });

  it('offers to make what the project lacks only to those who may', async () => {
    setup();

    await expect.element(page.getByTestId('map-type-Task')).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Make "Task" a new type' }).query()).toBeNull();
    expect(page.getByRole('option', { name: 'Make "Closed" a new status' }).query()).toBeNull();
  });

  it('offers to make a type, status or priority, but not an epic, a sub-task or what exists', async () => {
    const summary = imported().summary!;
    setup(
      {},
      imported({
        summary: {
          ...summary,
          types: [...summary.types, { name: 'Sub-task', count: 1, isSubTask: true }, { name: 'Story', count: 1 }],
        },
      }),
      {
        canCreate: true,
        suggested: {
          ...options.suggested,
          types: { Task: 't-story', Epic: 't-epic', 'Sub-task': 't-story', Story: 't-story' },
        },
      },
    );

    await expect.element(page.getByRole('option', { name: 'Make "Task" a new type' })).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Make "Closed" a new status' })).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Make "Highest" a new priority' })).toBeInTheDocument();
    // an epic and a sub-task are matched to the project's own, and a Story it already has needs nothing made
    expect(page.getByRole('option', { name: 'Make "Epic" a new type' }).query()).toBeNull();
    expect(page.getByRole('option', { name: 'Make "Sub-task" a new type' }).query()).toBeNull();
    expect(page.getByRole('option', { name: 'Make "Story" a new type' }).query()).toBeNull();
    // nor one for a status or priority the project has by that name
    expect(page.getByRole('option', { name: 'Make "High" a new priority' }).query()).toBeNull();
  });

  it('sends what is to be made, and says what will be', async () => {
    const { xfetch } = setup(
      {
        [`PUT ${base}/mapping`]: () =>
          json({
            create: 7,
            parentDropped: 0,
            peopleMatched: 1,
            peopleAsText: 0,
            newTypes: 1,
            newStatuses: 1,
            newPriorities: 0,
          }),
      },
      imported(),
      { canCreate: true },
    );
    await expect.element(page.getByRole('option', { name: 'Make "Closed" a new status' })).toBeInTheDocument();
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 'create');
    await userEvent.selectOptions(page.getByTestId('map-type-Task'), 'create');

    await userEvent.click(page.getByTestId('import-preview-button'));

    await expect
      .element(page.getByTestId('import-preview-made'))
      .toHaveTextContent('1 types, 1 statuses and 0 priorities will be made');
    expect(calls(xfetch, 'PUT')[0][1].body).toEqual(
      expect.objectContaining({
        statuses: { Backlog: 's-todo', Closed: 'create' },
        types: { Task: 'create', Epic: 't-epic' },
      }),
    );
  });

  it('says so when making them is not allowed', async () => {
    const { notifications } = setup({ [`POST ${base}/run`]: () => failure('IMPORT_CREATE_FORBIDDEN') }, imported(), {
      canCreate: true,
    });
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 'create');
    await userEvent.click(page.getByTestId('import-preview-button'));
    await userEvent.click(page.getByTestId('import-run'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        expect.stringContaining('needs you to administer the team or organization'),
      ),
    );
  });

  it('says how many comments will be added, and what is left out of them', async () => {
    const summary = imported().summary!;
    setup(
      {
        [`PUT ${base}/mapping`]: () =>
          json({
            create: 7,
            comments: 12,
            parentDropped: 0,
            peopleMatched: 1,
            peopleAsText: 0,
            newTypes: 0,
            newStatuses: 0,
            newPriorities: 0,
          }),
      },
      imported({
        summary: {
          ...summary,
          comments: 12,
          findings: [
            { code: 'COMMENTS_RESTRICTED', count: 4 },
            { code: 'COMMENTS_OVER', count: 2 },
          ],
        },
      }),
    );

    await expect
      .element(page.getByTestId('import-findings'))
      .toHaveTextContent('4 comments were visible to only some people in Jira');
    await expect
      .element(page.getByTestId('import-findings'))
      .toHaveTextContent('2 comments are left out for being past the first 500');
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');
    await userEvent.click(page.getByTestId('import-preview-button'));

    await expect.element(page.getByTestId('import-preview-comments')).toHaveTextContent('12 comments will be added.');
  });

  it('says nothing of comments when there are none', async () => {
    setup();
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');
    await userEvent.click(page.getByTestId('import-preview-button'));
    await expect.element(page.getByTestId('import-preview')).toBeInTheDocument();

    expect(page.getByTestId('import-preview-comments').query()).toBeNull();
  });

  it('lists the sprints and releases that will be made, and how many are new', async () => {
    const summary = imported().summary!;
    setup(
      {
        [`PUT ${base}/mapping`]: () =>
          json({
            create: 7,
            comments: 0,
            newSprints: 1,
            newReleases: 2,
            parentDropped: 0,
            peopleMatched: 1,
            peopleAsText: 0,
            newTypes: 0,
            newStatuses: 0,
            newPriorities: 0,
          }),
      },
      imported({
        summary: {
          ...summary,
          sprints: [
            { name: 'Sprint 1', state: 'closed', count: 5 },
            { name: 'Sprint 2', state: 'active', count: 3 },
          ],
          releases: [{ name: '1.0', state: 'released', count: 4 }],
          findings: [
            { code: 'RELEASES_DROPPED', count: 2 },
            { code: 'SPRINTS_NOT_STARTED', count: 1 },
          ],
        },
      }),
    );

    await expect
      .element(page.getByTestId('import-groups'))
      .toHaveTextContent('Sprint 1 (completed, 5), Sprint 2 (running, 3)');
    await expect.element(page.getByTestId('import-groups')).toHaveTextContent('1.0 (released, 4)');
    await expect
      .element(page.getByTestId('import-findings'))
      .toHaveTextContent('2 issues are to be fixed in more than one version');
    await expect
      .element(page.getByTestId('import-findings'))
      .toHaveTextContent('1 sprints are running in Jira beside another');
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');
    await userEvent.click(page.getByTestId('import-preview-button'));

    await expect
      .element(page.getByTestId('import-preview-groups'))
      .toHaveTextContent('1 sprints and 2 releases will be made.');
  });

  it('says nothing of sprints and releases for an import that has none, or was read before they were', async () => {
    const summary = imported().summary!;
    setup({}, imported({ summary: { ...summary, sprints: null as any, releases: undefined as any } }));

    await expect.element(page.getByTestId('map-type-Task')).toBeInTheDocument();
    expect(page.getByTestId('import-groups').query()).toBeNull();
  });

  it('can be cancelled', async () => {
    const { oncancel } = setup();

    await userEvent.click(page.getByTestId('import-cancel'));

    expect(oncancel).toHaveBeenCalled();
  });

  it('says why a save was refused, and does not go on', async () => {
    const { notifications } = setup({ [`PUT ${base}/mapping`]: () => failure('IMPORT_MAPPING_INVALID') });
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');

    await userEvent.click(page.getByTestId('import-preview-button'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('Some choices are missing')),
    );
    expect(page.getByTestId('import-preview').query()).toBeNull();
  });
});

describe('ImportMapping attachments', () => {
  const withFiles = (change: Partial<ProjectImport> = {}) => {
    const projectImport = imported(change);
    projectImport.summary = { ...projectImport.summary!, attachments: 3, attachmentBytes: 1536 * 1024 };

    return projectImport;
  };

  afterEach(() => {
    (AppConfig as any).FeatureProjectAttachments = false;
  });

  it('offers to copy the files only where they can be kept', async () => {
    (AppConfig as any).FeatureProjectAttachments = false;
    setup({}, withFiles());

    await expect.element(page.getByTestId('map-type-Task')).toBeVisible();
    expect(page.getByTestId('import-attachments').query()).toBeNull();
  });

  it('offers nothing when the issues have no files', async () => {
    (AppConfig as any).FeatureProjectAttachments = true;
    setup();

    await expect.element(page.getByTestId('map-type-Task')).toBeVisible();
    expect(page.getByTestId('import-attachments').query()).toBeNull();
  });

  it('copies them unless told not to, and says how many and how large', async () => {
    (AppConfig as any).FeatureProjectAttachments = true;
    const { xfetch } = setup({}, withFiles());

    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');
    const box = page.getByTestId('import-include-attachments');
    await expect.element(box).toBeChecked();
    await expect.element(page.getByTestId('import-attachments')).toHaveTextContent('3 files, 1.5 MB');

    await userEvent.click(page.getByTestId('import-preview-button'));
    await vi.waitFor(() => expect(calls(xfetch, 'PUT')).toHaveLength(1));
    expect(calls(xfetch, 'PUT')[0][1].body.includeAttachments).toBe(true);

    await userEvent.click(box);
    await userEvent.click(page.getByTestId('import-preview-button'));
    await vi.waitFor(() => expect(calls(xfetch, 'PUT')).toHaveLength(2));
    expect(calls(xfetch, 'PUT')[1][1].body.includeAttachments).toBe(false);
  });

  it('keeps what was chosen before', async () => {
    (AppConfig as any).FeatureProjectAttachments = true;
    setup({}, withFiles(), { saved: { ...options.suggested, includeAttachments: false } as any });

    await expect.element(page.getByTestId('import-include-attachments')).not.toBeChecked();
  });

  it('says how many files will be copied and how many can not be', async () => {
    (AppConfig as any).FeatureProjectAttachments = true;
    setup(
      {
        [`PUT ${base}/mapping`]: () =>
          json({
            create: 7,
            attachments: 2,
            attachmentBytes: 2048,
            attachmentsLeftOut: 1,
            peopleMatched: 1,
            peopleAsText: 0,
          }),
      },
      withFiles(),
    );
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');

    await userEvent.click(page.getByTestId('import-preview-button'));

    await expect
      .element(page.getByTestId('import-preview-attachments'))
      .toHaveTextContent('2 files (2 KB) will be copied.');
    await expect.element(page.getByTestId('import-preview-attachments-left-out')).toHaveTextContent('1 files can');
  });
});

describe('ImportMapping pictures', () => {
  const withPictures = (attachments: number) => {
    const projectImport = imported();
    projectImport.summary = { ...projectImport.summary!, attachments, attachmentBytes: 2048, pictures: 4 };

    return projectImport;
  };

  afterEach(() => {
    (AppConfig as any).FeatureProjectAttachments = false;
  });

  it('offers the pictures alone when the issues have no files', async () => {
    (AppConfig as any).FeatureProjectAttachments = true;
    setup({}, withPictures(0));

    await expect.element(page.getByTestId('import-include-attachments')).toBeChecked();
    await expect
      .element(page.getByTestId('import-attachments'))
      .toHaveTextContent('Copy the pictures in descriptions and comments (4)');
    expect(page.getByTestId('import-pictures-note').query()).toBeNull();
  });

  it('says the pictures come along with the files', async () => {
    (AppConfig as any).FeatureProjectAttachments = true;
    setup({}, withPictures(3));

    await expect.element(page.getByTestId('import-attachments')).toHaveTextContent('3 files, 2 KB');
    await expect.element(page.getByTestId('import-pictures-note')).toHaveTextContent('4 pictures');
  });

  it('says how many pictures will be copied', async () => {
    (AppConfig as any).FeatureProjectAttachments = true;
    setup(
      { [`PUT ${base}/mapping`]: () => json({ create: 7, pictures: 4, peopleMatched: 0, peopleAsText: 0 }) },
      withPictures(0),
    );
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');

    await userEvent.click(page.getByTestId('import-preview-button'));

    await expect
      .element(page.getByTestId('import-preview-pictures'))
      .toHaveTextContent('4 pictures in descriptions and comments will be copied.');
  });
});

describe('ImportMapping custom fields', () => {
  const withFields = () =>
    imported({
      summary: {
        ...imported().summary!,
        fields: [
          { name: 'Customer', count: 4 },
          { name: 'Risk', count: 2 },
        ],
      },
    });
  const own = [
    { id: 'f-risk', name: 'Risk', type: 'select', options: ['Low'], sortOrder: 1 },
    { id: 'f-owner', name: 'Owner', type: 'person', options: [], sortOrder: 2 },
  ];

  it('leaves out the section when the issues have no other fields', async () => {
    setup();

    await expect.element(page.getByTestId('map-type-Task')).toBeInTheDocument();
    expect(page.getByTestId('import-fields').query()).toBeNull();
  });

  it("starts from the suggested fields, offers the project's but never a person, and skips the rest", async () => {
    setup({}, withFields(), {
      fields: own,
      suggested: { ...options.suggested, fields: { Risk: 'f-risk' } },
    } as any);

    await expect.element(page.getByTestId('map-field-Risk')).toHaveValue('f-risk');
    await expect.element(page.getByTestId('map-field-Customer')).toHaveValue('');
    const choices = page.getByTestId('map-field-Customer').element().querySelectorAll('option');
    expect([...choices].map(choice => choice.textContent)).toEqual(["Don't import", 'Risk']);
  });

  it('offers to make a text field for those who can, and sends the choice', async () => {
    const { xfetch } = setup({}, withFields(), { fields: own, canCreate: true } as any);

    await userEvent.selectOptions(page.getByTestId('map-field-Customer'), 'create');
    await userEvent.selectOptions(page.getByTestId('map-status-Closed'), 's-done');
    await userEvent.click(page.getByTestId('import-preview-button'));

    const [save] = calls(xfetch, 'PUT');
    expect(save[1].body.fields).toEqual(expect.objectContaining({ Customer: 'create' }));
  });
});

describe('ImportMapping archived cards', () => {
  const board = imported({
    containerKey: 'Product board',
    summary: {
      ...imported().summary!,
      archived: 2,
      statuses: [
        { name: 'Backlog', count: 5, category: 'todo' },
        { name: 'Old', count: 2, category: 'todo', archivedOnly: true },
      ],
    },
  });

  it('includes them unless asked not to, and needs no match for a list only they are in', async () => {
    const { xfetch } = setup({}, board);

    await expect.element(page.getByTestId('import-include-archived')).toBeChecked();
    await expect.element(page.getByTestId('map-status-Old')).toBeInTheDocument();
    await expect.element(page.getByTestId('import-preview-button')).toBeDisabled();

    await userEvent.click(page.getByTestId('import-include-archived'));

    await expect.element(page.getByTestId('map-status-Old')).not.toBeInTheDocument();
    await userEvent.click(page.getByTestId('import-preview-button'));
    await vi.waitFor(() => expect(calls(xfetch, 'PUT')).toHaveLength(1));
    expect(calls(xfetch, 'PUT')[0][1].body.includeArchived).toBe(false);
  });
});
