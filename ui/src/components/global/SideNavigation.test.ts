import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { Users, Settings, BookOpen } from '@lucide/svelte';

import SideNavigation from './SideNavigation.svelte';
import { resetScopeNames } from './ScopeHeader.svelte';
import { groupNavItems, isActiveItem, loadCollapsedSections, type NavItem } from './navigation';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const items: NavItem[] = [
  { name: 'Team', label: 'Team', path: '/team/t1', icon: Users, enabled: true, section: 'overview' },
  { name: 'Wiki', label: 'Wiki', path: '/team/t1/wiki', icon: BookOpen, enabled: true, section: 'knowledge' },
  { name: 'Hidden', label: 'Hidden', path: '/team/t1/hidden', icon: BookOpen, enabled: false, section: 'knowledge' },
  {
    name: 'Settings',
    label: 'Settings',
    path: '/team/t1/settings',
    icon: Settings,
    enabled: true,
    section: 'settings',
  },
];

const props = { menuItems: items, activePage: 'wiki', menuType: 'team', expanded: true };

describe('groupNavItems', () => {
  it('orders the sections the same way at every scope and drops the empty ones', () => {
    const groups = groupNavItems([
      { ...items[3] },
      { ...items[1] },
      { ...items[2] },
      { name: 'Loose', label: 'Loose', path: '/x', icon: Users, enabled: true },
    ]);

    expect(groups.map(group => group.key)).toEqual(['', 'knowledge', 'settings']);
    expect(groups[1].items.map(item => item.name)).toEqual(['Wiki']);
  });
});

describe('isActiveItem', () => {
  it('matches a page named with capitals', () => {
    expect(isActiveItem(items[1], 'Wiki')).toBe(true);
    expect(isActiveItem(items[0], 'Wiki')).toBe(false);
  });
});

describe('SideNavigation', () => {
  beforeEach(async () => {
    await page.viewport(1280, 800);
  });

  afterEach(() => {
    resetScopeNames();
    vi.restoreAllMocks();
  });

  it('groups the items under labelled sections and hides sections without items', async () => {
    render(SideNavigation, props);

    await expect.element(page.getByRole('button', { name: 'Overview' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Knowledge' })).toBeVisible();
    await expect.element(page.getByRole('button', { name: 'Settings' })).toBeVisible();
    expect(page.getByRole('button', { name: 'People' }).query()).toBeNull();
    expect(page.getByText('Hidden').query()).toBeNull();
  });

  it('marks the page the user is on', async () => {
    render(SideNavigation, props);

    await expect.element(page.getByRole('link', { name: 'Wiki' })).toHaveAttribute('aria-current', 'page');
    expect(page.getByRole('link', { name: 'Team' }).element().getAttribute('aria-current')).toBeNull();
  });

  it('collapses a section, keeps the page the user is on, and remembers it for the user', async () => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as SessionUser);
    render(SideNavigation, props);

    await page.getByRole('button', { name: 'Overview' }).click();

    expect(page.getByRole('link', { name: 'Team' }).query()).toBeNull();
    await expect.element(page.getByRole('button', { name: 'Overview' })).toHaveAttribute('aria-expanded', 'false');
    expect(loadCollapsedSections('team')).toEqual(['overview']);

    // a section that holds the active page still shows it
    await page.getByRole('button', { name: 'Knowledge' }).click();
    await expect.element(page.getByRole('link', { name: 'Wiki' })).toBeVisible();
  });

  it('opens with the sections the user collapsed before', async () => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as SessionUser);
    window.localStorage.setItem('thunderdome.nav.u1.team.collapsed', JSON.stringify(['settings']));
    render(SideNavigation, props);

    await expect.element(page.getByRole('link', { name: 'Team' })).toBeVisible();
    expect(page.getByRole('link', { name: 'Settings' }).query()).toBeNull();
  });

  it('shrinks to a rail of icons that keep their labels', async () => {
    render(SideNavigation, props);

    await page.getByRole('button', { name: 'Collapse navigation' }).click();

    expect(page.getByRole('button', { name: 'Overview' }).query()).toBeNull();
    await expect.element(page.getByRole('link', { name: 'Settings' })).toHaveAttribute('title', 'Settings');
    await expect
      .element(page.getByRole('button', { name: 'Expand navigation' }))
      .toHaveAttribute('aria-expanded', 'false');
  });

  it('names where the user is and lists what to switch to', async () => {
    globalThis.fetch = vi.fn((url: string | URL | Request) => {
      const path = String(url);
      const data = path.endsWith('/api/teams/t1')
        ? { data: { team: { id: 't1', name: 'Core Team' } } }
        : {
            data: [
              { id: 't1', name: 'Core Team' },
              { id: 't2', name: 'Platform' },
            ],
          };

      return Promise.resolve(new Response(JSON.stringify(data), { status: 200 }));
    }) as typeof fetch;
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as SessionUser);
    render(SideNavigation, { ...props, scope: { type: 'team', teamId: 't1' } });

    await expect.element(page.getByTestId('nav-scope-name')).toHaveTextContent('Core Team');
    await page.getByTestId('nav-scope-switch').click();

    await expect.element(page.getByRole('link', { name: 'Platform' })).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Core Team' })).toHaveAttribute('aria-current', 'true');

    await userEvent.keyboard('{Escape}');
    expect(page.getByTestId('nav-scope-list').query()).toBeNull();
  });
});

describe('SideNavigation on a small screen', () => {
  beforeEach(async () => {
    await page.viewport(390, 800);
  });

  it('opens the menu in a drawer and closes it with Escape', async () => {
    render(SideNavigation, props);

    expect(page.getByRole('dialog').query()).toBeNull();
    await page.getByRole('button', { name: 'Open navigation menu' }).click();

    const drawer = page.getByRole('dialog', { name: 'Navigation' });
    await expect.element(drawer).toBeVisible();
    await expect.element(drawer.getByRole('link', { name: 'Wiki' })).toHaveAttribute('aria-current', 'page');
    await expect.element(page.getByTestId('team-nav-close')).toHaveFocus();

    await userEvent.keyboard('{Escape}');
    expect(page.getByRole('dialog').query()).toBeNull();
    await expect.element(page.getByRole('button', { name: 'Open navigation menu' })).toHaveFocus();
  });

  it('keeps Shift+Tab inside the drawer when the drawer itself has focus', async () => {
    render(SideNavigation, props);

    await page.getByRole('button', { name: 'Open navigation menu' }).click();
    const drawer = page.getByRole('dialog', { name: 'Navigation' });
    await expect.element(page.getByTestId('team-nav-close')).toHaveFocus();
    (drawer.element() as HTMLElement).focus();
    await expect.element(drawer).toHaveFocus();

    await userEvent.keyboard('{Shift>}{Tab}{/Shift}');

    expect(drawer.element().contains(document.activeElement)).toBe(true);
    expect(document.activeElement).not.toBe(drawer.element());
  });

  it('closes the drawer from its close button', async () => {
    render(SideNavigation, props);

    await page.getByRole('button', { name: 'Open navigation menu' }).click();
    await page.getByTestId('team-nav-close').click();

    expect(page.getByRole('dialog').query()).toBeNull();
  });
});
