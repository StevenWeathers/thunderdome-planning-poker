import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { ProjectFeature } from '../../types/project';

export interface ProjectPattern {
  id: string;
  name: (LL: TranslationFunctions) => string;
  /** the features it starts a project without, everything else is on */
  disabled: ProjectFeature[];
}

/** the ways of working a new project can start from, they only suggest which features are on */
export const projectPatterns: ProjectPattern[] = [
  {
    id: 'scrum',
    name: LL => LL.projectPatternScrum(),
    disabled: ['cycles', 'cooldown', 'pitches', 'hillCharts', 'tests'],
  },
  {
    id: 'kanban',
    name: LL => LL.projectPatternKanban(),
    disabled: ['sprints', 'cycles', 'cooldown', 'pitches', 'hillCharts', 'tests'],
  },
  { id: 'shapeUp', name: LL => LL.projectPatternShapeUp(), disabled: ['backlog', 'roadmaps', 'tests'] },
];
