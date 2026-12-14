import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import EntityTile from './EntityTile.svelte';
import ProjectKeyTag from './ProjectKeyTag.svelte';
import { labelColorClasses } from '../workitem/labelColors';

describe('EntityTile', () => {
  it('shows the initials of the name, filled with the color', () => {
    const { container } = render(EntityTile, { name: 'Platform Engineering', color: 'rose' });

    const tile = container.querySelector('[data-testid="entity-tile"]') as HTMLElement;
    expect(tile.textContent?.trim()).toBe('PE');
    expect(tile.dataset.color).toBe('rose');
    for (const klass of labelColorClasses.rose.split(' ')) {
      expect(tile.classList.contains(klass)).toBe(true);
    }
  });

  it('is gray without a color', () => {
    const { container } = render(EntityTile, { name: 'Acme' });

    const tile = container.querySelector('[data-testid="entity-tile"]') as HTMLElement;
    expect(tile.dataset.color).toBe('gray');
    expect(tile.classList.contains('bg-gray-200')).toBe(true);
  });

  it('is left out of what screen readers read, as the name is written beside it', () => {
    const { container } = render(EntityTile, { name: 'Acme', color: 'blue' });

    expect(container.querySelector('[data-testid="entity-tile"]')?.getAttribute('aria-hidden')).toBe('true');
  });
});

describe('ProjectKeyTag', () => {
  it('writes the key in the color', () => {
    const { container } = render(ProjectKeyTag, { projectKey: 'APP', color: 'green' });

    const tag = container.querySelector('[data-testid="project-key"]') as HTMLElement;
    expect(tag.textContent?.trim()).toBe('APP');
    expect(tag.dataset.color).toBe('green');
    expect(tag.classList.contains('bg-green-100')).toBe(true);
  });

  it('is gray for a project that has no color', () => {
    const { container } = render(ProjectKeyTag, { projectKey: 'APP' });

    expect((container.querySelector('[data-testid="project-key"]') as HTMLElement).dataset.color).toBe('gray');
  });
});
