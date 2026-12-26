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
  /** the IDs of its labels, and whether the viewer marked it, only given in lists */
  labels?: string[];
  favorite?: boolean;
};

export type SketchboardLabel = {
  id: string;
  name: string;
  color: string;
  /** belongs to an owner above, where it is changed */
  inherited?: boolean;
};

export type SketchboardTemplate = {
  id: string;
  name: string;
  inherited?: boolean;
};

export type SketchboardTemplates = {
  templates: SketchboardTemplate[];
  canSave: boolean;
  canDelete: boolean;
};

export type SketchboardTarget = {
  kind: 'project' | 'team' | 'department' | 'organization';
  id: string;
  name: string;
};
