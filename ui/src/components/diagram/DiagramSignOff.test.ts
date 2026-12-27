import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramSignOff from './DiagramSignOff.svelte';
import type { DiagramApprover } from '../../types/diagram';

function show(approvers: DiagramApprover[], props: Record<string, unknown> = {}) {
  const xfetch = vi.fn((url: string) =>
    Promise.resolve({
      json: () =>
        Promise.resolve({
          data: url.endsWith('/assignable-users')
            ? [
                { id: 'me', name: 'Me' },
                { id: 'sam', name: 'Sam' },
                { id: 'kim', name: 'Kim' },
              ]
            : { min: 0, approvers },
        }),
    }),
  );
  const onChange = vi.fn();
  render(DiagramSignOff, {
    xfetch: xfetch as any,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    apiPrefix: '/api/projects/p',
    path: '/v/1',
    userId: 'me',
    canAsk: true,
    isAdmin: false,
    onChange,
    ...props,
  });

  return { xfetch, onChange };
}

const asked = (userId: string, name: string, decision: DiagramApprover['decision'] = '', note = '') => ({
  userId,
  name,
  decision,
  note,
});

describe('DiagramSignOff', () => {
  it('asks a person other than oneself', async () => {
    const { xfetch, onChange } = show([]);

    await expect.element(page.getByText('No one has been asked to approve this version.')).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Sam' })).toBeInTheDocument();
    await expect.element(page.getByRole('option', { name: 'Me' })).not.toBeInTheDocument();
    await page.getByRole('combobox', { name: 'Choose a person' }).selectOptions('sam');
    await page.getByTestId('diagram-approver-ask').click();

    expect(xfetch).toHaveBeenCalledWith('/v/1/approvals', { body: { userIds: ['sam'] } });
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('takes a request for changes with its note', async () => {
    const { xfetch } = show([asked('me', 'Me')], { canAsk: false });

    await page.getByTestId('diagram-request-changes').click();
    await page.getByTestId('diagram-decision-note').fill(' Add the queue ');
    await page.getByTestId('diagram-decision-submit').click();

    expect(xfetch).toHaveBeenCalledWith('/v/1/decision', {
      method: 'PUT',
      body: { decision: 'changes_requested', note: 'Add the queue' },
    });
    await expect.element(page.getByTestId('diagram-approver-choose')).not.toBeInTheDocument();
  });

  it('sets how many must approve', async () => {
    const { xfetch } = show([asked('sam', 'Sam'), asked('kim', 'Kim')]);

    await page.getByRole('combobox', { name: 'Approval needs' }).selectOptions('min');

    expect(xfetch).toHaveBeenCalledWith('/v/1/approval-rule', { method: 'PUT', body: { min: 1 } });
  });

  it('lets only an admin remove one who has decided', async () => {
    show([asked('sam', 'Sam', 'changes_requested', 'No'), asked('kim', 'Kim')]);

    await expect.element(page.getByRole('button', { name: 'Remove Kim' })).toBeInTheDocument();
    await expect.element(page.getByRole('button', { name: 'Remove Sam' })).not.toBeInTheDocument();
    await expect.element(page.getByTestId('diagram-approve')).not.toBeInTheDocument();
  });
});
