import { describe, expect, it } from 'vitest';

import { bettingSprints } from './betting';

const sprint = (id: string, state: string, teamId: string | null = null) =>
  ({ id, state, teamId, teamName: teamId ?? '' }) as any;

describe('bettingSprints', () => {
  it('takes what each team is running and plans next', () => {
    const found = bettingSprints([
      sprint('a1', 'active', 'A'),
      sprint('b2', 'planned', 'B'),
      sprint('a2', 'planned', 'A'),
      sprint('a3', 'planned', 'A'),
      sprint('p1', 'planned'),
      sprint('a0', 'completed', 'A'),
    ]);

    expect(found.map(entry => entry.id)).toEqual(['p1', 'a1', 'a2', 'b2']);
  });
});
