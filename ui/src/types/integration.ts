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

export interface Connection {
  id: string;
  userId: string;
  provider: string;
  authType: 'token' | 'oauth';
  name: string;
  baseUrl: string;
  account: string;
  status: 'ok' | 'reconnect';
  lastUsedAt: string | null;
  lastUsedFor: string;
  lastError: string;
  expiresAt: string | null;
}
