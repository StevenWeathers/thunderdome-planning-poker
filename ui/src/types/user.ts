import type { SupportTicketMessage } from './support';

export type User = {
  avatar: string;
  company: string;
  country: string;
  createdDate: string;
  disabled: boolean;
  email: string;
  gravatarHash: string;
  picture?: string;
  id: string;
  jobTitle: string;
  lastActive: string;
  locale: string;
  mfaEnabled: boolean;
  name: string;
  notificationsEnabled: boolean;
  /** the person has turned off shortcuts that are a single character */
  singleKeyShortcutsDisabled?: boolean;
  rank: string;
  updatedDate: string;
  verified: boolean;
  theme: string;
};

export type UserAPIKey = {
  active: boolean;
  apiKey: string;
  createdDate: string;
  id: string;
  name: string;
  prefix: string;
  updatedDate: string;
  userEmail: string;
  userId: string;
  userName: string;
};

export type SupportTicket = {
  id: string;
  userId: string | null;
  fullName: string;
  email: string;
  inquiry: string;
  assignedTo: string | null;
  resolvedAt: string | null;
  resolvedBy: string | null;
  notes: string | null;
  createdAt: string;
  updatedAt: string;
  awaitingReply?: boolean;
  resolution?: string | null;
  messages?: SupportTicketMessage[];
};

export type SessionUser = {
  avatar?: string;
  company?: string;
  country?: string;
  createdDate: string;
  disabled?: boolean;
  email?: string;
  gravatarHash?: string;
  picture?: string;
  id: string;
  jobTitle?: string;
  lastActive: string;
  locale: string;
  mfaEnabled?: boolean;
  name: string;
  notificationsEnabled?: boolean;
  singleKeyShortcutsDisabled?: boolean;
  rank: string;
  updatedDate: string;
  verified?: boolean;
  theme?: string;
  subscribed: boolean;
};

/** a viewer who has a session open without taking part in it */
export type Watcher = {
  id: string;
  name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
};

export type UserDisplay = {
  id: string;
  name: string;
  avatar?: string;
  gravatarHash?: string;
  pictureUrl?: string;
};

/** An organization, department, team or project a user belongs to, as app admins see it */
export interface AdminUserMembership {
  id: string;
  name: string;
  role: string;
  disabled: boolean;
  organizationId: string;
  organizationName: string;
  departmentId: string;
  departmentName: string;
  teamId: string;
  teamName: string;
}

export interface AdminUserMemberships {
  organizations: AdminUserMembership[];
  departments: AdminUserMembership[];
  teams: AdminUserMembership[];
  projects: AdminUserMembership[];
}

export interface AdminUserSupportTicket {
  id: string;
  createdAt: string;
  assignedTo: string | null;
  assignedToName: string;
  resolvedAt: string | null;
}
