import { GetAllDomains } from '$lib/wailsjs/go/main/App';

export const prerender = false;

export async function load() {
	const domains = await GetAllDomains();
	return { domains };
}
