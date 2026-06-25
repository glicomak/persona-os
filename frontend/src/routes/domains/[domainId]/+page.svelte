<script lang="ts">
	import { invalidateAll } from '$app/navigation';

	import PhaseForm from '$components/PhaseForm.svelte';
	import { formatDateForWails } from '$lib/date';
	import { CreatePhase } from '$lib/wailsjs/go/main/App';
	import { types } from '$lib/wailsjs/go/models';

	let { params }: { params: { domainId: string } } = $props();

	async function addPhase(
		description: string,
		startDate: string,
		endDate: string,
	): Promise<void> {
		await CreatePhase(new types.PhaseSpec({
			domainId: params.domainId,
			description,
			startDate: formatDateForWails(startDate),
			endDate: formatDateForWails(endDate),
		}));
		await invalidateAll();
	}
</script>

<div class="section">
	<PhaseForm
		onSubmit={(values) => addPhase(values.description, values.startDate, values.endDate)}
	/>
</div>
