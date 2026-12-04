export interface IntegrationProvider {
  id: string;
  name: string;
  requiresHttps: boolean;
  accountRequired: boolean;
  /** a tool that can only be read from, so there are no updates to allow */
  readOnly?: boolean;
}

export interface ExternalIssue {
  key: string;
  title: string;
  type?: string;
  priority?: string;
}

export interface IssueContainer {
  key: string;
  name: string;
}

export interface IssueType {
  id: string;
  name: string;
}

export interface IssueLink {
  id: string;
  recordId: string;
  key: string;
  url: string;
  title: string;
  state: 'linked' | 'pending' | 'unknown';
}

export interface EstimateField {
  id: string;
  name: string;
  recommended?: boolean;
}

export interface StoryEstimate {
  storyId: string;
  externalKey: string;
  url: string;
  state: '' | 'pending' | 'running' | 'sent' | 'failed' | 'skipped';
  reason: string;
  detail: string;
  value: string;
}

export interface Connection {
  id: string;
  userId: string;
  provider: string;
  authType: 'token' | 'oauth';
  name: string;
  baseUrl: string;
  account: string;
  status: 'ok' | 'reconnect';
  access: 'read' | 'write';
  lastUsedAt: string | null;
  lastUsedFor: string;
  lastError: string;
  expiresAt: string | null;
}

export interface PageParent {
  id: string;
  title: string;
}

export interface PublishedPage {
  id: string;
  title: string;
  url: string;
}
