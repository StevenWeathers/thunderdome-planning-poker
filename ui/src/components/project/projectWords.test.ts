import { describe, expect, it } from 'vitest';
import { get } from 'svelte/store';

import en from '../../i18n/en';
import { claimCycleWording, cycleKeys, PL } from './projectWords';

describe('projectWords', () => {
  it('has a cycle wording for every key it replaces, and no others', () => {
    expect(Object.keys(en.cycles).sort()).toEqual([...cycleKeys].sort());
  });

  it('says cycle only while the latest page claiming it has cycles on', () => {
    expect(get(PL).sprintCreate()).toBe('Create sprint');

    const first = claimCycleWording();
    first.set(true);
    expect(get(PL).sprintCreate()).toBe('Create cycle');
    expect(get(PL).cancel()).toBe('Cancel');

    const next = claimCycleWording();
    expect(get(PL).sprintCreate()).toBe('Create sprint');
    next.set(true);
    first.release();
    expect(get(PL).sprintCreate()).toBe('Create cycle');

    next.release();
    expect(get(PL).sprintCreate()).toBe('Create sprint');
  });
});
