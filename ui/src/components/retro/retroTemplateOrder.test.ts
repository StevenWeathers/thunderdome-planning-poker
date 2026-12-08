import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import TemplateColumnPreview from './TemplateColumnPreview.svelte';
import { orderTemplatesByRecent } from './retroTemplateOrder';

const t = (id: string) => ({ id });

describe('orderTemplatesByRecent', () => {
  it('puts the templates used lately first, newest first, and keeps the rest as they were', () => {
    const ordered = orderTemplatesByRecent([t('a'), t('b'), t('c'), t('d')], ['c', 'a', 'c']);

    expect(ordered.map(x => x.id)).toEqual(['c', 'a', 'b', 'd']);
  });

  it('ignores a template that is no longer offered', () => {
    expect(orderTemplatesByRecent([t('a'), t('b')], ['gone', 'b']).map(x => x.id)).toEqual(['b', 'a']);
  });

  it('changes nothing without any', () => {
    expect(orderTemplatesByRecent([t('a'), t('b')], []).map(x => x.id)).toEqual(['a', 'b']);
  });

  it('does not change the list it is given', () => {
    const list = [t('a'), t('b')];
    orderTemplatesByRecent(list, ['b']);

    expect(list.map(x => x.id)).toEqual(['a', 'b']);
  });
});

describe('TemplateColumnPreview', () => {
  it('lists the columns of the template', async () => {
    render(TemplateColumnPreview, {
      columns: [
        { name: 'wind', label: 'Wind', color: 'green', icon: '' },
        { name: 'anchor', label: 'Anchor', color: 'red', icon: '' },
      ],
    });

    await expect.element(page.getByRole('listitem').first()).toHaveTextContent('Wind');
    expect(page.getByRole('listitem').elements()).toHaveLength(2);
  });

  it('shows nothing without columns', () => {
    const { container } = render(TemplateColumnPreview, { columns: [] });

    expect(container.querySelector('[data-testid="retro-template-preview"]')).toBeNull();
  });
});
