import { describe, expect, test } from 'vitest';

import { itemsToAdd } from './addItems';

describe('itemsToAdd', () => {
  test('makes an item of each typed line and keeps the picked work items', () => {
    expect(itemsToAdd(' Login page \n\n  Dark mode', ['one'])).toEqual({
      items: [{ title: 'Login page' }, { title: 'Dark mode' }],
      workItemIds: ['one'],
    });
  });
});
