export interface IntegrationProvider {
  id: string;
  name: string;
  requiresHttps: boolean;
  accountRequired: boolean;
}

export interface ExternalIssue {
  key: string;
  title: string;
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
