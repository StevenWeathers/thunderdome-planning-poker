import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import SketchboardComments from './SketchboardComments.svelte';
import { user } from '../../stores';
import type { SketchboardComment } from '../../types/sketchboard';

const comment = (id: string, patch: Partial<SketchboardComment> = {}): SketchboardComment =>
  ({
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
  }) as SketchboardComment;

const comments = [
  comment('on the box', { targetId: 'a', targetType: 'rect', targetText: 'Gateway' }),
  comment('on a deleted one', { targetId: 'gone', targetType: 'ellipse', targetText: 'Jobs' }),
  comment('settled', { resolvedAt: '2026-01-02T00:00:00Z' }),
];

function open(props: Record<string, unknown> = {}) {
  user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED' } as never);
  const xfetch = vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data: [] }) });
  const onShow = vi.fn();
  render(SketchboardComments, {
    xfetch,
    notifications: { danger: vi.fn() } as never,
    boardPath: '/b',
    elements: [{ id: 'a', type: 'rect', x: 0, y: 0, w: 100, h: 60, angle: 0, z: 1, style: 'clean', text: 'Gateway' }],
    comments,
    onShow,
    onChanged: vi.fn(),
    onClose: vi.fn(),
    ...props,
  });

  return { xfetch, onShow };
}

const threads = () => page.getByTestId('comment-thread').elements().length;

describe('SketchboardComments', () => {
  it('says what each thread is about, even once it is deleted, and hides resolved ones', async () => {
    const { onShow } = open();

    await expect.poll(threads).toBe(2);
    await expect.element(page.getByText(/Jobs.*deleted/)).toBeVisible();
    await page.getByRole('button', { name: /Gateway/ }).click();
    expect(onShow).toHaveBeenCalledWith('a');

    await page.getByRole('checkbox').click();
    await expect.poll(threads).toBe(3);
  });

  it('shows only the threads of what is selected', async () => {
    open({ subject: 'a' });

    await expect.poll(threads).toBe(1);
    await expect.element(page.getByTestId('sketchboard-comment-subject')).toHaveTextContent('Gateway');
  });

  it('asks who can be mentioned only of those who can write', async () => {
    const { xfetch } = open({ readOnly: true });

    await expect.poll(threads).toBe(2);
    await expect.element(page.getByTestId('comment-add')).not.toBeInTheDocument();
    expect(xfetch).not.toHaveBeenCalledWith('/b/mentionable');
  });
});
