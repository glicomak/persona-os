<script lang="ts">
	type TaskStatus = 'draft' | 'active' | 'completed';

	let {
		status,
		onStatusChange,
		nextPhaseId,
		previousPhaseId,
		onMovePhase,
	}: {
		status: string;
		onStatusChange: (status: TaskStatus) => void;
		nextPhaseId: string | null;
		previousPhaseId: string | null;
		onMovePhase: (phaseId: string) => void;
	} = $props();

	const currentStatus = $derived((status || 'draft') as TaskStatus);
</script>

<div class="flex items-center gap-1">
	{#if nextPhaseId}
		<button
			type="button"
			class="task-action text-gray-400"
			aria-label="Move task to next phase"
			title="Move to next phase"
			onclick={() => onMovePhase(nextPhaseId)}
		>
			<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.75" aria-hidden="true">
				<path d="M10 3 5 8l5 5" stroke-linecap="round" stroke-linejoin="round" />
			</svg>
		</button>
	{/if}
	{#if previousPhaseId}
		<button
			type="button"
			class="task-action text-gray-400"
			aria-label="Move task to previous phase"
			title="Move to previous phase"
			onclick={() => onMovePhase(previousPhaseId)}
		>
			<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.75" aria-hidden="true">
				<path d="M6 3l5 5-5 5" stroke-linecap="round" stroke-linejoin="round" />
			</svg>
		</button>
	{/if}
	{#if currentStatus === 'draft'}
		<button
			type="button"
			class="task-action text-amber-400"
			aria-label="Activate task"
			title="Activate"
			onclick={() => onStatusChange('active')}
		>
			<svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
				<path d="M4 2.5v11l9-5.5-9-5.5z" />
			</svg>
		</button>
	{:else if currentStatus === 'active'}
		<button
			type="button"
			class="task-action text-green-400"
			aria-label="Complete task"
			title="Complete"
			onclick={() => onStatusChange('completed')}
		>
			<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.75" aria-hidden="true">
				<path d="M3.5 8.5 6.5 11.5 12.5 4.5" stroke-linecap="round" stroke-linejoin="round" />
			</svg>
		</button>
		<button
			type="button"
			class="task-action text-gray-400"
			aria-label="Move task to draft"
			title="Move to draft"
			onclick={() => onStatusChange('draft')}
		>
			<svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
				<path d="M4 3h2v10H4V3zm6 0h2v10h-2V3z" />
			</svg>
		</button>
	{:else}
		<button
			type="button"
			class="task-action text-amber-400"
			aria-label="Reopen task"
			title="Reopen"
			onclick={() => onStatusChange('active')}
		>
			<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
				<path d="M3.5 8a4.5 4.5 0 1 0 1.3-3.2" stroke-linecap="round" />
				<path d="M3.5 4.5V8h3.5" stroke-linecap="round" stroke-linejoin="round" />
			</svg>
		</button>
	{/if}
</div>

<style>
	.task-action {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 1.75rem;
		height: 1.75rem;
		cursor: pointer;
		background: transparent;
		border: 0;
		padding: 0;
	}

	.task-action:hover {
		opacity: 0.8;
	}

	.task-action svg {
		width: 1rem;
		height: 1rem;
	}
</style>
