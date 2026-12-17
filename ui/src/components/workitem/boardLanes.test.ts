import { describe, expect, it } from 'vitest';
import { boardLanes, cardFieldValues, fieldLanes, hasRows, limitState, type LaneNames } from './boardLanes';
import type { CustomField, WorkItem } from '../../types/workitem';

const FID = '11111111-1111-4111-8111-111111111111';
const names: LaneNames = { unassigned: 'Unassigned', noEpic: 'No epic', noField: name => `No ${name}`, yes: 'Yes' };
const item = (id: string, extra: Partial<WorkItem> = {}) =>
  ({
    id,
    assignees: [],
    parentId: null,
    parentKey: '',
    parentTitle: '',
    customFields: {},
    ...extra,
  }) as unknown as WorkItem;
const field = (extra: Partial<CustomField>) =>
  ({ id: FID, name: 'Team', type: 'select', options: ['B', 'A', 'C'], ...extra }) as unknown as CustomField;

describe('hasRows', () => {
  it('needs a swimlane, and for a field one the project has', () => {
    expect(hasRows('', [])).toBe(false);
    expect(hasRows('assignee', [])).toBe(true);
    expect(hasRows('cf.11111111-1111-4111-8111-111111111111', [])).toBe(false);
    expect(hasRows('cf.11111111-1111-4111-8111-111111111111', [field({})])).toBe(true);
  });
});

describe('boardLanes', () => {
  it('is one row without swimlanes', () => {
    const items = [item('1')];
    expect(boardLanes(items, '', [], names)).toEqual([{ key: '', name: '', items }]);
  });

  it('groups by first assignee, sorted, with those of nobody last', () => {
    const z = { id: 'z', name: 'Zed' };
    const a = { id: 'a', name: 'Amy' };
    const lanes = boardLanes(
      [item('1', { assignees: [z, a] as any }), item('2'), item('3', { assignees: [a] as any })],
      'assignee',
      [],
      names,
    );
    expect(lanes.map(lane => [lane.name, lane.items.map(each => each.id)])).toEqual([
      ['Amy', ['3']],
      ['Zed', ['1']],
      ['Unassigned', ['2']],
    ]);
  });

  it('groups by epic and names a row by key and title', () => {
    const lanes = boardLanes(
      [item('1', { parentId: 'e', parentKey: 'APP-1', parentTitle: 'Login' }), item('2')],
      'epic',
      [],
      names,
    );
    expect(lanes.map(lane => lane.name)).toEqual(['APP-1 Login', 'No epic']);
  });

  it('leaves out the row of nobody when everyone has one', () => {
    const lanes = boardLanes([item('1', { parentId: 'e', parentKey: 'K' })], 'epic', [], names);
    expect(lanes.map(lane => lane.key)).toEqual(['e']);
  });
});

describe('fieldLanes', () => {
  it('keeps the field order, drops empty choices and adds the row of none', () => {
    const lanes = fieldLanes(
      FID,
      [item('1', { customFields: { [FID]: 'C' } }), item('2', { customFields: { [FID]: 'B' } }), item('3')],
      [field({})],
      names,
    );
    expect(lanes.map(lane => [lane.name, lane.items.map(each => each.id)])).toEqual([
      ['B', ['2']],
      ['C', ['1']],
      ['No Team', ['3']],
    ]);
  });

  it('names the row of a checkbox Yes', () => {
    const lanes = fieldLanes(FID, [item('1', { customFields: { [FID]: true } })], [field({ type: 'checkbox' })], names);
    expect(lanes.map(lane => lane.name)).toEqual(['Yes']);
  });

  it('is one row for a field that is gone', () => {
    expect(fieldLanes('x', [item('1')], [], names)).toHaveLength(1);
  });
});

describe('limitState', () => {
  it.each([
    [3, undefined, ''],
    [3, 0, ''],
    [2, 3, ''],
    [3, 3, 'at'],
    [4, 3, 'over'],
  ])('%i cards of %s is %s', (count, limit, expected) => {
    expect(limitState(count, limit as number | undefined)).toBe(expected);
  });
});

describe('cardFieldValues', () => {
  it('lists the chosen fields the card has a value for, in the chosen order', () => {
    const fields = [field({ id: 'a', name: 'A', type: 'text' }), field({ id: 'b', name: 'B', type: 'text' })];
    const LL = {} as any;
    const result = cardFieldValues(item('1', { customFields: { a: 'x', b: '' } }), ['b', 'a', 'gone'], fields, LL);
    expect(result.map(each => [each.id, each.name])).toEqual([['a', 'A']]);
  });
});
