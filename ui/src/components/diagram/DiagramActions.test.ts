import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramActions from './DiagramActions.svelte';

function open(props: Record<string, unknown> = {}) {
  const calls = {
    onPublish: vi.fn(),
    onWatch: vi.fn(),
    onVersions: vi.fn(),
    onHistory: vi.fn(),
    onDetails: vi.fn(),
    onClone: vi.fn(),
    onSql: vi.fn(),
    onMove: vi.fn(),
    onTransparent: vi.fn(),
    onExport: vi.fn(),
  };
  render(DiagramActions, { canEdit: true, isAdmin: true, watching: false, transparent: false, ...calls, ...props });

  return { calls, toggle: page.getByRole('button', { name: 'Actions' }) };
}

const item = (name: string) => page.getByRole('button', { name, exact: true });

describe('DiagramActions', () => {
  it('offers everything to an admin who can edit', async () => {
    const { calls, toggle } = open();
    await toggle.click();

    await item('Publish version').click();
    expect(calls.onPublish).toHaveBeenCalled();
    await toggle.click();
    await expect.element(item('Clone')).toBeInTheDocument();
    await item('Move').click();
    expect(calls.onMove).toHaveBeenCalled();
    await expect.element(item('Watch')).not.toBeInTheDocument();

    await toggle.click();
    await item('Export SVG').click();
    expect(calls.onExport).toHaveBeenCalledWith('SVG');
  });

  it('leaves out what a viewer can’t do', async () => {
    const { toggle } = open({ canEdit: false, watching: true });
    await toggle.click();

    await expect.element(item('Stop watching')).toBeInTheDocument();
    await expect.element(item('Export PNG')).toBeInTheDocument();
    await expect.element(item('Publish version')).not.toBeInTheDocument();
    await expect.element(item('Clone')).not.toBeInTheDocument();
    await expect.element(item('Move')).not.toBeInTheDocument();
  });

  it('stays open for the background to be chosen, and closes on Escape', async () => {
    const { calls, toggle } = open({ transparent: true });
    await toggle.click();

    await expect.element(item('Transparent background')).toHaveAttribute('aria-pressed', 'true');
    await item('Transparent background').click();
    expect(calls.onTransparent).toHaveBeenCalled();
    await expect.element(item('Export PNG')).toBeInTheDocument();

    await userEvent.keyboard('{Escape}');
    await expect.element(item('Export PNG')).not.toBeInTheDocument();
    await expect.element(toggle).toHaveFocus();
  });
});
