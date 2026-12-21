/** what the admin account pages show of a subscription */
export interface Subscription {
  id: string;
  organization_id: string;
  type: string;
  active: boolean;
  expires: string;
}
