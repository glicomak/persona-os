<script lang="ts">
	import { formatUuid } from '$lib/uuid';
	import type { types } from '$lib/wailsjs/go/models';

	import TaskWidget from './TaskWidget.svelte';

	let {
		tasks,
		domainId,
		phaseId,
		onTaskStatusChange,
		nextPhaseId,
		previousPhaseId,
		onTaskMove,
	}: {
		tasks: types.Task[];
		domainId: string;
		phaseId: string;
		onTaskStatusChange: (taskId: string, status: 'draft' | 'active' | 'completed') => void;
		nextPhaseId: string | null;
		previousPhaseId: string | null;
		onTaskMove: (taskId: string, phaseId: string) => void;
	} = $props();

	let now = $state(Date.now());

	$effect(() => {
		const interval = setInterval(() => {
			now = Date.now();
		}, 1000);

		return () => clearInterval(interval);
	});
</script>

<div class="w-full">
	{#if tasks.length === 0}
		<p class="empty-state">No tasks yet.</p>
	{:else}
		<div class="grid grid-cols-[3rem_1fr_3fr_8rem_7rem_7rem_9rem_8rem] gap-x-4 px-4 py-2 w-full items-center text-gray-500">
			<span>#</span>
			<span>Name</span>
			<span>Description</span>
			<span>Status</span>
			<span>Start</span>
			<span>End</span>
			<span>Progress</span>
			<span>Actions</span>
		</div>
		{#each tasks as task (formatUuid(task.id))}
			<TaskWidget
				{task}
				{now}
				{domainId}
				{phaseId}
				{nextPhaseId}
				{previousPhaseId}
				onStatusChange={(status) => onTaskStatusChange(formatUuid(task.id), status)}
				onMovePhase={(phaseId) => onTaskMove(formatUuid(task.id), phaseId)}
			/>
		{/each}
	{/if}
</div>
