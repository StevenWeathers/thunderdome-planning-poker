import type { CustomField, CustomFieldType } from '../../types/workitem';

export const customFieldTypes: CustomFieldType[] = [
  'text',
  'number',
  'date',
  'select',
  'multiselect',
  'checkbox',
  'person',
  'url',
];

export function customFieldTypeName(type: CustomFieldType, LL: any): string {
  const names: Record<CustomFieldType, () => string> = {
    text: () => LL.customFieldTypeText(),
    number: () => LL.customFieldTypeNumber(),
    date: () => LL.customFieldTypeDate(),
    select: () => LL.customFieldTypeSelect(),
    checkbox: () => LL.customFieldTypeCheckbox(),
    person: () => LL.customFieldTypePerson(),
    multiselect: () => LL.customFieldTypeMultiSelect(),
    url: () => LL.customFieldTypeUrl(),
  };

  return names[type]();
}

/** how a value is shown where it can't be changed */
// the names of the people custom fields may hold, by user ID
const knownPeople = new Map<string, string>();

/** keeps the names of the people a project can assign, which person fields are told by */
export function rememberPeople(people: { id: string; name: string }[]) {
  for (const person of people) {
    knownPeople.set(person.id, person.name);
  }
}

/** a person field's value as the name of the person, or the ID when they are not known */
export function customFieldPersonName(value: unknown): string {
  return knownPeople.get(String(value)) ?? String(value);
}

export function customFieldDisplay(field: CustomField, value: unknown, LL: any): string {
  if (value === undefined || value === null || value === '') {
    return field.type === 'checkbox' ? LL.no() : LL.workItemNone();
  }
  if (field.type === 'checkbox') {
    return LL.yes();
  }
  if (field.type === 'multiselect') {
    return Array.isArray(value) && value.length ? value.join(', ') : LL.workItemNone();
  }
  if (field.type === 'person') {
    return customFieldPersonName(value);
  }
  if (field.type === 'date') {
    return new Date(String(value)).toLocaleDateString(undefined, { timeZone: 'UTC' });
  }

  return String(value);
}

// the names of the custom fields seen so far, by field ID, so that an error naming one can say which it is
const knownNames = new Map<string, string>();

/** keeps the names of fields just loaded, for messages that are given only their reference */
export function rememberCustomFields(fields: CustomField[]) {
  for (const field of fields) {
    knownNames.set(field.id, field.name);
  }
}

/** the name of the field a reference, cf.<fieldId>, names, or what to call one not known */
export function customFieldRefName(ref: string, LL: any, fields: CustomField[] = []): string {
  const id = ref.replace(/^cf\./, '');

  return fields.find(field => field.id === id)?.name ?? knownNames.get(id) ?? LL.customFieldDeleted();
}

/** whether items of the type have the field, which is so for every type when the field isn't limited to some */
export function customFieldAppliesTo(field: CustomField, typeId: string): boolean {
  return !field.typeIds?.length || field.typeIds.includes(typeId);
}
