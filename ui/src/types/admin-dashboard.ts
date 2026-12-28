import type { DeliveryOverview } from './delivery';
import type { SystemStatus } from './system';

export interface ActiveSessions {
  sessions: number;
  users: number;
}

export interface StatsOverview {
  registeredUserCount: number;
  unregisteredUserCount: number;
  organizationCount: number;
  teamCount: number;
  projectCount: number;
  activeSubscriptionCount: number;
  openSupportTicketCount: number;
  active: {
    poker: ActiveSessions;
    retro: ActiveSessions;
    sprintReview: ActiveSessions;
    storyboard: ActiveSessions;
  };
}

/** one of what the dashboard reads: null until it answers */
export interface Read<T> {
  data: T | null;
  failed: boolean;
}

export interface DashboardReads {
  overview: Read<StatsOverview>;
  delivery: Read<DeliveryOverview>;
  system: Read<SystemStatus>;
  storage: Read<{ nearLimitCount: number }>;
}
