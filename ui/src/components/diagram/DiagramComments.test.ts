import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import DiagramComments from './DiagramComments.svelte';
import { user } from '../../stores';
import type { DiagramComment, DiagramData } from '../../types/diagram';

const data: DiagramData = {
  nodes: [{ id: 'a', type: 'database', x: 0, y: 0, w: 100, h: 60, text: 'Orders', color: 'default' }],
  edges: [],
};

const comment = (id: string, patch: Partial<DiagramComment> = {}): DiagramComment => ({
  id,
  user_id: 'me',
  user_name: 'Sam',
  avatar: '',
  gravatarHash: '',
  pictureUrl: '',
  comment: `<p>${id}</p>`,
  created_date: '2026-01-01T00:00:00Z',
  updated_date: '2026-01-01T00:00:00Z',
  parent_id: null,
  reactions: [],
  targetId: '',
  targetType: '',
  targetText: '',
  resolvedAt: null,
  ...patch,
});

const comments = [
  comment('on the database', { targetId: 'a', targetType: 'database', targetText: 'Orders' }),
  comment('on a queue', { targetId: 'gone', targetType: 'queue', targetText: 'Jobs' }),
  comment('settled', { resolvedAt: '2026-01-02T00:00:00Z' }),
  comment('a reply', { parent_id: 'on the database' }),
];

function open(props: Record<string, unknown> = {}) {
  user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED' } as never);
  const xfetch = vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data: [] }) });
  const onShow = vi.fn();
  const onChanged = vi.fn();
  const view = render(DiagramComments, {
    xfetch,
    notifications: { danger: vi.fn() } as never,
    apiPrefix: '/api/projects/p',
    diagramPath: '/api/projects/p/diagrams/d',
    data,
    comments,
    onShow,
    onChanged,
    onClose: vi.fn(),
    ...props,
  });

  return { view, xfetch, onShow, onChanged };
}

const threads = () => page.getByTestId('comment-thread');

describe('DiagramComments', () => {
  it('says what each thread is about, even once it is deleted, and hides resolved ones', async () => {
    const { onShow } = open();

    await expect.poll(() => threads().elements().length).toBe(2);
    await expect.element(page.getByText('About: Queue “Jobs” (deleted)')).toBeVisible();
    await page.getByRole('button', { name: 'About: Database “Orders”' }).click();
    expect(onShow).toHaveBeenCalledWith('a');

    await page.getByTestId('diagram-hide-resolved').click();
    await expect.poll(() => threads().elements().length).toBe(3);
  });

  it('shows the threads of what is selected and resolves them', async () => {
    const { xfetch, onChanged } = open({ subject: 'a' });

    await expect.poll(() => threads().elements().length).toBe(1);
    await expect.element(page.getByTestId('diagram-comment-subject')).toHaveTextContent('Database “Orders”');
    await page.getByTestId('comment-resolve').click();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagrams/d/comments/on the database/resolved', {
      method: 'PUT',
      body: { resolved: true },
    });
    await expect.poll(() => onChanged.mock.calls.length).toBe(1);
  });

  it('can only be read by those who may not comment', async () => {
    open({ readOnly: true });

    await expect.poll(() => threads().elements().length).toBe(2);
    await expect.element(page.getByTestId('comment-add')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('comment-resolve')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('comment-reply')).not.toBeInTheDocument();
  });
});
