interface Day {
  availability: { user: { id: string }; workingDays: number[] }[];
  timeOff: { user: { id: string }; startDate: string; endDate: string }[];
  holidays: { date: string }[];
}

/** the IDs of the team members who aren't working on the day, YYYY-MM-DD */
export function whoIsOut(date: string, { availability, timeOff, holidays }: Day): Set<string> {
  // 0 for Sunday to 6 for Saturday, as working days are stored
  const weekday = new Date(`${date}T00:00:00Z`).getUTCDay();
  const holiday = holidays.some(entry => entry.date === date);

  return new Set([
    ...availability.filter(member => holiday || !member.workingDays.includes(weekday)).map(member => member.user.id),
    ...timeOff.filter(off => off.startDate <= date && date <= off.endDate).map(off => off.user.id),
  ]);
}
