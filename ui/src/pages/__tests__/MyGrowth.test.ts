import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import MyGrowth from '../MyGrowth.svelte';
import { user } from '../../stores';

const organization = { id: 'o1', name: 'Acme', canWrite: true };

/** answers each list of offering organizations, with an Error for one that fails */
function setup(answers: { goal?: unknown; growth?: unknown; competency?: unknown } = {}) {
  const xfetch = vi.fn((url: string) => {
    const kind = /\/api\/(\w+)-organizations/.exec(url)?.[1] as keyof typeof answers;
    // the overviews are left unanswered, being tested apart
    const data = kind ? (answers[kind] ?? [organization]) : new Error('not asked about here');

    return data instanceof Error
      ? Promise.reject([data])
      : Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const router = { route: vi.fn() };
  render(MyGrowth, { xfetch, router });

  return { xfetch, router };
}

const card = (name: string) => page.getByRole('link', { name, exact: true });

describe('MyGrowth page', () => {
  beforeEach(() => user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any));
  afterEach(() => user.delete());

  it('links to each feedback and development page, by section', async () => {
    setup();

    for (const [name, href] of [
      ['Private feedback', '/private-feedback'],
      ['Shoutouts', '/shoutouts'],
      ['1:1s', '/one-on-ones'],
      ['Goals', '/goals?organization=o1'],
      ['Growth', '/growth?organization=o1'],
      ['Competencies', '/competencies?organization=o1'],
    ]) {
      await expect.element(card(name)).toHaveAttribute('href', href);
    }
    for (const section of ['Feedback', 'Conversations', 'Development']) {
      await expect.element(page.getByRole('region', { name: section })).toBeVisible();
    }
  });

  it('hides the cards no organization offers', async () => {
    setup({ goal: [], competency: [] });

    await expect.element(card('Growth')).toBeVisible();
    expect(card('Goals').query()).toBeNull();
    expect(card('Competencies').query()).toBeNull();
  });

  it('hides the section left with no cards', async () => {
    const { xfetch } = setup({ goal: [], growth: [], competency: [] });

    await expect.element(card('Shoutouts')).toBeVisible();
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/competency-organizations'));
    await expect.poll(() => page.getByRole('region', { name: 'Development' }).query()).toBeNull();
  });

  it('keeps the card when whether it is offered cannot be read', async () => {
    setup({ goal: new Error('down'), growth: [] });

    await expect.element(card('Goals')).toHaveAttribute('href', '/goals?organization=o1');
    await expect.element(card('Competencies')).toBeVisible();
    expect(card('Growth').query()).toBeNull();
  });

  it('sends guests to log in', async () => {
    user.create({ id: 'u1', name: 'Guest', rank: 'GUEST' } as any);
    const { router, xfetch } = setup();

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/login'));
    expect(xfetch).not.toHaveBeenCalled();
  });
});
