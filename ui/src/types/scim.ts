export interface ScimStatus {
  config: {
    organizationId: string;
    tokenCreatedDate: string;
    lastUsedDate: string | null;
    appliedDate: string | null;
    reportingRoleId: string;
  } | null;
  ready: boolean;
  baseUrl: string;
}

export interface ScimAction {
  kind: string;
  scimId: string;
  userId: string;
  email: string;
  name: string;
  from: string;
  to: string;
  fromName: string;
  toName: string;
  roleId: string;
  givesRole: boolean;
  reason: string;
}

export interface ScimPreview {
  version: string;
  actions: ScimAction[];
  unmatchedDepartments: string[];
  overLimit: boolean;
}

export interface ScimWaitingUser {
  id: string;
  userName: string;
  name: string;
  held: boolean;
  deleted: boolean;
  issue: string;
}

export interface ScimAuditEvent {
  id: string;
  actor: string;
  event: string;
  email: string;
  detail: string;
  createdDate: string;
}

export interface ScimSyncedFields {
  userId: string;
  title: string;
  departmentId: string;
  leadId: string;
}
