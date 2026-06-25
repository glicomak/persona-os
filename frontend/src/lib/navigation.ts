import { goto } from '$app/navigation';

import { SetLastRoute } from '$lib/wailsjs/go/main/App';

function normalizePath(url: string): string {
	const path = url.startsWith('/') ? url : `/${url}`;
	return path.replace(/\/+$/, '') || '/';
}

export async function navigateTo(url: string): Promise<void> {
	const path = normalizePath(url);
	await SetLastRoute(path);
	await goto(path);
}
