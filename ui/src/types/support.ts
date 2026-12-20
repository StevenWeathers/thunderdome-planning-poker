// a support ticket as its submitter is shown it
export interface UserSupportTicket {
  id: string;
  inquiry: string;
  resolvedAt: string | null;
  createdAt: string;
  updatedAt: string;
}
