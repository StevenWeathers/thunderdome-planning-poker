import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SketchboardSignOff from './SketchboardSignOff.svelte';
import type { SketchboardApprover } from '../../types/sketchboard';

function show(approvers: SketchboardApprover[], props: Record<string, unknown> = {}) {
  const xfetch = vi.fn((url: string) =>
    Promise.resolve({
      json: () =>
        Promise.resolve({
          data: url.endsWith('/mentionable')
            ? [
                { id: 'me', name: 'Me' },
                { id: 'sam', name: 'Sam' },
              ]
            : { min: 0, approvers },
        }),
    }),
  );
  const onChange = vi.fn();
  render(SketchboardSignOff, {
    xfetch: xfetch as any,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    boardPath: '/b',
    path: '/b/versions/1',
    userId: 'me',
    canAsk: true,
    isAdmin: false,
    onChange,
    ...props,
  });

  return { xfetch, onChange };
}

const asked = (userId: string, name: string, decision: SketchboardApprover['decision'] = '', note = '') => ({
  userId,
  name,
  decision,
  note,
});

describe('SketchboardSignOff', () => {
  it('asks a person other than oneself', async () => {
    const { xfetch, onChange } = show([]);

    await expect.element(page.getByRole('option', { name: 'Sam' })).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Me' })).not.toBeInTheDocument();
    await page.getByTestId('sketchboard-approver-choose').selectOptions('sam');
    await page.getByTestId('sketchboard-approver-ask').click();

    expect(xfetch).toHaveBeenCalledWith('/b/versions/1/approvals', { body: { userIds: ['sam'] } });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('takes a request for changes with its note', async () => {
    const { xfetch } = show([asked('me', 'Me')], { canAsk: false });

    await page.getByTestId('sketchboard-request-changes').click();
    await page.getByTestId('sketchboard-decision-note').fill(' Label the queue ');
    await page.getByTestId('sketchboard-decision-submit').click();

    expect(xfetch).toHaveBeenCalledWith('/b/versions/1/decision', {
      method: 'PUT',
      body: { decision: 'changes_requested', note: 'Label the queue' },
    });
    await expect.element(page.getByTestId('sketchboard-approver-choose')).not.toBeInTheDocument();
  });

  it('lets only an admin remove one who has decided', async () => {
    show([asked('sam', 'Sam', 'approved'), asked('kim', 'Kim')]);

    await expect.element(page.getByRole('button', { name: 'Remove Kim' })).toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Remove Sam' })).not.toBeInTheDocument();
    await expect.element(page.getByTestId('sketchboard-approve')).not.toBeInTheDocument();
  });
});
