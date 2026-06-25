<script lang="ts">
	import { invalidateAll } from '$app/navigation';

	import DomainForm from '$components/DomainForm.svelte';
	import PhaseWidget from '$components/PhaseWidget.svelte';
	import { formatDateForWails } from '$lib/date';
	import { formatUuid } from '$lib/uuid';
	import { UpdateDomain } from '$lib/wailsjs/go/main/App';
	import { types } from '$lib/wailsjs/go/models';

	let { children, data }: {
		children: any,
		data: { domain: types.Domain, phases: types.Phase[] },
	} = $props();

	const sortedPhases = $derived([...data.phases].sort((a, b) => b.index - a.index));

	const domainFormValues = $derived({
		code: data.domain.code,
		name: data.domain.name,
		description: data.domain.description,
		bgColor: data.domain.bgColor,
		fgColor: data.domain.fgColor,
	});

	async function editDomain(values: {
		code: string,
		name: string,
		description: string,
		bgColor: string,
		fgColor: string,
	}): Promise<void> {
		await UpdateDomain(formatUuid(data.domain.id), {
			code: values.code,
			name: values.name,
			description: values.description,
			bgColor: values.bgColor,
			fgColor: values.fgColor,
		});
		await invalidateAll();
	}
</script>

<main>
	<div class="section">
		<h1>{data.domain.name}</h1>
		<p>{data.domain.description}</p>
	</div>
	<div class="section">
		<DomainForm
			initialValues={domainFormValues}
			submitLabel="Save Domain"
			resetOnSubmit={false}
			onSubmit={editDomain}
		/>
	</div>
	<div class="section flex flex-wrap gap-4">
		{#if sortedPhases.length === 0}
			<p class="empty-state">No phases yet.</p>
		{:else}
			{#each sortedPhases as phase}
				<PhaseWidget domain={data.domain} {phase} />
			{/each}
		{/if}
	</div>
</main>

{@render children()}
