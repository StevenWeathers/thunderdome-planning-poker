/** the kinds of file the app keeps, in the order they are shown */
export const storageKinds = [
  'project_image',
  'wiki_image',
  'wiki_file',
  'item_attachment',
  'story_attachment',
  'risk_attachment',
  'test_attachment',
  'poker_image',
  'entity_logo',
  'user_avatar',
] as const;

export type StorageKind = (typeof storageKinds)[number];

export type StorageOwnerType = 'organization' | 'team' | 'user';

export interface StorageTotals {
  totalBytes: number;
  byKind: Record<StorageKind, number>;
}

export interface StorageOwner extends StorageTotals {
  id: string;
  name: string;
}

export interface StorageLimitUse {
  type: 'project' | 'organization' | 'department' | 'team';
  id: string;
  name: string;
  organizationId?: string;
  measure: 'images' | 'attachments';
  usedBytes: number;
  limitBytes: number;
  percent: number;
  nearLimit: boolean;
}
