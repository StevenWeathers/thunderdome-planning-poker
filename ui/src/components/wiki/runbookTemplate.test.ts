import { describe, expect, it } from 'vitest';
import { get } from 'svelte/store';
import LL from '../../i18n/i18n-svelte';
import { runbookTemplate } from './runbookTemplate';

describe('the runbook template', () => {
  const html = runbookTemplate(get(LL));
  const body = new DOMParser().parseFromString(html, 'text/html').body;

  it('has the sections of a runbook in order', () => {
    expect([...body.querySelectorAll('h2')].map(heading => heading.textContent)).toEqual([
      'When to use',
      'Impact',
      'Checks',
      'Steps',
      'Rollback',
      'Escalation',
      'Contacts',
    ]);
  });

  it('has the steps as a checklist to tick off', () => {
    const steps = body.querySelectorAll('li[role="checkbox"]');

    expect(steps).toHaveLength(1);
    expect(steps[0].getAttribute('aria-checked')).toBe('false');
    expect(steps[0].closest('ul')?.previousElementSibling?.textContent).toContain('one action at a time');
  });
});
