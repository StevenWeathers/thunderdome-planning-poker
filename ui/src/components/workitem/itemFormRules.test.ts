import { describe, expect, it } from 'vitest';
import { buildCreateBody, defaultStatusFor, mergeTemplate, type CreateForm } from './itemFormRules';
import type { ItemTemplate } from '../../types/workitem';

describe('defaultStatusFor', () => {
  const statuses = [
    { id: 'todo' },
    { id: 'draft', isGlobal: true, key: 'draft' },
    { id: 'inv', isGlobal: true, key: 'investigating' },
    { id: 'custom-draft', isGlobal: false, key: 'draft' },
  ];

  it('starts a requirement as draft and an incident as investigating', () => {
    expect(defaultStatusFor({ id: 'r', isRequirement: true }, statuses)).toBe('draft');
    expect(defaultStatusFor({ id: 'i', isIncident: true }, statuses)).toBe('inv');
  });

  it('falls back to the first status', () => {
    expect(defaultStatusFor({ id: 's' }, statuses)).toBe('todo');
    expect(defaultStatusFor({ id: 'r', isRequirement: true }, [{ id: 'a' }])).toBe('a');
    expect(defaultStatusFor(undefined, [])).toBe('');
  });
});

describe('mergeTemplate', () => {
  const template = (extra: Partial<ItemTemplate> = {}) =>
    ({
      titlePrefix: '',
      typeId: '',
      priorityId: '',
      storyPoints: '',
      labels: [],
      description: '',
      customFields: {},
      ...extra,
    }) as ItemTemplate;
  const now = {
    title: 'Fix it',
    typeId: 'story',
    labels: ['Bug'],
    types: [{ id: 'story' }, { id: 'task' }],
    priorities: [{ id: 'high' }],
    customFieldIdsFor: (id: string) => (id === 'task' ? ['f1', 'f2'] : ['f1']),
  };

  it('says only the title for an empty template', () => {
    expect(mergeTemplate(template(), undefined, now)).toEqual({ title: 'Fix it' });
  });

  it('swaps the prefix of the template chosen before', () => {
    const fill = mergeTemplate(
      template({ titlePrefix: 'B: ' }),
      { titlePrefix: 'A: ' },
      { ...now, title: 'A: Fix it' },
    );
    expect(fill.title).toBe('B: Fix it');
  });

  it('keeps a title that does not start with the old prefix', () => {
    const fill = mergeTemplate(template({ titlePrefix: 'B: ' }), { titlePrefix: 'A: ' }, now);
    expect(fill.title).toBe('B: Fix it');
  });

  it('skips a type or priority the project does not offer, and the same type', () => {
    expect(mergeTemplate(template({ typeId: 'gone', priorityId: 'gone' }), undefined, now)).toEqual({
      title: 'Fix it',
    });
    expect(mergeTemplate(template({ typeId: 'story' }), undefined, now).typeId).toBeUndefined();
    const fill = mergeTemplate(template({ typeId: 'task', priorityId: 'high', storyPoints: '5' }), undefined, now);
    expect([fill.typeId, fill.priorityId, fill.storyPoints]).toEqual(['task', 'high', '5']);
  });

  it('adds labels without repeating one, ignoring case', () => {
    expect(mergeTemplate(template({ labels: ['bug', 'New'] }), undefined, now).labels).toEqual(['Bug', 'New']);
  });

  it('presets only the custom fields asked for the type the item will have', () => {
    const custom = { f1: 'a', f2: 'b', gone: 'c' } as any;
    expect(mergeTemplate(template({ customFields: custom }), undefined, now).customValues).toEqual({ f1: 'a' });
    expect(mergeTemplate(template({ typeId: 'task', customFields: custom }), undefined, now).customValues).toEqual({
      f1: 'a',
      f2: 'b',
    });
  });
});

describe('buildCreateBody', () => {
  const form: CreateForm = {
    title: 'T',
    typeId: 'story',
    statusId: 's',
    priorityId: '',
    parentId: '',
    description: '',
    storyPoints: '',
    originalEstimate: '',
    techDebt: false,
    debtImpact: '',
    debtEffort: '',
    startDate: '',
    endDate: '',
    externalReferenceId: '',
    externalReferenceLink: '',
    assigneeIds: [],
    labels: [],
    reporterId: 'u',
    customValues: {},
    templateId: '',
    releaseId: null,
    sprintId: null,
  };

  it('leaves out what only counts when chosen', () => {
    const body = buildCreateBody(form);
    for (const key of ['techDebt', 'debtImpact', 'customFields', 'templateId', 'releaseId', 'sprintId']) {
      expect(body).not.toHaveProperty(key);
    }
    expect(body.originalEstimateHours).toBe(0);
  });

  it('includes them when chosen, and an empty release or sprint clears', () => {
    const body = buildCreateBody({
      ...form,
      techDebt: true,
      debtImpact: 'high' as any,
      originalEstimate: '2.5',
      customValues: { f: 'x' } as any,
      templateId: 't',
      releaseId: '',
      sprintId: 'sp',
    });
    expect(body).toMatchObject({
      techDebt: true,
      debtImpact: 'high',
      originalEstimateHours: 2.5,
      customFields: { f: 'x' },
      templateId: 't',
      releaseId: '',
      sprintId: 'sp',
    });
  });
});
