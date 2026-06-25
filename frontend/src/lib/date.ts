export function formatDateForWails(date: string): string {
	if (/^\d{4}-\d{2}-\d{2}$/.test(date)) {
		return `${date}T00:00:00Z`;
	}
	return date;
}

function parseCalendarDate(date: unknown): Date | null {
	if (!date) return null;

	const iso = typeof date === 'string' ? date : new Date(date as string).toISOString();
	const match = iso.match(/^(\d{4})-(\d{2})-(\d{2})/);
	if (!match) return null;

	return new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
}

export function formatInputDate(date: unknown): string {
	const parsed = parseCalendarDate(date);
	if (!parsed) return '';

	return toInputDateString(parsed);
}

export function parseInputDate(value: string): Date | null {
	if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return null;

	const match = value.match(/^(\d{4})-(\d{2})-(\d{2})$/);
	if (!match) return null;

	return new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
}

export function toInputDateString(date: Date): string {
	const year = date.getFullYear();
	const month = String(date.getMonth() + 1).padStart(2, '0');
	const day = String(date.getDate()).padStart(2, '0');
	return `${year}-${month}-${day}`;
}

export function formatDisplayDate(date: unknown): string {
	const parsed = parseCalendarDate(date);
	if (!parsed) return '';

	return parsed.toLocaleDateString('en-US', {
		month: 'long',
		day: 'numeric',
		year: 'numeric',
	});
}

function localDayBounds(date: unknown): { start: Date; end: Date } | null {
	const parsed = parseCalendarDate(date);
	if (!parsed) return null;

	return {
		start: new Date(parsed.getFullYear(), parsed.getMonth(), parsed.getDate(), 0, 0, 0, 0),
		end: new Date(parsed.getFullYear(), parsed.getMonth(), parsed.getDate(), 23, 59, 59, 999),
	};
}

export function getTaskTimeElapsed(startDate: unknown, endDate: unknown, now = Date.now()): number {
	const start = localDayBounds(startDate)?.start;
	const end = localDayBounds(endDate)?.end;
	if (!start || !end || end.getTime() <= start.getTime()) return 0;

	const t = now;
	if (t <= start.getTime()) return 0;
	if (t >= end.getTime()) return 1;

	return (t - start.getTime()) / (end.getTime() - start.getTime());
}

function localTodayStart(now = new Date()): Date {
	return new Date(now.getFullYear(), now.getMonth(), now.getDate(), 0, 0, 0, 0);
}

export function todayIsBetween(startDate: unknown, endDate: unknown, now = new Date()): boolean {
	const start = localDayBounds(startDate)?.start;
	const end = localDayBounds(endDate)?.start;
	if (!start || !end) return false;

	const today = localTodayStart(now);
	return start.getTime() <= today.getTime() && today.getTime() <= end.getTime();
}
