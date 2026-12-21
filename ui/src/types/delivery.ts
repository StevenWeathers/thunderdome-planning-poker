export type DeliveryQueue = 'invite' | 'email' | 'notification' | 'feedback';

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
}
