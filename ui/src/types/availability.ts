export type AvailabilityUser = { id: string; name: string; avatar: string; gravatarHash: string; pictureUrl: string };

/** when a person works, as weekday numbers from 0 for Sunday to 6 */
export type Availability = {
  workingDays: number[];
  focusPercent: number;
};

export type TeamMemberAvailability = Availability & { user: AvailabilityUser };

/** dates only, never a reason */
export type TimeOff = {
  id: string;
  user: AvailabilityUser;
  startDate: string;
  endDate: string;
};

export type HolidayScope = 'team' | 'department' | 'organization';

export type Holiday = {
  id: string;
  name: string;
  date: string;
  scope: HolidayScope;
};
