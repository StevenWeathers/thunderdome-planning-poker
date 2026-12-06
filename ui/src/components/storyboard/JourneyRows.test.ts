import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import JourneyRows from './JourneyRows.svelte';
import type { StoryboardGoal, StoryboardJourney } from '../../types/storyboard';

const goal = {
  id: 'g',
  name: 'Goal',
  personas: [],
  sort_order: 'a',
  columns: [
    { id: 'c1', name: 'One', personas: [], stories: [], sort_order: 'a' },
    { id: 'c2', name: 'Two', personas: [], stories: [], sort_order: 'b' },
  ],
} as unknown as StoryboardGoal;
const personas = [{ id: 'p1', name: 'Shopper', role: '', description: '' }];
const journey: StoryboardJourney = {
  enabled: true,
  cells: [{ columnId: 'c1', row: 'step', text: 'Browses', emotion: 0, personaId: '' }],
};

function renderRows(over: object = {}) {
  const sendSocketEvent = vi.fn();
  render(JourneyRows, {
    goal,
    journey,
    personas,
    widthOf: () => '10rem',
    collapsed: (id: string) => id === 'c2',
    sendSocketEvent,
    ...over,
  });

  return sendSocketEvent;
}

describe('JourneyRows', () => {
  it('shows the five rows for each column that is not collapsed', async () => {
    renderRows();

    await expect.element(page.getByTestId('journey-column')).toBeInTheDocument();
    expect(page.getByTestId('journey-column').elements()).toHaveLength(1);
    expect(page.getByTestId('journey-cell').elements()).toHaveLength(5);
    await expect.element(page.getByTestId('journey-text').nth(1)).toHaveValue('Browses');
  });

  it('sends what is written in a cell', async () => {
    const send = renderRows();

    const activity = page.getByTestId('journey-text').first();
    await userEvent.fill(activity, 'Searches');
    await userEvent.tab();

    expect(send).toHaveBeenCalledWith(
      'update_journey_cell',
      JSON.stringify({ columnId: 'c1', row: 'activity', text: 'Searches', emotion: 0, personaId: '' }),
    );
  });

  it('sends the emotion and whose pain it is', async () => {
    const send = renderRows();

    await userEvent.selectOptions(page.getByTestId('journey-emotion'), '4');
    await userEvent.selectOptions(page.getByTestId('journey-persona').last(), 'p1');

    expect(send).toHaveBeenCalledWith(
      'update_journey_cell',
      JSON.stringify({ columnId: 'c1', row: 'emotion', text: '', emotion: 4, personaId: '' }),
    );
    expect(send).toHaveBeenCalledWith(
      'update_journey_cell',
      JSON.stringify({ columnId: 'c1', row: 'pain_point', text: '', emotion: 0, personaId: 'p1' }),
    );
  });
});
