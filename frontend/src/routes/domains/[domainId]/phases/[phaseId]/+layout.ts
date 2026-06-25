import { GetPhase, GetPhases, GetTasks } from '$lib/wailsjs/go/main/App';

export async function load({ params }: { params: { domainId: string, phaseId: string } }) {
	const [phase, phases, tasks] = await Promise.all([
		GetPhase(params.phaseId),
		GetPhases(params.domainId),
		GetTasks(params.phaseId),
	]);

	return { phase, phases, tasks };
}
