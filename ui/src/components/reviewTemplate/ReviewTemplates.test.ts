import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { AppConfig } from '../../config';
import ReviewTemplates from './ReviewTemplates.svelte';

const respond = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const question = (heading: string, reviewTypes: string[], fields = {}) => ({
  id: heading,
  heading,
  statement: '',
  example: '',
  answerType: 'text',
  choices: [],
  required: true,
  hiddenFromSubject: false,
  reviewTypes,
  ...fields,
});

const template = (name: string, own: boolean, scope = 'team') => ({
  id: name,
  name,
  description: '',
  instructions: 'Be kind',
  reviewTypes: ['self', 'peer'],
  ratingScale: ['Low', 'Mid', 'High'],
  questions: [question('Wins', ['self']), question('Helpfulness', ['peer'])],
  scope,
  own,
  version: 1,
  createdDate: '',
  updatedDate: '',
});

function setup({ templates = [] as unknown[], subscribed = true } = {}) {
  const starter = (key: string, name: string, headings: string[]) => ({
    key,
    content: {
      ...template(name, true),
      reviewTypes: ['self', 'reporting', 'peer'],
      questions: headings.map(heading => question(heading, ['self', 'reporting', 'peer'])),
    },
  });
  const starters = [
    starter('blank', '', ['']),
    starter('soia', 'SOIA', ['Situation']),
    starter('sbi', 'SBI', ['Situation', 'Behavior', 'Impact']),
  ];
  const xfetch = vi.fn((url: string, options?: { method?: string }) =>
    options?.method ? respond(null) : respond(url.startsWith('/api/review-starters') ? starters : templates),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(ReviewTemplates, {
    props: {
      xfetch: xfetch as any,
      notifications: notifications as any,
      apiPrefix: '/api/teams/t1',
      subscribed,
    },
  });

  return { xfetch, notifications };
}

const sent = (xfetch: ReturnType<typeof setup>['xfetch']) =>
  xfetch.mock.calls.filter(([, options]) => options?.method) as [string, any][];

describe('ReviewTemplates', () => {
  afterEach(() => {
    AppConfig.SubscriptionsEnabled = false;
  });

  it('lets only its own templates be changed, and previews each kind of review', async () => {
    setup({ templates: [template('Ours', true), template('Theirs', false, 'organization')] });

    await expect.element(page.getByText('From Organization')).toBeVisible();
    expect(page.getByRole('button', { name: 'Edit' }).elements()).toHaveLength(1);

    await userEvent.click(page.getByRole('button', { name: 'Preview' }).first());
    await expect.element(page.getByRole('heading', { name: /Wins/ })).toBeVisible();
    expect(page.getByRole('heading', { name: /Helpfulness/ }).query()).toBeNull();
    await userEvent.selectOptions(page.getByLabelText('Preview as'), 'peer');
    await expect.element(page.getByRole('heading', { name: /Helpfulness/ })).toBeVisible();
  });

  it('makes a template from a starter, with its questions reordered', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'SBI' }));
    await userEvent.click(page.getByRole('button', { name: 'Move down' }).first());
    await userEvent.click(page.getByRole('button', { name: 'Save template' }));

    await vi.waitFor(() => expect(sent(xfetch)).toHaveLength(1));
    const [url, options] = sent(xfetch)[0];
    expect(url).toBe('/api/teams/t1/review-templates');
    expect(options.method).toBe('POST');
    expect(options.body.name).toBe('SBI');
    expect(options.body.reviewTypes).toEqual(['self', 'reporting', 'peer']);
    expect(options.body.questions.map((q: any) => q.heading)).toEqual(['Behavior', 'Situation', 'Impact']);
  });

  it('says what is missing instead of saving', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Blank' }));
    await userEvent.click(page.getByRole('button', { name: 'Save template' }));
    await expect.element(page.getByRole('status')).toHaveTextContent('Give the template a name.');

    await userEvent.fill(page.getByLabelText('Template name'), 'Mine');
    await userEvent.fill(page.getByLabelText('Heading'), 'Pick');
    await userEvent.selectOptions(page.getByLabelText('Answer type'), 'singleChoice');
    await userEvent.fill(page.getByLabelText('Choices, one per line'), 'Yes\n');
    await userEvent.click(page.getByRole('button', { name: 'Save template' }));
    await expect.element(page.getByRole('status')).toHaveTextContent('needs 2 to 20 different choices');
    expect(sent(xfetch)).toHaveLength(0);

    await userEvent.fill(page.getByLabelText('Choices, one per line'), 'Yes\nNo\n');
    await userEvent.click(page.getByRole('button', { name: 'Save template' }));
    await vi.waitFor(() => expect(sent(xfetch)).toHaveLength(1));
    expect(sent(xfetch)[0][1].body.questions[0].choices).toEqual(['Yes', 'No']);
  });

  it('changes a template', async () => {
    const { xfetch } = setup({ templates: [template('Ours', true)] });

    await userEvent.click(page.getByRole('button', { name: 'Edit' }));
    await userEvent.fill(page.getByLabelText('Template name'), 'Renamed');
    await userEvent.click(page.getByRole('button', { name: 'Save template' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/review-templates/Ours', {
        method: 'PUT',
        body: expect.objectContaining({ name: 'Renamed' }),
      }),
    );
  });

  it('can be read and previewed but not saved without a subscription', async () => {
    AppConfig.SubscriptionsEnabled = true;
    setup({ templates: [template('Ours', true)], subscribed: false });

    await expect.element(page.getByText('Make your own review templates with a subscription.')).toBeVisible();
    await userEvent.click(page.getByRole('button', { name: 'SOIA' }));
    await expect.element(page.getByRole('button', { name: 'Save template' })).toBeDisabled();
  });
});
