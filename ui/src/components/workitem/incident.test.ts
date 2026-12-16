import { describe, expect, it } from 'vitest';
import {
  formatIncidentDuration,
  fromLocalInput,
  incidentSeverityName,
  postmortemMarkdown,
  toLocalInput,
} from './incident';
import { get } from 'svelte/store';
import LL from '../../i18n/i18n-svelte';

describe('formatIncidentDuration', () => {
  it('shows the two biggest units', () => {
    const ll = get(LL);
    expect(formatIncidentDuration(0, ll)).toBe('0m');
    expect(formatIncidentDuration(35 * 60, ll)).toBe('35m');
    expect(formatIncidentDuration(4 * 3600 + 12 * 60, ll)).toBe('4h 12m');
    expect(formatIncidentDuration(2 * 86400 + 4 * 3600 + 30 * 60, ll)).toBe('2d 4h');
    expect(formatIncidentDuration(null, ll)).toBe('');
  });

  it('names the severities', () => {
    expect(incidentSeverityName('sev1', get(LL))).toBe('SEV1 · Critical');
    expect(incidentSeverityName('sev4', get(LL))).toBe('SEV4 · Low');
  });
});

describe('datetime-local values', () => {
  it('round trips a time', () => {
    const iso = '2026-12-15T10:05:00.000Z';
    expect(fromLocalInput(toLocalInput(iso))).toBe(iso);
  });

  it('is empty without a time', () => {
    expect(toLocalInput(null)).toBe('');
    expect(fromLocalInput('')).toBe('');
    expect(fromLocalInput('nope')).toBe('');
  });
});

describe('postmortemMarkdown', () => {
  const labels = Object.fromEntries(
    [
      'title',
      'summary',
      'impact',
      'details',
      'severity',
      'started',
      'detected',
      'resolved',
      'lead',
      'services',
      'timeToDetect',
      'timeToResolve',
      'rootCause',
      'timeline',
      'wentWell',
      'wentWrong',
      'lucky',
      'actionItems',
      'blameless',
    ].map(key => [key, `L-${key}`]),
  ) as any;
  const source = {
    key: 'INC-7',
    title: 'Checkout is down',
    severity: 'SEV1',
    started: 'a',
    detected: 'b',
    resolved: 'c',
    lead: 'Ada',
    services: ['Checkout', 'Payments'],
    timeToDetect: '5m',
    timeToResolve: '1h',
    events: [{ time: 't1', note: 'Rolled back *the* release' }],
  };

  it('names the incident, so that the page links to it', () => {
    expect(postmortemMarkdown(source, labels)).toContain('INC-7 Checkout is down');
  });

  it('fills in the details and the timeline, keeping a note from becoming markup', () => {
    const markdown = postmortemMarkdown(source, labels);

    expect(markdown).toContain('- **L-severity:** SEV1');
    expect(markdown).toContain('- **L-services:** Checkout, Payments');
    expect(markdown).toContain('- **t1** Rolled back \\*the\\* release');
  });

  it('leaves the sections to write', () => {
    const markdown = postmortemMarkdown({ ...source, events: [] }, labels);

    for (const key of ['impact', 'rootCause', 'wentWell', 'wentWrong', 'lucky', 'actionItems']) {
      expect(markdown).toContain(`## L-${key}`);
    }
  });
});
