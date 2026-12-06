import { getContext, setContext } from 'svelte';

import type { StoryboardGoal } from '../../types/storyboard';

export type StoryTemplateContext = {
  /** whether new stories start from the template */
  enabled: () => boolean;
  /** the persona a story speaks for when its column and goal have exactly one, otherwise empty */
  personaFor: (storyId: string) => string;
};

const key = Symbol('storyboardStoryTemplate');

export function provideStoryTemplate(context: StoryTemplateContext) {
  setContext(key, context);
}

export function useStoryTemplate(): StoryTemplateContext {
  return getContext<StoryTemplateContext | undefined>(key) ?? { enabled: () => false, personaFor: () => '' };
}

/** the one persona a story's column and goal have between them, empty when there are none or several */
export function singlePersonaFor(goals: StoryboardGoal[], storyId: string): string {
  for (const goal of goals) {
    for (const column of goal.columns) {
      if (column.stories.some(story => story.id === storyId)) {
        const personas = new Map<string, string>();
        for (const persona of [...(goal.personas ?? []), ...(column.personas ?? [])]) {
          personas.set(persona.id, persona.name);
        }

        return personas.size === 1 ? [...personas.values()][0] : '';
      }
    }
  }

  return '';
}

const escapes: Record<string, string> = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' };

/** the text of the template as a paragraph, with the persona in place of the first blank when there is one */
export function storyTemplateHtml(asA: string, iWant: string, soThat: string, persona: string): string {
  const escape = (text: string) => text.replace(/[&<>"]/g, char => escapes[char]);
  const who = persona === '' ? asA : asA.replace(/\[[^\]]*\]/, persona);

  return `<p>${escape(who)}</p><p>${escape(iWant)}</p><p>${escape(soThat)}</p>`;
}
