import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import SprintCapacity from './SprintCapacity.svelte';
import { user } from '../../stores';

const member = (id: string, name: string, extra: Record<string, any> = {}) => ({
  user: { id, name, avatar: 'abyss', gravatarHash: '', pictureUrl: '' },
  set: false,
  points: 0,
  hours: 0,
  daysOff: 0,
  allocationPercent: 100,
  effectivePoints: 0,
  effectiveHours: 0,
  focusPercent: 100,
  availableDays: 10,
  plannedPoints: 0,
  plannedHours: 0,
  over: false,
  ...extra,
});

const capacity = (extra: Record<string, any> = {}) => ({
  workingDays: 10,
  holidays: [],
  members: [
    member('u1', 'Sam', { set: true, points: 20, hours: 80, daysOff: 2, effectivePoints: 16, effectiveHours: 64 }),
    member('u2', 'Alex'),
  ],
  points: 16,
  hours: 64,
  plannedPoints: 13,
  averageVelocity: 14.5,
  ...extra,
});

const sprint = (state = 'planned') => ({ id: 's1', state, updatedAt: '2027-01-01T00:00:00Z' }) as any;

function setup(data: any, props: Record<string, any> = {}) {
  const xfetch = vi.fn((_url: string, _options?: any) =>
    Promise.resolve({ json: () => Promise.resolve({ data }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(SprintCapacity, { xfetch, notifications, projectPrefix: '/api/projects/p1', sprint: sprint(), ...props });

  return { xfetch, notifications };
}

describe('SprintCapacity', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('sets planned points against what the team can give', async () => {
    setup(capacity());

    const summary = page.getByTestId('capacity-summary');
    await expect.element(summary).toHaveTextContent('13 of 16 points planned');
    await expect.element(summary).toHaveTextContent('64 hours available');
    await expect.element(summary).toHaveTextContent('Average velocity: 14.5 points');
    await expect.element(summary).toHaveTextContent('10 working days');
    await expect.element(page.getByTestId('capacity-over')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('capacity-available-u1')).toHaveTextContent('16 pts / 64 h');
    await expect.element(page.getByTestId('capacity-available-u2')).toHaveTextContent('Not set');
  });

  it('warns when more is planned than can be given', async () => {
    setup(capacity({ plannedPoints: 20.5 }));

    await expect.element(page.getByTestId('capacity-over')).toHaveTextContent('Over capacity by 4.5 points');
  });

  it('shows what is planned for each person, and who is over', async () => {
    setup(
      capacity({
        members: [
          member('u1', 'Sam', {
            set: true,
            points: 20,
            effectivePoints: 6,
            availableDays: 5,
            plannedPoints: 11,
            plannedHours: 25.5,
            over: true,
          }),
          member('u2', 'Alex', { set: true, points: 10, effectivePoints: 10, plannedPoints: 4 }),
        ],
      }),
    );

    await expect.element(page.getByTestId('capacity-planned-u1')).toHaveTextContent('11 pts / 25.5 h');
    await expect.element(page.getByTestId('capacity-member-over-u1')).toBeVisible();
    await expect.element(page.getByTestId('capacity-member-over-u2')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('capacity-members-over')).toHaveTextContent('Sam');
    await expect.element(page.getByTestId('capacity-available-u1')).toHaveTextContent('5 of 10 days');
  });

  it("shows what ceremonies take per person, and that it isn't taken from the capacity", async () => {
    setup(capacity({ ceremonyHoursPerPerson: 6, ceremoniesSubtracted: false }));

    await expect.element(page.getByTestId('capacity-ceremonies')).toHaveTextContent('about 6h per person');
    await expect.element(page.getByTestId('capacity-ceremonies')).toHaveTextContent('not taken from the capacity');
  });

  it('says when the ceremonies are taken from the capacity', async () => {
    setup(capacity({ ceremonyHoursPerPerson: 6, ceremoniesSubtracted: true }));

    await expect
      .element(page.getByTestId('capacity-ceremonies'))
      .toHaveTextContent('are taken from the capacity above');
  });

  it('says nothing without ceremonies', async () => {
    setup(capacity({ ceremonyHoursPerPerson: 0 }));

    await expect.element(page.getByTestId('capacity-summary')).toBeVisible();
    await expect.element(page.getByTestId('capacity-ceremonies')).not.toBeInTheDocument();
  });

  it('lists the holidays that fall in the sprint', async () => {
    setup(capacity({ holidays: [{ id: 'h1', name: 'Founders Day', date: '2027-01-05', scope: 'team' }] }));

    await expect.element(page.getByTestId('capacity-holidays')).toHaveTextContent('Founders Day (2027-01-05)');
  });

  it('lets a member change only their own', async () => {
    setup(capacity());

    await expect.element(page.getByTestId('capacity-save-u1')).toBeVisible();
    await expect.element(page.getByTestId('capacity-save-u2')).not.toBeInTheDocument();
  });

  it('lets a manager change anyone', async () => {
    setup(capacity(), { canManage: true });

    await expect.element(page.getByTestId('capacity-save-u1')).toBeVisible();
    await expect.element(page.getByTestId('capacity-save-u2')).toBeVisible();
  });

  it('offers nothing to someone who is not listed', async () => {
    user.create({ id: 'u9', name: 'Pat', rank: 'REGISTERED' } as any);
    setup(capacity());

    await expect.element(page.getByTestId('capacity-member-u1')).toBeVisible();
    await expect.element(page.getByTestId('capacity-save-u1')).not.toBeInTheDocument();
  });

  it('saves what is entered', async () => {
    const { xfetch, notifications } = setup(capacity(), { canManage: true });

    await page.getByLabelText('Points: Alex').fill('8');
    await page.getByLabelText('Allocation %: Alex').fill('50');
    await page.getByTestId('capacity-save-u2').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints/s1/capacity/u2', {
      method: 'PUT',
      body: { points: 8, hours: 0, daysOff: 0, allocationPercent: 50 },
    });
  });

  it('keeps what is being typed when it reloads', async () => {
    let data = capacity();
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response));
    const props = { xfetch, notifications: {} as any, projectPrefix: '/api/projects/p1', canManage: true };
    const view = render(SprintCapacity, { ...props, sprint: sprint() });

    await page.getByLabelText('Points: Alex').fill('8');
    // someone else saves Sam's, and the page reloads
    data = capacity({ members: [member('u1', 'Sam', { set: true, points: 30 }), member('u2', 'Alex')] });
    await view.rerender({ ...props, sprint: { ...sprint(), updatedAt: '2027-01-02T00:00:00Z' } });

    await expect.element(page.getByLabelText('Points: Sam')).toHaveValue(30);
    await expect.element(page.getByLabelText('Points: Alex')).toHaveValue(8);
  });

  it('shows what the server kept of what was saved', async () => {
    let data = capacity();
    const xfetch = vi.fn((_url: string, options?: any) => {
      if (options?.method === 'PUT') {
        data = capacity({
          members: [member('u1', 'Sam'), member('u2', 'Alex', { set: true, allocationPercent: 51 })],
        });
      }
      return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    });
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    const props = { xfetch, notifications, projectPrefix: '/api/projects/p1', canManage: true };
    render(SprintCapacity, { ...props, sprint: sprint() });

    await page.getByLabelText('Allocation %: Alex').fill('50.6');
    await page.getByTestId('capacity-save-u2').click();

    await expect.element(page.getByLabelText('Allocation %: Alex')).toHaveValue(51);
  });

  it('clears a member who was set', async () => {
    const { xfetch } = setup(capacity(), { canManage: true });

    await page.getByTestId('capacity-clear-u1').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints/s1/capacity/u1', { method: 'DELETE' }),
    );
    await expect.element(page.getByTestId('capacity-clear-u2')).not.toBeInTheDocument();
  });

  it('is read only once the sprint is completed', async () => {
    setup(capacity(), { canManage: true, sprint: sprint('completed') });

    await expect.element(page.getByTestId('capacity-member-u1')).toBeVisible();
    await expect.element(page.getByTestId('capacity-save-u1')).not.toBeInTheDocument();
  });

  it('asks for dates when the sprint has none', async () => {
    setup(capacity({ workingDays: 0 }));

    await expect.element(page.getByText('Set the sprint dates to account for days off.')).toBeVisible();
  });
});
