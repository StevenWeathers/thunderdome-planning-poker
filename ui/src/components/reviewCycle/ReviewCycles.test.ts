import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import ReviewCycles from './ReviewCycles.svelte';
import MyReviews from './MyReviews.svelte';
import ProjectReviewPrompt from './ProjectReviewPrompt.svelte';
import ReviewWriter from './ReviewWriter.svelte';
import PeerNomination from './PeerNomination.svelte';
import ReviewResults from './ReviewResults.svelte';
import MyReviewResults from './MyReviewResults.svelte';
import { AppConfig } from '../../config';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const starter = (key: string, name: string, reviewTypes: string[]) => ({
  key,
  content: { name, reviewTypes, questions: [{ reviewTypes }] },
});

const person = (name: string) => ({ id: name, name });

const cycle = {
  id: 'c1',
  scope: 'organization',
  scopeName: 'Acme',
  name: 'Q1 check-in',
  periodKind: 'quarter',
  startDate: '2027-01-01',
  endDate: '2027-03-31',
  dueDates: { self: '2027-04-09' },
  templateName: 'SBI',
  hrReviewers: [] as { id: string; name: string }[],
  pairingCount: 1,
  submittedCount: 0,
  closedDate: null,
  releasedDate: null as string | null,
  anonymous: false,
};

const detail = {
  ...cycle,
  pairings: [{ id: 'p1', type: 'self', reviewer: person('Ann'), subject: person('Ann') }],
  available: [{ type: 'reporting', reviewer: person('Bo'), subject: person('Ann') }],
  peerSubjects: [] as ReturnType<typeof person>[],
  peerChoices: [],
  peerPending: [],
  sharing: [] as unknown[],
};

function setup({ scope = 'organization' as 'organization' | 'team', subscribed = true } = {}) {
  const xfetch = vi.fn((url: string, options?: { method?: string; body?: any }) => {
    if (options?.method) return respond({ id: 'c1' });
    if (url.startsWith('/api/review-starters')) {
      return respond([starter('blank', '', ['self']), starter('sbi', 'SBI', ['self', 'peer'])]);
    }
    if (url.endsWith('/review-templates')) {
      return respond([{ id: 't1', ...starter('', 'Ours', ['upward']).content }]);
    }
    if (url.includes('/users?')) return respond([{ ...person('Hana'), role: 'MEMBER' }]);

    return respond(url.endsWith('/c1') ? detail : [cycle]);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(ReviewCycles, {
    props: {
      xfetch: xfetch as any,
      notifications: notifications as any,
      apiPrefix: '/api/organizations/o1',
      scope,
      subscribed,
    },
  });

  return { xfetch, notifications };
}

const sent = (xfetch: ReturnType<typeof setup>['xfetch']) =>
  xfetch.mock.calls.filter(([, options]) => options?.method) as [string, any][];

describe('ReviewCycles', () => {
  afterEach(() => {
    AppConfig.SubscriptionsEnabled = false;
  });

  it('sets up a cycle, offering only the review types its template asks about', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'New cycle' }));
    await userEvent.click(page.getByRole('button', { name: 'Set up cycle' }));
    await expect.element(page.getByRole('status')).toHaveTextContent('Fill in the name');

    await userEvent.fill(page.getByLabelText('Cycle name'), 'Q2');
    await userEvent.fill(page.getByLabelText('Period start'), '2027-04-01');
    await userEvent.fill(page.getByLabelText('Period end'), '2027-06-30');
    await userEvent.selectOptions(page.getByLabelText('Template'), 'starter:sbi');
    await expect.element(page.getByRole('checkbox', { name: 'Upward' })).toBeEnabled();
    await expect.element(page.getByRole('checkbox', { name: 'Reporting line' })).toBeDisabled();
    await userEvent.click(page.getByText('Self', { exact: true }));
    await userEvent.fill(page.getByLabelText('Due date for Self'), '2027-07-09');
    await userEvent.click(page.getByRole('button', { name: 'Set up cycle' }));

    await vi.waitFor(() => expect(sent(xfetch)).toHaveLength(1));
    expect(sent(xfetch)[0]).toEqual([
      '/api/organizations/o1/review-cycles',
      {
        method: 'POST',
        body: {
          name: 'Q2',
          periodKind: 'quarter',
          startDate: '2027-04-01',
          endDate: '2027-06-30',
          dueDates: { self: '2027-07-09' },
          starter: 'sbi',
          locale: 'en',
        },
      },
    ]);
  });

  it('offers only starters without a subscription', async () => {
    AppConfig.SubscriptionsEnabled = true;
    const { xfetch } = setup({ subscribed: false });

    await userEvent.click(page.getByRole('button', { name: 'New cycle' }));
    await expect.element(page.getByRole('option', { name: 'SBI' })).toBeInTheDocument();
    expect(page.getByRole('option', { name: 'Ours' }).query()).toBeNull();
    expect(xfetch.mock.calls.map(([url]) => url)).not.toContain('/api/organizations/o1/review-templates');
  });

  it('changes who reviews whom and names HR reviewers', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Open Q1 check-in' }));
    await userEvent.click(page.getByRole('button', { name: 'Remove Self review of Ann by Ann' }));
    // its progress isn't known here, so it may have a draft
    await userEvent.click(page.getByRole('button', { name: 'Remove', exact: true }).last());
    await userEvent.click(page.getByText('Reporting line: Bo reviews Ann'));
    await userEvent.click(page.getByRole('button', { name: 'Add selected' }));
    await userEvent.selectOptions(page.getByLabelText('Choose a member'), 'Hana');
    await userEvent.click(page.getByRole('button', { name: 'Add HR reviewer' }));

    await vi.waitFor(() => expect(sent(xfetch)).toHaveLength(3));
    const base = '/api/organizations/o1/review-cycles/c1';
    expect(sent(xfetch)).toEqual([
      [`${base}/pairings/p1`, { method: 'DELETE' }],
      [
        `${base}/pairings`,
        { method: 'POST', body: { pairings: [{ type: 'reporting', reviewerId: 'Bo', subjectId: 'Ann' }] } },
      ],
      [`${base}/hr-reviewers`, { method: 'PUT', body: { userIds: ['Hana'] } }],
    ]);
  });

  it('leaves naming HR reviewers to the organization', async () => {
    setup({ scope: 'team' });

    await userEvent.click(page.getByRole('button', { name: 'Open Q1 check-in' }));
    await expect.element(page.getByText('No HR reviewer is named.')).toBeVisible();
    expect(page.getByLabelText('Choose a member').query()).toBeNull();
  });

  it('lists reviews to write, the overdue ones first, naming the HR reviewers', async () => {
    const review = (id: string, overdue: boolean) => ({
      id,
      type: 'reporting',
      subject: person(id),
      dueDate: '2027-04-09',
      status: 'draft',
      overdue,
    });
    const xfetch = vi.fn(() =>
      respond([
        {
          ...cycle,
          organizationName: 'Acme',
          closed: false,
          hrReviewers: [person('Hana'), person('Jun')],
          reviews: [review('Ann', false), review('Bo', true)],
        },
      ]),
    );
    render(MyReviews, { props: { xfetch: xfetch as any, notifications: {} as any } });

    await expect.element(page.getByRole('region', { name: 'Overdue reviews' })).toHaveTextContent('Reporting line: Bo');
    await expect.element(page.getByRole('link', { name: 'Reporting line: Ann' })).toBeVisible();
    await expect.element(page.getByText(/HR reviewers who can read what is written: Hana, Jun/)).toBeVisible();
  });

  const form = (fields = {}) => ({
    id: 'p1',
    type: 'reporting',
    subject: person('Ann'),
    dueDate: '2027-04-09',
    status: 'notStarted',
    overdue: false,
    cycleName: 'Q1',
    organizationName: 'Acme',
    instructions: '',
    ratingScale: ['Low', 'Mid', 'High'],
    questions: [{ id: 'q1', heading: 'Overall', statement: '', answerType: 'rating', choices: [], required: true }],
    answers: {},
    hrReviewers: [],
    closed: false,
    ...fields,
  });

  it('saves a draft, and submits only once everything required is answered and confirmed', async () => {
    const xfetch = vi.fn((_: string, options?: { method?: string; body?: any }) =>
      respond(options?.method ? { revision: 1 } : form()),
    );
    const notifications = { success: vi.fn(), danger: vi.fn() };
    render(ReviewWriter, {
      props: { xfetch: xfetch as any, notifications: notifications as any, pairingId: 'p1' },
    });
    const saved = () => xfetch.mock.calls.filter(([, o]) => o?.method).map(([, o]) => o!.body.submit);

    await userEvent.click(page.getByRole('button', { name: 'Submit review' }));
    await expect.element(page.getByRole('status')).toHaveTextContent('Answer every required question');
    await userEvent.click(page.getByRole('button', { name: 'Save draft' }));
    await vi.waitFor(() => expect(saved()).toEqual([false]));
    await userEvent.click(page.getByRole('radio', { name: 'Mid' }));
    await userEvent.click(page.getByRole('button', { name: 'Submit review' }));
    expect(saved()).toEqual([false]);
    await userEvent.click(page.getByRole('button', { name: 'Submit now' }));
    await vi.waitFor(() => expect(saved()).toEqual([false, true]));
    expect(xfetch.mock.calls.filter(([, o]) => o?.method)[1][1]!.body.answers.q1.rating).toBe(2);
  });

  it('names peers, keeping those at the cap from being chosen', async () => {
    const peer = (name: string, load: number, approved = false) => ({ ...person(name), load, approved });
    const view = {
      cycleName: 'Q1',
      closed: false,
      count: 3,
      cap: 5,
      canName: true,
      named: [peer('Bo', 1)],
      choices: [peer('Cy', 2), peer('Di', 5)],
      toApprove: [{ subject: person('Eve'), peers: [peer('Fay', 1), peer('Gus', 2)] }],
    };
    const xfetch = vi.fn((_: string, options?: { method?: string; body?: any }) =>
      respond(options?.method ? null : view),
    );
    render(PeerNomination, { props: { xfetch: xfetch as any, notifications: {} as any, cycleId: 'c1' } });
    const sent = () => xfetch.mock.calls.filter(([, o]) => o?.method);

    await expect.element(page.getByRole('option', { name: 'Di (5 of 5 peer reviews)' })).toBeDisabled();
    await userEvent.selectOptions(page.getByLabelText('Choose a person'), 'Cy');
    await userEvent.click(page.getByRole('button', { name: 'Add peer' }));
    await vi.waitFor(() => expect(sent()).toHaveLength(1));
    await userEvent.click(page.getByRole('button', { name: 'Remove Bo' }));
    await vi.waitFor(() => expect(sent()).toHaveLength(2));
    await userEvent.click(page.getByRole('button', { name: 'Decline Gus for Eve' }));
    await vi.waitFor(() => expect(sent()).toHaveLength(3));
    await userEvent.click(page.getByRole('button', { name: 'Approve the peers named by Eve' }));
    await vi.waitFor(() => expect(sent()).toHaveLength(4));

    const base = '/api/my-review-cycles/c1';
    expect(sent()).toEqual([
      [`${base}/peers/Cy`, { method: 'PUT', body: undefined }],
      [`${base}/peers/Bo`, { method: 'DELETE', body: undefined }],
      [`${base}/approvals/Eve/Gus`, { method: 'DELETE', body: undefined }],
      [`${base}/approvals/Eve`, { method: 'POST', body: { peerIds: ['Fay', 'Gus'] } }],
    ]);
  });

  it('shows a submitted review locked', async () => {
    const xfetch = vi.fn(() => respond(form({ status: 'submitted', answers: { q1: { rating: 3 } } })));
    render(ReviewWriter, { props: { xfetch: xfetch as any, notifications: {} as any, pairingId: 'p1' } });

    await expect.element(page.getByRole('radio', { name: 'High' })).toBeChecked();
    await expect.element(page.getByRole('radio', { name: 'High' })).toBeDisabled();
    expect(page.getByRole('button', { name: 'Submit review' }).query()).toBeNull();
  });
});

describe('Review results', () => {
  const results = (fields = {}) => ({
    cycleName: 'Q1',
    subject: person('Ann'),
    own: false,
    released: true,
    shared: false,
    acknowledgedDate: null,
    response: '',
    minimum: 3,
    canShare: false,
    canAcknowledge: false,
    canRead: true,
    ratingScale: ['Low', 'Mid', 'High'],
    questions: [{ id: 'q1', heading: 'Overall', statement: '', reviewTypes: ['reporting', 'peer', 'upward'] }],
    reviews: [{ type: 'reporting', reviewer: { id: '', name: '' }, answers: { q1: { rating: 3 } } }],
    combined: [
      { type: 'peer', withheld: false, count: 3, answers: { q1: [{ rating: 1 }, { rating: 2 }] } },
      { type: 'upward', withheld: true, count: 0, answers: {} },
    ],
    ...fields,
  });

  function open(fields = {}) {
    const xfetch = vi.fn((_: string, options?: { method?: string; body?: any }) =>
      respond(options?.method ? null : results(fields)),
    );
    render(ReviewResults, {
      props: { xfetch: xfetch as any, notifications: { danger: vi.fn() } as any, cycleId: 'c1', subjectId: 'Ann' },
    });

    return () => xfetch.mock.calls.filter(([, o]) => o?.method);
  }

  it('shows named and combined answers, and shares only once confirmed', async () => {
    const sent = open({ canShare: true });

    await expect.element(page.getByTestId('review-answer')).toHaveTextContent('Reporting line: Deleted user High');
    await expect.element(page.getByText('Peer reviews, without names (3 responses)')).toBeVisible();
    await expect.element(page.getByText('Upward reviews are only shown from 3 responses.')).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Share with Ann' }));
    expect(sent()).toHaveLength(0);
    await userEvent.click(page.getByRole('button', { name: 'Share now' }));
    await vi.waitFor(() =>
      expect(sent()).toEqual([['/api/my-review-results/c1/Ann/share', { method: 'POST', body: undefined }]]),
    );
  });

  it('lets the person reviewed acknowledge', async () => {
    const sent = open({ own: true, shared: true, canAcknowledge: true });

    await expect.element(page.getByText(/not that you agree/)).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Acknowledge' }));
    await vi.waitFor(() =>
      expect(sent()).toEqual([['/api/my-review-results/c1/acknowledge', { method: 'POST', body: { response: '' } }]]),
    );
  });

  it('shows no answers to a lead who may only share', async () => {
    open({ canRead: false, canShare: true, questions: [], reviews: [], combined: [] });

    await expect.element(page.getByText(/share these results, but not read them/)).toBeVisible();
  });

  it('lists whose results can be opened and where each stands', async () => {
    const row = (name: string, fields = {}) => ({
      ...person(name),
      own: false,
      shared: false,
      acknowledged: false,
      canShare: false,
      ...fields,
    });
    const xfetch = vi.fn(() =>
      respond([
        {
          id: 'c1',
          name: 'Q1',
          organizationName: 'Acme',
          periodStart: '2026-01-01',
          periodEnd: '2026-03-31',
          people: [row('Me', { own: true, shared: true }), row('Ann', { canShare: true })],
        },
      ]),
    );
    render(MyReviewResults, { props: { xfetch: xfetch as any, notifications: {} as any } });

    await expect.element(page.getByRole('link', { name: 'Your results' })).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Ann' })).toHaveAttribute('href', '/review-results/c1/Ann');
    await expect.element(page.getByText('Waiting for you to share')).toBeVisible();
  });
});

describe('Releasing a cycle', () => {
  it('asks before releasing', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Open Q1 check-in' }));
    await userEvent.click(page.getByRole('button', { name: 'Release results' }));
    expect(sent(xfetch)).toHaveLength(0);
    await userEvent.click(page.getByRole('button', { name: 'Release now' }));
    await vi.waitFor(() =>
      expect(sent(xfetch)).toEqual([['/api/organizations/o1/review-cycles/c1/release', { method: 'POST' }]]),
    );
  });

  it('shows who has yet to share, and reopens a submitted review', async () => {
    const released = {
      ...detail,
      releasedDate: '2027-04-10T00:00:00Z',
      pairings: [{ ...detail.pairings[0], status: 'submitted' }],
      sharing: [
        { subject: person('Ann'), leads: [person('Bo')], shared: false, acknowledged: false },
        { subject: person('Cy'), leads: [], shared: false, acknowledged: false },
      ],
    };
    const xfetch = vi.fn((url: string, options?: { method?: string }) =>
      respond(options?.method ? null : url.endsWith('/c1') ? released : url.includes('/users?') ? [] : [cycle]),
    );
    render(ReviewCycles, {
      props: {
        xfetch: xfetch as any,
        notifications: { success: vi.fn(), danger: vi.fn() } as any,
        apiPrefix: '/api/organizations/o1',
        scope: 'organization' as const,
        subscribed: true,
      },
    });

    await userEvent.click(page.getByRole('button', { name: 'Open Q1 check-in' }));
    await expect.element(page.getByText('To be shared by Bo')).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Share with those who have no lead' })).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Reopen: Self: Ann reviews Ann' }));
    await vi.waitFor(() =>
      expect(xfetch.mock.calls.filter(([, o]) => o?.method)).toEqual([
        ['/api/organizations/o1/review-cycles/c1/pairings/p1/reopened', { method: 'PUT' }],
      ]),
    );
  });
});

describe('Project peer reviews', () => {
  const asks = (key: string, name: string, reviewTypes: string[]) => starter(key, name, reviewTypes);

  it('starts an anonymous review, offering only starters that ask peers', async () => {
    const xfetch = vi.fn((url: string, options?: { method?: string; body?: any }) => {
      if (options?.method) return respond({ id: 'c1' });
      if (url.startsWith('/api/review-starters')) {
        return respond([asks('self', 'Self only', ['self']), asks('sbi', 'SBI', ['self', 'peer'])]);
      }
      if (url.endsWith('/c1')) return respond({ ...detail, anonymous: true, available: [] });
      if (url.endsWith('/review-participants')) return respond({ count: 3 });

      return respond([]);
    });
    render(ReviewCycles, {
      props: {
        xfetch: xfetch as any,
        notifications: { success: vi.fn(), danger: vi.fn() } as any,
        apiPrefix: '/api/projects/p1',
        scope: 'project' as const,
        subscribed: true,
        initialName: 'Release 1',
      },
    });

    await userEvent.click(page.getByRole('button', { name: 'New peer review' }));
    expect(page.getByRole('option', { name: 'Self only' }).query()).toBeNull();
    await userEvent.selectOptions(page.getByLabelText('Template'), 'starter:sbi');
    await userEvent.fill(page.getByLabelText('Due date'), '2027-02-01');
    await userEvent.click(page.getByText('Anonymous', { exact: true }));
    await expect.element(page.getByText(/Fewer than 4 people/)).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'Set up cycle' }));

    await vi.waitFor(() =>
      expect(xfetch.mock.calls.filter(([, o]) => o?.method)).toEqual([
        [
          '/api/projects/p1/reviews',
          {
            method: 'POST',
            body: { name: 'Release 1', dueDate: '2027-02-01', anonymous: true, starter: 'sbi', locale: 'en' },
          },
        ],
      ]),
    );
    await expect.element(page.getByText(/Fewer than 3 peers.*Ann/)).toBeVisible();
    expect(page.getByText('HR reviewers').query()).toBeNull();
  });

  it('tells a peer whether their name is shown', async () => {
    const xfetch = vi.fn(() =>
      respond({
        id: 'p1',
        type: 'peer',
        subject: person('Ann'),
        dueDate: '2027-02-01',
        status: 'notStarted',
        cycleName: 'Release 1',
        organizationName: 'Release',
        ratingScale: [],
        questions: [],
        answers: {},
        hrReviewers: [],
        project: true,
        anonymous: true,
      }),
    );
    render(ReviewWriter, { props: { xfetch: xfetch as any, notifications: {} as any, pairingId: 'p1' } });

    await expect.element(page.getByTestId('review-named')).toHaveTextContent('without your name');
  });
});

describe('Project review prompt', () => {
  it('suggests a review only while there is none', async () => {
    const view = (found: unknown[]) =>
      render(ProjectReviewPrompt, { props: { xfetch: (() => respond(found)) as any, projectId: 'p1' } });

    view([]);
    await expect
      .element(page.getByRole('link', { name: 'Start a peer review' }))
      .toHaveAttribute('href', '/projects/p1/peer-reviews');
  });
});
