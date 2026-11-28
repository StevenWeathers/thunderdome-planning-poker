import { describe, it, expect } from 'vitest';
import { render } from 'vitest-browser-svelte';

import BoxList from './BoxList.svelte';

describe('BoxList component', () => {
  it('marks only asynchronous poker games', () => {
    const { container } = render(BoxList, {
      itemType: 'battle',
      items: [
        { id: '1', name: 'Async game', votingMode: 'async' },
        { id: '2', name: 'Live game', votingMode: 'sync' },
        { id: '3', name: 'Retro' },
      ],
    });

    const badges = container.querySelectorAll('[data-testid="battle-async"]');

    expect(badges).toHaveLength(1);
    expect(badges[0].textContent?.trim()).toBe('Asynchronous');
    expect(badges[0].parentElement?.textContent).toContain('Async game');
  });
});
