import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramJsonImport from './DiagramJsonImport.svelte';
import { diagramFile } from './diagramExport';

function show(xfetch: any) {
  const notifications = { success: vi.fn(), danger: vi.fn() };
  const onDone = vi.fn();
  render(DiagramJsonImport, { xfetch, notifications: notifications as any, apiPrefix: '/api/projects/p', onDone });

  return { notifications, onDone };
}

const choose = (text: string) =>
  userEvent.upload(page.getByTestId('diagram-json-file'), new File([text], 'd.json', { type: 'application/json' }));

describe('DiagramJsonImport', () => {
  it('sends an exported file', async () => {
    const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: { id: 'new' } }) }));
    const { onDone } = show(xfetch);

    await choose(diagramFile({ nodes: [], edges: [] }, 'Flow', 'About'));

    await vi.waitFor(() => expect(onDone).toHaveBeenCalledWith('new'));
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagram-import', {
      body: {
        format: 'thunderdome-diagram',
        version: 1,
        name: 'Flow',
        description: 'About',
        data: { nodes: [], edges: [] },
      },
    });
  });

  it('says what is wrong', async () => {
    const xfetch = vi.fn(() =>
      Promise.reject([
        new Error(),
        { status: 400, json: () => Promise.resolve({ error: 'DIAGRAM_INVALID: shape 1 is of an unknown type' }) },
      ]),
    );
    const { notifications } = show(xfetch);

    await choose('{}');

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(
        'The diagram in the file isn’t valid: shape 1 is of an unknown type',
      ),
    );
  });

  it('refuses what isn’t JSON', async () => {
    const xfetch = vi.fn();
    const { notifications } = show(xfetch);

    await choose('<svg/>');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalled());
    expect(xfetch).not.toHaveBeenCalled();
  });
});
