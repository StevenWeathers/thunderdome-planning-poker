import { describe, expect, it } from 'vitest';

import { singlePersonaFor, storyTemplateHtml } from './storyTemplate';
import type { StoryboardGoal } from '../../types/storyboard';

const persona = (id: string, name: string) => ({ id, name, role: '', description: '' });
const goals = (goalPersonas: string[], columnPersonas: string[]) =>
  [
    {
      id: 'g',
      personas: goalPersonas.map(id => persona(id, `Persona ${id}`)),
      columns: [
        {
          id: 'c',
          personas: columnPersonas.map(id => persona(id, `Persona ${id}`)),
          stories: [{ id: 's' }],
        },
      ],
    },
  ] as unknown as StoryboardGoal[];

describe('storyTemplate', () => {
  it('knows the persona a story speaks for when there is exactly one', () => {
    expect(singlePersonaFor(goals([], ['a']), 's')).toBe('Persona a');
    expect(singlePersonaFor(goals(['a'], []), 's')).toBe('Persona a');
    // the same persona on the goal and the column is one persona
    expect(singlePersonaFor(goals(['a'], ['a']), 's')).toBe('Persona a');
  });

  it('has no persona for a story when there are none or several, or it is not found', () => {
    expect(singlePersonaFor(goals([], []), 's')).toBe('');
    expect(singlePersonaFor(goals(['a'], ['b']), 's')).toBe('');
    expect(singlePersonaFor(goals(['a'], []), 'missing')).toBe('');
  });

  it('writes the template as three paragraphs with the persona in the first', () => {
    expect(storyTemplateHtml('As a [persona],', 'I want [what],', 'so that [why].', 'Shopper')).toBe(
      '<p>As a Shopper,</p><p>I want [what],</p><p>so that [why].</p>',
    );
    expect(storyTemplateHtml('As a [persona],', 'I want [what],', 'so that [why].', '')).toBe(
      '<p>As a [persona],</p><p>I want [what],</p><p>so that [why].</p>',
    );
  });

  it('does not let a persona name write HTML', () => {
    expect(storyTemplateHtml('As a [persona],', 'a', 'b', '<img src=x>')).toContain('&lt;img src=x&gt;');
  });
});
