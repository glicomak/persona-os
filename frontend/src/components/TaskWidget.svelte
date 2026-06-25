<script lang="ts">
	import { formatDisplayDate, getTaskTimeElapsed } from '$lib/date';
	import { navigateTo } from '$lib/navigation';
	import { formatUuid } from '$lib/uuid';
	import type { types } from '$lib/wailsjs/go/models';

	import TaskActions from './TaskActions.svelte';

	let {
		task,
		now,
		domainId,
		phaseId,
		onStatusChange,
		nextPhaseId,
		previousPhaseId,
		onMovePhase,
	}: {
		task: types.Task;
		now: number;
		domainId: string;
		phaseId: string;
		onStatusChange: (status: 'draft' | 'active' | 'completed') => void;
		nextPhaseId: string | null;
		previousPhaseId: string | null;
		onMovePhase: (phaseId: string) => void;
	} = $props();

	const href = $derived(`/domains/${domainId}/phases/${phaseId}/tasks/${formatUuid(task.id)}`);

	function openTask(event: MouseEvent): void {
		event.preventDefault();
		void navigateTo(href);
	}

	const status = $derived(task.status || 'draft');

	const statusClass = $derived(
		status === 'active' ? 'text-amber-400' :
		status === 'completed' ? 'text-green-400' :
		'text-gray-400',
	);

	const elapsed = $derived(getTaskTimeElapsed(task.startDate, task.endDate, now));

	const barClass = $derived(
		status === 'completed' ? 'bg-green-400' :
		elapsed >= 1 ? 'bg-red-400' :
		elapsed > 0 ? 'bg-amber-400' :
		'bg-gray-500',
	);
</script>

<div class="grid grid-cols-[3rem_1fr_3fr_8rem_7rem_7rem_9rem_8rem] gap-x-4 px-4 py-2 w-full items-center">
	<span class="font-mono text-gray-400">{task.index}</span>
	<a {href} class="truncate hover:underline" onclick={openTask}>{task.name}</a>
	<span class="truncate text-gray-400">{task.description}</span>
	<span class="truncate capitalize {statusClass}">{status}</span>
	<span>{formatDisplayDate(task.startDate)}</span>
	<span>{formatDisplayDate(task.endDate)}</span>
	<div class="h-2 w-full overflow-hidden rounded-full bg-gray-700" aria-hidden="true">
		<div class="h-full rounded-full {barClass}" style:width="{elapsed * 100}%"></div>
	</div>
	<TaskActions
		{status}
		{onStatusChange}
		{nextPhaseId}
		{previousPhaseId}
		{onMovePhase}
	/>
</div>
