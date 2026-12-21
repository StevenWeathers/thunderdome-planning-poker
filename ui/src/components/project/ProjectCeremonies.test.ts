import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectCeremonies from './ProjectCeremonies.svelte';

const base = '/api/projects/p1/ceremonies';

const categories = [
  { id: 'c1', name: 'Standup', color: 'blue', sortOrder: 1, archived: false, entryCount: 0 },
  { id: 'c2', name: 'Retrospective', color: 'orange', sortOrder: 2, archived: false, entryCount: 0 },
  { id: 'c3', name: 'Old', color: 'gray', sortOrder: 3, archived: true, entryCount: 0 },
];
const people = [
  { id: 'u1', name: 'Sam' },
  { id: 'u2', name: 'Alex' },
];

const ceremony = (id: string, extra: object = {}) => ({
  id,
  projectId: 'p1',
  categoryId: 'c1',
  categoryName: 'Standup',
  categoryColor: 'blue',
  title: 'Daily standup',
  durationMinutes: 15,
  startTime: '09:00',
  timeZone: 'America/New_York',
  weekdays: [1, 2, 3, 4, 5],
  intervalWeeks: 1,
  startDate: '2026-12-01',
  endDate: '',
  active: true,
  allMembers: true,
  attendees: [],
  cancelledDates: [],
  createdAt: '',
  ...extra,
});

const occurrence = (date: string, cancelled = false) => ({
  ceremonyId: 'r1',
  date,
  startsAt: `${date}T14:00:00Z`,
  endsAt: `${date}T14:15:00Z`,
  cancelled,
});

function setup(options: { ceremonies?: object[]; occurrences?: object[]; failWith?: string; subtract?: boolean } = {}) {
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (options.failWith && init?.method) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: options.failWith }) }]);
    }
    if (url.endsWith('/ceremony-settings')) {
      return reply({ subtractFromCapacity: options.subtract ?? false });
    }
    if (url.includes('/occurrences')) {
      return reply(options.occurrences ?? []);
    }
    if (url.includes('/time-categories')) {
      return reply(categories);
    }
    if (url.includes('/assignable-users')) {
      return reply(people);
    }
    if (url.startsWith(base) && !init?.method) {
      return reply(options.ceremonies ?? []);
    }

    return reply(ceremony('r1'));
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectCeremonies, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications };
}

const posted = (xfetch: ReturnType<typeof vi.fn>, method: string) =>
  xfetch.mock.calls.find(([, init]) => init?.method === method);

describe('ProjectCeremonies', () => {
  it('says there are none and offers to add one', async () => {
    setup();

    await expect.element(page.getByText('There are no ceremonies yet.')).toBeVisible();
    await expect.element(page.getByTestId('project-ceremony-add')).toBeVisible();
  });

  it('lists each ceremony with when it is held and who is asked', async () => {
    setup({
      ceremonies: [
        ceremony('r1'),
        ceremony('r2', {
          title: 'Sprint retro',
          categoryName: 'Retrospective',
          weekdays: [4],
          intervalWeeks: 2,
          startTime: '15:00',
          allMembers: false,
          attendees: [people[0]],
          active: false,
        }),
      ],
    });

    await expect.element(page.getByTestId('project-ceremony-title').first()).toHaveTextContent('Daily standup');
    await expect.element(page.getByTestId('project-ceremony-summary').first()).toHaveTextContent('09:00');
    await expect.element(page.getByTestId('project-ceremony-summary').first()).toHaveTextContent('America/New_York');
    await expect.element(page.getByTestId('project-ceremony-summary').first()).toHaveTextContent('15m');
    await expect.element(page.getByTestId('project-ceremony-summary').nth(1)).toHaveTextContent('Every 2 weeks');
    await expect.element(page.getByText('Everyone in the project')).toBeVisible();
    await expect.element(page.getByText('1 person')).toBeVisible();
    await expect.element(page.getByTestId('project-ceremony-paused')).toBeVisible();
  });

  it('adds a daily standup, the weekdays being the start', async () => {
    const { xfetch, notifications } = setup();

    await page.getByTestId('project-ceremony-add').click();
    await page.getByLabelText('Title').fill('  Daily standup ');
    await page.getByLabelText('Duration').fill('15m');
    await page.getByLabelText('Time zone').selectOptions('America/New_York');
    await page.getByTestId('project-ceremony-save').click();

    await vi.waitFor(() => {
      const call = posted(xfetch, 'POST');
      expect(call?.[0]).toBe(base);
      expect(call?.[1].body).toMatchObject({
        categoryId: 'c1',
        title: 'Daily standup',
        durationMinutes: 15,
        startTime: '09:00',
        timeZone: 'America/New_York',
        weekdays: [1, 2, 3, 4, 5],
        intervalWeeks: 1,
        endDate: '',
        active: true,
        allMembers: true,
        attendeeIds: [],
      });
    });
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Ceremony saved.'));
  });

  it('adds a retro every other Thursday', async () => {
    const { xfetch } = setup();

    await page.getByTestId('project-ceremony-add').click();
    await page.getByLabelText('Title').fill('Sprint retro');
    await userEvent.selectOptions(page.getByLabelText('Category'), 'c2');
    await page.getByLabelText('Duration').fill('1h');
    await page.getByLabelText('Starts at').fill('15:00');
    await page.getByLabelText('Time zone').selectOptions('America/New_York');
    // Monday to Friday is the start, so these are taken off to leave Thursday
    for (const day of [1, 2, 3, 5]) {
      await page.getByTestId(`ceremony-weekday-${day}`).click();
    }
    await userEvent.selectOptions(page.getByLabelText('Repeats'), '2');
    await page.getByTestId('project-ceremony-save').click();

    await vi.waitFor(() => {
      expect(posted(xfetch, 'POST')?.[1].body).toMatchObject({
        categoryId: 'c2',
        durationMinutes: 60,
        startTime: '15:00',
        weekdays: [4],
        intervalWeeks: 2,
      });
    });
  });

  it('limits a ceremony to chosen people', async () => {
    const { xfetch } = setup();

    await page.getByTestId('project-ceremony-add').click();
    await page.getByLabelText('Title').fill('Planning');
    await page.getByLabelText('Duration').fill('1h');
    await userEvent.selectOptions(page.getByLabelText('Who is asked'), 'chosen');
    await expect.element(page.getByTestId('project-ceremony-save')).toBeDisabled();
    await page.getByLabelText('Alex').click();
    await page.getByTestId('project-ceremony-save').click();

    await vi.waitFor(() => {
      expect(posted(xfetch, 'POST')?.[1].body).toMatchObject({ allMembers: false, attendeeIds: ['u2'] });
    });
  });

  it("can't be saved without a title, a weekday or a duration within a day", async () => {
    setup();

    await page.getByTestId('project-ceremony-add').click();
    await expect.element(page.getByTestId('project-ceremony-save')).toBeDisabled();
    await page.getByLabelText('Title').fill('Standup');
    await page.getByLabelText('Duration').fill('15m');
    await expect.element(page.getByTestId('project-ceremony-save')).toBeEnabled();

    await page.getByLabelText('Duration').fill('25h');
    await expect.element(page.getByTestId('project-ceremony-save')).toBeDisabled();
    await page.getByLabelText('Duration').fill('15m');

    for (const day of [1, 2, 3, 4, 5]) {
      await page.getByTestId(`ceremony-weekday-${day}`).click();
    }
    await expect.element(page.getByTestId('project-ceremony-save')).toBeDisabled();
    await page.getByTestId('ceremony-preset-every-day').click();
    await expect.element(page.getByTestId('project-ceremony-save')).toBeEnabled();
  });

  it('pauses a ceremony', async () => {
    const { xfetch } = setup({ ceremonies: [ceremony('r1')] });

    await page.getByTestId('project-ceremony-edit').click();
    await page.getByTestId('ceremony-active').click();
    await page.getByTestId('project-ceremony-save').click();

    await vi.waitFor(() => {
      const call = posted(xfetch, 'PUT');
      expect(call?.[0]).toBe(`${base}/r1`);
      expect(call?.[1].body).toMatchObject({ active: false });
    });
  });

  it('keeps the archived category of a ceremony in its form', async () => {
    setup({ ceremonies: [ceremony('r1', { categoryId: 'c3', categoryName: 'Old' })] });

    await page.getByTestId('project-ceremony-edit').click();

    await expect.element(page.getByLabelText('Category')).toHaveValue('c3');
  });

  it('says why it was refused', async () => {
    const { notifications } = setup({ failWith: 'CEREMONY_LIMIT_REACHED' });

    await page.getByTestId('project-ceremony-add').click();
    await page.getByLabelText('Title').fill('Standup');
    await page.getByLabelText('Duration').fill('15m');
    await page.getByTestId('project-ceremony-save').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('A project can have at most 50 ceremonies.'),
    );
  });

  it('lists what is coming and calls off one day without ending the series', async () => {
    const { xfetch } = setup({
      ceremonies: [ceremony('r1')],
      occurrences: [occurrence('2026-12-24'), occurrence('2026-12-25', true)],
    });

    await page.getByTestId('project-ceremony-upcoming').click();

    await expect.element(page.getByTestId('ceremony-occurrence').first()).toBeVisible();
    await page.getByTestId('ceremony-call-off').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/r1/cancellations/2026-12-24`, { method: 'PUT' }),
    );
    await page.getByTestId('ceremony-restore').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/r1/cancellations/2026-12-25`, { method: 'DELETE' }),
    );
  });

  it('says when it is not held soon', async () => {
    setup({ ceremonies: [ceremony('r1')] });

    await page.getByTestId('project-ceremony-upcoming').click();

    await expect.element(page.getByTestId('ceremony-upcoming-none')).toBeVisible();
  });

  it('leaves ceremonies out of the sprint capacity until it is turned on', async () => {
    const { xfetch, notifications } = setup();

    await expect.element(page.getByTestId('ceremony-subtract-capacity')).not.toBeChecked();
    await page.getByTestId('ceremony-subtract-capacity').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/ceremony-settings', {
        method: 'PUT',
        body: { subtractFromCapacity: true },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Ceremony saved.'));
  });

  it('shows the setting as it is and puts it back when it could not be saved', async () => {
    const { notifications } = setup({ subtract: true, failWith: 'ANY' });

    await expect.element(page.getByTestId('ceremony-subtract-capacity')).toBeChecked();
    await page.getByTestId('ceremony-subtract-capacity').click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to save the ceremony.'));
    await expect.element(page.getByTestId('ceremony-subtract-capacity')).toBeChecked();
  });

  it('asks before deleting', async () => {
    const { xfetch } = setup({ ceremonies: [ceremony('r1')] });

    await page.getByTestId('project-ceremony-delete').click();
    await expect.element(page.getByText(/Time already logged from it stays/)).toBeVisible();
    await page.getByRole('button', { name: 'Delete' }).last().click();

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/r1`, { method: 'DELETE' }));
  });
});
