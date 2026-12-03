import type { CustomField, CustomFieldType } from '../../types/workitem';

export const customFieldTypes: CustomFieldType[] = ['text', 'number', 'date', 'select', 'checkbox'];

export function customFieldTypeName(type: CustomFieldType, LL: any): string {
  const names: Record<CustomFieldType, () => string> = {
    text: () => LL.customFieldTypeText(),
    number: () => LL.customFieldTypeNumber(),
    date: () => LL.customFieldTypeDate(),
    select: () => LL.customFieldTypeSelect(),
    checkbox: () => LL.customFieldTypeCheckbox(),
  };

  return names[type]();
}

/** how a value is shown where it can't be changed */
export function customFieldDisplay(field: CustomField, value: unknown, LL: any): string {
  if (value === undefined || value === null || value === '') {
    return field.type === 'checkbox' ? LL.no() : LL.workItemNone();
  }
  if (field.type === 'checkbox') {
    return LL.yes();
  }
  if (field.type === 'date') {
    return new Date(String(value)).toLocaleDateString(undefined, { timeZone: 'UTC' });
  }

  return String(value);
}
