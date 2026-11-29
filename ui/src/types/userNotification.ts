export type UserNotification = {
  id: string;
  type: string;
  referenceId: string | null;
  data: Record<string, string>;
  read: boolean;
  createdDate: string;
  expireDate: string;
};

export type NotificationAction = 'read' | 'unread' | 'dismiss';

export type UserInvite = {
  inviteId: string;
  inviteType: string;
  name: string;
  role: string;
  expireDate: string;
};
