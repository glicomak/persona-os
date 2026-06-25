import { GetDomain, GetPhases } from '$lib/wailsjs/go/main/App';

export async function load({ params }: { params: { domainId: string } }) {
	const [domain, phases] = await Promise.all([
		GetDomain(params.domainId),
		GetPhases(params.domainId),
	]);

	return { domain, phases };
}
