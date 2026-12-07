import { writable } from 'svelte/store';
import type { ApiClient } from '../../types/apiclient';
import type { ProjectLabel } from '../../types/workitem';

// written out in full so Tailwind keeps the classes
export const labelColorClasses: Record<string, string> = {
  gray: 'bg-gray-200 text-gray-700 dark:bg-gray-600 dark:text-gray-100',
  red: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-100',
  orange: 'bg-orange-100 text-orange-800 dark:bg-orange-900 dark:text-orange-100',
  amber: 'bg-amber-100 text-amber-800 dark:bg-amber-900 dark:text-amber-100',
  yellow: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-100',
  lime: 'bg-lime-100 text-lime-800 dark:bg-lime-900 dark:text-lime-100',
  green: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-100',
  emerald: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-100',
  teal: 'bg-teal-100 text-teal-800 dark:bg-teal-900 dark:text-teal-100',
  cyan: 'bg-cyan-100 text-cyan-800 dark:bg-cyan-900 dark:text-cyan-100',
  sky: 'bg-sky-100 text-sky-800 dark:bg-sky-900 dark:text-sky-100',
  blue: 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-100',
  indigo: 'bg-indigo-100 text-indigo-800 dark:bg-indigo-900 dark:text-indigo-100',
  violet: 'bg-violet-100 text-violet-800 dark:bg-violet-900 dark:text-violet-100',
  purple: 'bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-100',
  fuchsia: 'bg-fuchsia-100 text-fuchsia-800 dark:bg-fuchsia-900 dark:text-fuchsia-100',
  pink: 'bg-pink-100 text-pink-800 dark:bg-pink-900 dark:text-pink-100',
  rose: 'bg-rose-100 text-rose-800 dark:bg-rose-900 dark:text-rose-100',
};

export const labelColors = Object.keys(labelColorClasses);

/** the color of each label of the project being looked at, by lowercase name; labels not in it are gray */
export const projectLabelColors = writable<Record<string, string>>({});

/** the names of the project's managed labels, as written */
export const projectLabelNames = writable<string[]>([]);

export const labelColorClass = (colors: Record<string, string>, label: string): string =>
  labelColorClasses[colors[label.toLowerCase()]] ?? labelColorClasses.gray;

export const colorsOf = (labels: ProjectLabel[]): Record<string, string> =>
  Object.fromEntries(labels.map(label => [label.name.toLowerCase(), label.color]));

/** reads the project's managed labels, keeping their colors for the labels shown. Labels stay gray when it fails. */
export function loadLabelColors(xfetch: ApiClient, projectPrefix: string): Promise<ProjectLabel[]> {
  return xfetch(`${projectPrefix}/labels`)
    .then(res => res.json())
    .then(result => {
      const labels: ProjectLabel[] = Array.isArray(result?.data) ? result.data : [];
      projectLabelColors.set(colorsOf(labels));
      projectLabelNames.set(labels.map(label => label.name));

      return labels;
    })
    .catch(() => []);
}
