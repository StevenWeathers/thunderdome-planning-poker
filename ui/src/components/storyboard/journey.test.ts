import { describe, expect, it } from 'vitest';

import { journeyCell, reviseJourneyCell } from './journey';
import type { StoryboardJourney } from '../../types/storyboard';

const journey: StoryboardJourney = {
  enabled: true,
  cells: [{ columnId: 'c1', row: 'emotion', text: 'Happy', emotion: 4, personaId: 'p1' }],
};

describe('journey', () => {
  it('finds what is written in a cell, and a blank cell when nothing is', () => {
    expect(journeyCell(journey, 'c1', 'emotion').text).toBe('Happy');
    expect(journeyCell(journey, 'c1', 'step')).toEqual({
      columnId: 'c1',
      row: 'step',
      text: '',
      emotion: 0,
      personaId: '',
    });
    expect(journeyCell(undefined, 'c1', 'step').text).toBe('');
  });

  it('changes one part of a cell and keeps the others', () => {
    const cell = journeyCell(journey, 'c1', 'emotion');

    expect(reviseJourneyCell(cell, { text: 'Delighted' })).toMatchObject({
      text: 'Delighted',
      emotion: 4,
      personaId: 'p1',
    });
    expect(reviseJourneyCell(cell, { emotion: 2 })).toMatchObject({ text: 'Happy', emotion: 2, personaId: 'p1' });
    expect(reviseJourneyCell(cell, { personaId: '' })).toMatchObject({ text: 'Happy', personaId: '' });
  });
});
