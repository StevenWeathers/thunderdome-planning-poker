export interface OrgSSOConfig {
  organizationId: string;
  issuerUrl: string;
  clientId: string;
  clientSecretSet: boolean;
  enabled: boolean;
  enforced: boolean;
  breakGlassUserId: string | null;
  tested: boolean;
  testedAt: string | null;
  createdAt: string;
  updatedAt: string;
}

export type OrgSSODomainStatus = 'pending' | 'verified' | 'failing';

export interface OrgSSODomain {
  id: string;
  domain: string;
  recordName: string;
  recordValue: string;
  status: OrgSSODomainStatus;
  verifiedAt: string | null;
  lastCheckedAt: string | null;
  failingSince: string | null;
  createdAt: string;
}

export interface OrgSSOSettings {
  config: OrgSSOConfig | null;
  domains: OrgSSODomain[];
  redirectUri: string;
  emailConfirmation: boolean;
  // accounts in the verified domains that haven't linked to SSO yet
  unlinkedAccounts: number;
}

export interface OrgSSOAuditEvent {
  id: string;
  userId: string | null;
  userName: string;
  event: string;
  detail: Record<string, string>;
  createdAt: string;
}

export interface OrgSSOLinkOption {
  organizationId: string;
  organizationName: string;
  linked: boolean;
}

/** Why organization SSO can't be used on the instance, from the server's configuration */
export type OrgSSOUnavailableReason = 'disabled' | 'auth_method' | 'organizations' | 'aes_key';

export interface OrgSSOAdminStatus {
  available: boolean;
  reasons: OrgSSOUnavailableReason[];
  emailConfirmation: boolean;
  subscriptionRequired: boolean;
  allowedPrivateNetworks: number;
}

export interface OrgSSOOverview {
  organizationId: string;
  organizationName: string;
  issuerUrl: string;
  enabled: boolean;
  enforced: boolean;
  tested: boolean;
  breakGlassName: string;
  subscribed: boolean;
  domainsVerified: number;
  domainsFailing: number;
  domainsPending: number;
  linkedAccounts: number;
  unlinkedAccounts: number;
  createdAt: string;
  updatedAt: string;
}
