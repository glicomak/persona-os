export function formatUuid(id: string | number[]): string {
	if (typeof id === 'string') return id;

	const hex = id.map((b) => (b & 0xff).toString(16).padStart(2, '0')).join('');
	return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20, 32)}`;
}

export function parseUuid(id: string): number[] {
	const hex = id.replace(/-/g, '');
	return Array.from({ length: 16 }, (_, i) => parseInt(hex.slice(i * 2, i * 2 + 2), 16));
}
