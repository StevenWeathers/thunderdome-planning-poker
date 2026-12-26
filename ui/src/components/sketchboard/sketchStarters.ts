// The templates every board can start from, drawn in the language of whoever makes it.
import { libraryElements } from './sketchLibrary';
import type { LibraryWords } from './sketchLibrary';
import { newId } from './sketchModel';
import type { SketchElement, SketchKind } from './sketchModel';

export const STARTERS = ['wireframe', 'mobile', 'flowchart', 'mindmap', 'kanban'] as const;
export type Starter = (typeof STARTERS)[number];

export interface StarterWords extends LibraryWords {
  start: string;
  step: string;
  decision: string;
  end: string;
  idea: string;
  topic: string;
  todo: string;
  doing: string;
  done: string;
}

export function starterElements(starter: Starter, words: StarterWords): SketchElement[] {
  const made: SketchElement[] = [];
  const add = (type: SketchKind, x: number, y: number, w: number, h: number, more?: Partial<SketchElement>) => {
    const el: SketchElement = { id: newId(), type, x, y, w, h, angle: 0, z: made.length, style: 'sketchy', ...more };
    made.push(el);
    return el;
  };
  const piece = (item: Parameters<typeof libraryElements>[0], x: number, y: number) =>
    libraryElements(item, { x, y }, 'sketchy', words).forEach(el => made.push({ ...el, z: made.length }));
  // an arrow between the middles of two shapes, held to both
  const join = (a: SketchElement, b: SketchElement) =>
    add('arrow', a.x + a.w / 2, a.y + a.h / 2, b.x + b.w / 2 - a.x - a.w / 2, b.y + b.h / 2 - a.y - a.h / 2, {
      from: a.id,
      to: b.id,
    });

  switch (starter) {
    case 'wireframe':
      add('frame', 0, 0, 800, 560, { text: words.heading });
      piece('nav', 16, 40);
      piece('placeholder', 16, 112);
      piece('form', 280, 112);
      piece('card', 560, 112);
      piece('table', 16, 376);
      break;
    case 'mobile':
      add('frame', 0, 0, 280, 560, { text: words.heading });
      piece('input', 30, 40);
      piece('list', 30, 120);
      piece('card', 30, 284);
      piece('button', 92, 480);
      break;
    case 'flowchart': {
      const start = add('ellipse', 40, 0, 160, 64, { text: words.start });
      const step = add('rect', 40, 130, 160, 70, { text: words.step, round: true });
      const decision = add('diamond', 40, 270, 160, 110, { text: words.decision });
      const end = add('ellipse', 40, 460, 160, 64, { text: words.end });
      const again = add('rect', 300, 290, 160, 70, { text: words.step, round: true });
      join(start, step);
      join(step, decision);
      join(decision, end);
      join(decision, again);
      break;
    }
    case 'mindmap': {
      const topic = add('ellipse', 280, 200, 200, 100, { text: words.topic, fill: 'blue' });
      for (const [x, y] of [
        [0, 40],
        [600, 40],
        [0, 390],
        [600, 390],
      ]) {
        join(topic, add('rect', x, y, 160, 70, { text: words.idea, round: true }));
      }
      break;
    }
    case 'kanban':
      [words.todo, words.doing, words.done].forEach((title, i) => {
        add('frame', i * 200, 0, 180, 420, { text: title });
        add('note', i * 200 + 20, 44, 140, 120, { text: words.idea });
      });
      break;
  }

  return made;
}
