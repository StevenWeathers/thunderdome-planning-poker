import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import DiagramMermaidImport from './DiagramMermaidImport.svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const preview = { shapes: 2, connectors: 1, skipped: [{ line: 3, reason: 'styling' }] };

describe('DiagramMermaidImport', () => {
  it('shows what would be drawn before making a diagram of it', async () => {
    const xfetch = vi.fn((_: string, options: { body: Record<string, unknown> }) =>
      answer(options.body.preview ? preview : { ...preview, diagram: { id: 'new' } }),
    );
    const onDone = vi.fn();
    render(DiagramMermaidImport, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      apiPrefix: '/api/projects/p',
      onDone,
      onClose: vi.fn(),
    });

    await userEvent.fill(page.getByTestId('diagram-mermaid-text'), 'flowchart LR; a-->b');
    await page.getByTestId('diagram-mermaid-submit').click();
    await expect.element(page.getByText('Shapes to add: 2')).toBeVisible();
    await expect.element(page.getByText('Line 3: styling is not carried over')).toBeVisible();
    await page.getByTestId('diagram-mermaid-submit').click();

    await vi.waitFor(() => expect(onDone).toHaveBeenCalledWith('new'));
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagram-mermaid', {
      body: { mermaid: 'flowchart LR; a-->b', name: 'Mermaid diagram' },
    });
  });

  it('says when the type of diagram is not one it reads', async () => {
    const danger = vi.fn();
    const xfetch = vi.fn(() =>
      Promise.reject([
        new Error(),
        { status: 400, json: () => Promise.resolve({ error: 'MERMAID_UNSUPPORTED_TYPE' }) },
      ]),
    );
    render(DiagramMermaidImport, {
      xfetch: xfetch as any,
      notifications: { danger } as any,
      apiPrefix: '/api/projects/p',
      onClose: vi.fn(),
    });

    await userEvent.fill(page.getByTestId('diagram-mermaid-text'), 'sequenceDiagram');
    await page.getByTestId('diagram-mermaid-submit').click();

    await vi.waitFor(() =>
      expect(danger).toHaveBeenCalledWith(
        'Only flowchart, graph, erDiagram, classDiagram and stateDiagram can be imported.',
      ),
    );
  });

  it('adds to the open diagram after it is saved', async () => {
    const ops = [{ op: 'add', node: { id: 'n' } }];
    const xfetch = vi.fn((_: string, __: { body: Record<string, unknown> }) =>
      answer({ ops, shapes: 1, connectors: 0, kept: 2, skipped: [] }),
    );
    const into = { diagramId: 'd', save: vi.fn(() => Promise.resolve(true)), apply: vi.fn() };
    const onClose = vi.fn();
    render(DiagramMermaidImport, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn() } as any,
      apiPrefix: '/api/projects/p',
      into,
      onClose,
    });

    await userEvent.fill(page.getByTestId('diagram-mermaid-text'), 'graph LR; a');
    await page.getByTestId('diagram-mermaid-submit').click();
    await expect.element(page.getByText('Already on the diagram, and kept: 2')).toBeVisible();
    expect(into.apply).not.toHaveBeenCalled();
    await page.getByTestId('diagram-mermaid-submit').click();

    expect(into.save).toHaveBeenCalled();
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagrams/d/mermaid', { body: { mermaid: 'graph LR; a' } });
    expect(into.apply).toHaveBeenCalledWith(ops);
    expect(onClose).toHaveBeenCalled();
  });
});
