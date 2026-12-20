export interface SupportTicketMessage {
  id: string;
  fromAdmin: boolean;
  body: string;
  createdAt: string;
  isResolution?: boolean;
  // only given to admins
  userId?: string | null;
  authorName?: string;
}

// a support ticket as its submitter is shown it
export interface UserSupportTicket {
  id: string;
  inquiry: string;
  resolvedAt: string | null;
  createdAt: string;
  updatedAt: string;
  // only given when getting one ticket
  resolution?: string | null;
  messages?: SupportTicketMessage[];
}
