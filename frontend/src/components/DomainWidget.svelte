<script lang="ts">
	import { navigateTo } from '$lib/navigation';
	import { formatUuid } from '$lib/uuid';
	import type { types } from '$lib/wailsjs/go/models';

	let { domain }: { domain: types.Domain } = $props();

	const taskCount = $derived(domain.activeTasks.length + domain.draftTasks.length);
	const href = $derived(`/domains/${formatUuid(domain.id)}`);

	function openDomain(event: MouseEvent): void {
		event.preventDefault();
		void navigateTo(href);
	}
</script>

<div class="inline-flex items-center">
	<div
		style:background-color={domain.bgColor}
		style:color={domain.fgColor}
		class="w-fit px-4 py-2"
	>
		<a {href} onclick={openDomain}>
			<span class="font-mono">{domain.code}</span>
			<span>·</span>
			<span>{domain.name}</span>
		</a>
	</div>
	{#if taskCount > 0}
		<div
			style:background-color={domain.fgColor}
			style:color={domain.bgColor}
			style:box-shadow="inset 0 0 0 1px {domain.bgColor}"
			class="w-fit px-4 py-2"
		>
			{domain.activeTasks.length} + {domain.draftTasks.length}
		</div>
	{/if}
</div>
