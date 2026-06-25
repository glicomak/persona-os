<script lang="ts">
	import DomainWidget from '$components/DomainWidget.svelte';
	import type { types } from '$lib/wailsjs/go/models';

	let { children, data }: {
		children: any,
		data: { domains: types.Domain[] },
	} = $props();

	const sortedDomains = $derived(
		[...data.domains].sort((a, b) => {
			const byTasks = (b.activeTasks.length + b.draftTasks.length) - (a.activeTasks.length + a.draftTasks.length);
			if (byTasks !== 0) return byTasks;
			return a.code.localeCompare(b.code);
		}),
	);
</script>

<main>
	<div class="section">
		<h1>Tasks</h1>
	</div>
	<div class="section flex flex-wrap gap-4">
		{#if sortedDomains.length === 0}
			<p class="empty-state">No domains yet.</p>
		{:else}
			{#each sortedDomains as domain}
				<DomainWidget {domain} />
			{/each}
		{/if}
	</div>
</main>

{@render children()}
