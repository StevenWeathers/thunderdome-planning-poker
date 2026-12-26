import type { SketchElement } from '../components/sketchboard/sketchModel';

export type Sketchboard = {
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
