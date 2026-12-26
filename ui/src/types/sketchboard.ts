import type { SketchElement } from '../components/sketchboard/sketchModel';

/** the colors a canvas may have, the usual one being empty */
export type CanvasColor = '' | 'gray' | 'blue' | 'yellow' | 'pink';

export type Sketchboard = {
  background?: CanvasColor;
  id: string;
  name: string;
  description: string;
  /** goes up each time the elements are saved */
  revision: number;
  elementCount: number;
  updatedAt: string;
  /** whether the viewer made it or admins its owner */
  canDelete: boolean;
  /** only given when one sketchboard is read, back to front */
  elements?: SketchElement[];
};
