import { redirect } from '@sveltejs/kit';

import { GetLastRoute } from '$lib/wailsjs/go/main/App';

export const ssr = false;

function normalizePath(url: string): string {
	const path = url.startsWith('/') ? url : `/${url}`;
	return path.replace(/\/+$/, '') || '/';
}

export async function load() {
	let lastRoute = '';
	try {
		lastRoute = normalizePath(await GetLastRoute());
	} catch {
		// Fall through to the default route if bindings are not ready yet.
	}

	if (lastRoute && lastRoute !== '/') {
		redirect(307, lastRoute);
	}

	redirect(307, '/domains');
}
