import { describe, expect, test } from 'vitest';

import { itemsToAdd, planToItem } from './addItems';

describe('itemsToAdd', () => {
  test('makes an item of each typed line and keeps the picked work items', () => {
    expect(itemsToAdd(' Login page \n\n  Dark mode', ['one'])).toEqual({
      items: [{ title: 'Login page' }, { title: 'Dark mode' }],
      workItemIds: ['one'],
    });
  });
});

describe('planToItem', () => {
  test('keeps a web link and names the item by its key when it has no title', () => {
    expect(planToItem({ referenceId: ' AB-1 ', planName: '', link: 'https://jira.test/browse/AB-1' })).toEqual({
      itemKey: 'AB-1',
      title: 'AB-1',
      type: '',
      description: '',
      link: 'https://jira.test/browse/AB-1',
    });
  });

  test('drops links that are not web addresses and descriptions too long to keep', () => {
    const item = planToItem({ planName: 'Login', link: 'javascript:alert(1)', description: 'a'.repeat(20001) });

    expect(item.link).toBe('');
    expect(item.description).toBe('');
  });
});
