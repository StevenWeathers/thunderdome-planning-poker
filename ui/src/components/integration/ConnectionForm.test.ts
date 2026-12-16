import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import ConnectionForm from './ConnectionForm.svelte';

const wikiHint = 'its user needs the Developer role or higher in the project';
const weightHint = 'needs GitLab Premium or Ultimate';

const gitlab = { id: 'gitlab', name: 'GitLab', readOnly: false };

const connection = (overrides = {}) => ({
  id: 'c1',
  userId: 'u1',
  provider: 'gitlab',
  name: 'Project wiki',
  access: 'write',
  status: 'ok',
  ...overrides,
});

const setup = (props: Record<string, unknown>) =>
  render(ConnectionForm, {
    providers: [gitlab],
    handleSaved: vi.fn(),
    toggleClose: vi.fn(),
    xfetch: vi.fn(),
    notifications: { success: vi.fn(), danger: vi.fn() },
    ...props,
  } as any);

describe('ConnectionForm', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Ana', rank: 'REGISTERED', locale: 'en', subscribed: true } as any);
  });

  it('explains the GitLab wiki requirements when adding a connection', async () => {
    setup({});

    await expect.element(page.getByText(wikiHint)).toBeVisible();
    await expect.element(page.getByText(weightHint)).toBeVisible();
  });

  it('explains them when replacing the token of a GitLab connection that writes', async () => {
    setup({ connection: connection() });

    await expect.element(page.getByText(wikiHint)).toBeVisible();
  });

  it('leaves them out when replacing the token of a read only GitLab connection', async () => {
    setup({ connection: connection({ access: 'read' }) });

    await expect.element(page.getByLabelText('Access token')).toBeInTheDocument();
    expect(page.getByText(wikiHint).query()).toBeNull();
    expect(page.getByText(weightHint).query()).toBeNull();
  });
});
