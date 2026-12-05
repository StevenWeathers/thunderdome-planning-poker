export interface ProjectWebhook {
  id: string;
  projectId: string;
  url: string;
  events: string[];
  active: boolean;
  /** why the sender turned it off: gone or failing */
  disabledReason: '' | 'gone' | 'failing';
  failingSince: string | null;
  createdAt: string;
  updatedAt: string;
  /** only in the response to making a webhook or replacing its secret */
  secret?: string;
}

export interface WebhookDelivery {
  id: string;
  webhookId: string;
  event: string;
  attempts: number;
  lastStatus: number;
  lastError: string;
  deliveredAt: string | null;
  failedAt: string | null;
  nextAttemptAt: string;
  createdAt: string;
}
