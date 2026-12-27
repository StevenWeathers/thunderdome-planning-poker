import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import { get } from 'svelte/store';
import DiagramTemplates from './DiagramTemplates.svelte';
import DiagramSaveTemplate from './DiagramSaveTemplate.svelte';
import { builtInTemplates } from './diagramTemplates';
import LL from '../../i18n/i18n-svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const saved = { id: 't1', name: 'Our services', data: { nodes: [], edges: [] } };

function show(isAdmin = true, list = { templates: [saved], needsSubscription: false }) {
  const xfetch = vi.fn((path: string, options?: { body?: unknown; method?: string }) =>
    answer(path.endsWith('/diagrams') ? { id: 'new' } : options ? {} : list),
  );
  const onDone = vi.fn();
  render(DiagramTemplates, {
    xfetch: xfetch as any,
    notifications: { danger: vi.fn(), success: vi.fn() } as any,
    apiPrefix: '/api/projects/p',
    isAdmin,
    onDone,
    onClose: vi.fn(),
  });

  return { xfetch, onDone };
}

describe('builtInTemplates', () => {
  it('joins only shapes each drawing has, each with its own ID', () => {
    for (const template of builtInTemplates(get(LL))) {
      const ids = new Set(template.data.nodes.map(node => node.id));
      expect(ids.size).toBe(template.data.nodes.length);
      for (const edge of template.data.edges) {
        expect([ids.has(edge.from), ids.has(edge.to)]).toEqual([true, true]);
      }
    }
  });
});

describe('DiagramTemplates', () => {
  it('makes a diagram from a built-in template', async () => {
    const { xfetch, onDone } = show();

    const card = page.getByRole('button', { name: 'Release pipeline' });
    await expect.element(card).toBeInTheDocument();
    // without the stylesheet the drawing is as large as it likes, and pushes the button's middle off the screen
    (card.element() as HTMLButtonElement).click();

    await vi.waitFor(() => expect(onDone).toHaveBeenCalledWith('new'));
    const [path, options] = xfetch.mock.calls.at(-1)!;
    expect(path).toBe('/api/projects/p/diagrams');
    expect(options?.body).toMatchObject({ name: 'Release pipeline' });
  });

  it('lets an admin rename and remove the project’s', async () => {
    const { xfetch } = show();

    await page.getByTestId('diagram-template-rename').click();
    await userEvent.fill(page.getByTestId('diagram-template-name'), 'Services');
    await page.getByRole('button', { name: 'Save' }).click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagram-templates/t1', {
        method: 'PUT',
        body: { name: 'Services' },
      }),
    );
    await page.getByTestId('diagram-template-delete').click();
    await page.getByTestId('diagram-template-delete-confirm').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/projects/p/diagram-templates/t1', { method: 'DELETE' }),
    );
  });

  it('offers neither to others, and says what saving needs', async () => {
    show(false, { templates: [], needsSubscription: true });

    await expect.element(page.getByTestId('diagram-templates-none')).toHaveTextContent('subscription');
    expect(page.getByTestId('diagram-template-rename').query()).toBeNull();
  });
});

describe('DiagramSaveTemplate', () => {
  it('saves the diagram under the name given, after what is drawn', async () => {
    const xfetch = vi.fn((_: string, options?: { body?: unknown }) =>
      answer(options ? {} : { templates: [], needsSubscription: false }),
    );
    const save = vi.fn(() => Promise.resolve(true));
    const onClose = vi.fn();
    render(DiagramSaveTemplate, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      apiPrefix: '/api/projects/p',
      diagramId: 'd',
      diagramName: 'Checkout',
      save,
      onClose,
    });

    await page.getByTestId('diagram-save-template-submit').click();

    await vi.waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(save).toHaveBeenCalled();
    expect(xfetch).toHaveBeenLastCalledWith('/api/projects/p/diagram-templates', {
      body: { name: 'Checkout', diagramId: 'd' },
    });
  });
});
