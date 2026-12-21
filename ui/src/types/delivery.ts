export type DeliveryQueue = 'invite' | 'email' | 'notification' | 'feedback' | 'webhook' | 'integration';

export interface DeliveryQueueSummary {
  queue: DeliveryQueue;
  pending: number;
  failed: number;
}

export interface DeliveryOverview {
  smtpEnabled: boolean;
  queues: DeliveryQueueSummary[];
}

export interface DeliveryItem {
  id: string;
  recipient: string;
  type: string;
  attempts: number;
  failed: boolean;
  lastAttemptDate: string | null;
  error: string;
  createdDate: string;
  owner?: string;
  ownerType?: 'project' | 'organization' | 'department' | 'team' | 'game';
  provider?: string;
  status?: number;
  reason?: string;
  state?: 'running' | 'held';
  nextAttemptDate?: string;
}
