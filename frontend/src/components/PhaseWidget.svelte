<script lang="ts">
	import { todayIsBetween } from '$lib/date';
	import { navigateTo } from '$lib/navigation';
	import { formatAsRoman } from '$lib/number';
	import { formatUuid } from '$lib/uuid';
	import type { types } from '$lib/wailsjs/go/models';

	let { domain, phase }: { domain: types.Domain, phase: types.Phase } = $props();

	const taskCount = $derived(phase.activeTasks.length + phase.draftTasks.length);
	const href = $derived(`/domains/${formatUuid(phase.domainId)}/phases/${formatUuid(phase.id)}`);

	function openPhase(event: MouseEvent): void {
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
		<span class="inline-flex items-center gap-2">
			<a {href} onclick={openPhase}>
				<span class="font-mono">{formatAsRoman(phase.index)}</span>
				{#if phase.status === 'active'}
					<span>·</span>
					<span>Active</span>
				{/if}
				{#if todayIsBetween(phase.startDate, phase.endDate)}
					<span>·</span>
					<span>Current</span>
				{/if}
			</a>
		</span>
	</div>
	{#if taskCount > 0}
		<div
			style:background-color={domain.fgColor}
			style:color={domain.bgColor}
			style:box-shadow="inset 0 0 0 1px {domain.bgColor}"
			class="w-fit px-4 py-2"
		>
			{phase.activeTasks.length} + {phase.draftTasks.length}
		</div>
	{/if}
</div>
