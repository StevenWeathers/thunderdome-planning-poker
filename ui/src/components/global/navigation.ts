import { get } from 'svelte/store';

import { user } from '../../stores';

/** the sections a menu is grouped into, in the order they show, which is the same at every scope */
export const navSections = [
  'overview',
  'people',
  'planning',
  'delivery',
  'collaboration',
  'knowledge',
  'settings',
] as const;

export type NavSection = (typeof navSections)[number];

/** where in the hierarchy a menu is, which the header at the top of it names and lets the user switch from */
export type NavScope =
  | { type: 'admin' }
  | { type: 'organization'; organizationId: string }
  | { type: 'department'; organizationId: string; departmentId: string }
  | { type: 'team'; teamId: string; organizationId?: string; departmentId?: string }
  | { type: 'project'; projectId: string };

export interface NavItem {
  name: string;
  label: string;
  path: string;
  icon: any;
  enabled: boolean;
  /** the section the item belongs to, those without one lead the menu without a label */
  section?: NavSection;
}

export interface NavGroup {
  key: NavSection | '';
  items: NavItem[];
}

/** the enabled items by section, in section order, leaving out the sections that have none */
export function groupNavItems(items: NavItem[]): NavGroup[] {
  const enabled = items.filter(item => item.enabled);
  const groups: NavGroup[] = [];

  const loose = enabled.filter(item => !item.section || !navSections.includes(item.section));
  if (loose.length) {
    groups.push({ key: '', items: loose });
  }
  for (const key of navSections) {
    const inSection = enabled.filter(item => item.section === key);
    if (inSection.length) {
      groups.push({ key, items: inSection });
    }
  }

  return groups;
}

/** whether the item is the page the user is on */
export function isActiveItem(item: NavItem, activePage: string): boolean {
  return activePage.toLowerCase() === item.name.toLowerCase().replace(' ', '-');
}

// what a user closed is kept in the browser, for each menu and each user, as the sections differ by scope
function storageKey(menuType: string, what: string): string {
  return `thunderdome.nav.${get(user)?.id ?? 'guest'}.${menuType}.${what}`;
}

export function loadCollapsedSections(menuType: string): string[] {
  try {
    const saved = JSON.parse(window.localStorage.getItem(storageKey(menuType, 'collapsed')) ?? '[]');

    return Array.isArray(saved) ? saved.filter(key => typeof key === 'string') : [];
  } catch {
    return [];
  }
}

export function saveCollapsedSections(menuType: string, collapsed: string[]) {
  try {
    window.localStorage.setItem(storageKey(menuType, 'collapsed'), JSON.stringify(collapsed));
  } catch {
    // the choice just isn't kept when the browser won't store it
  }
}

/** the rail the menu was left as, undefined when the user never chose */
export function loadRailChoice(menuType: string): boolean | undefined {
  try {
    const saved = window.localStorage.getItem(storageKey(menuType, 'rail'));

    return saved === null ? undefined : saved === 'true';
  } catch {
    return undefined;
  }
}

export function saveRailChoice(menuType: string, rail: boolean) {
  try {
    window.localStorage.setItem(storageKey(menuType, 'rail'), String(rail));
  } catch {
    // the choice just isn't kept when the browser won't store it
  }
}
