<script lang="ts">
	import { invalidateAll } from '$app/navigation';

	import PhaseForm from '$components/PhaseForm.svelte';
	import TaskTable from '$components/TaskTable.svelte';
	import { formatDateForWails, formatDisplayDate, formatInputDate } from '$lib/date';
	import { formatAsRoman } from '$lib/number';
	import { formatUuid } from '$lib/uuid';
	import { MoveTask, SetTaskStatus, UpdatePhase } from '$lib/wailsjs/go/main/App';
	import { types } from '$lib/wailsjs/go/models';

	let { children, data, params }: {
		children: any,
		data: { domain: types.Domain, phase: types.Phase, phases: types.Phase[], tasks: types.Task[] },
		params: { domainId: string, phaseId: string },
	} = $props();

	const sortedTasks = $derived([...data.tasks].sort((a, b) => a.index - b.index));

	const nextPhaseId = $derived.by(() => {
		const next = data.phases.find((phase) => phase.index === data.phase.index + 1);
		return next ? formatUuid(next.id) : null;
	});

	const previousPhaseId = $derived.by(() => {
		const previous = data.phases.find((phase) => phase.index === data.phase.index - 1);
		return previous ? formatUuid(previous.id) : null;
	});

	const phaseFormValues = $derived({
		description: data.phase.description,
		startDate: formatInputDate(data.phase.startDate),
		endDate: formatInputDate(data.phase.endDate),
	});

	async function setTaskStatus(taskId: string, status: 'draft' | 'active' | 'completed'): Promise<void> {
		await SetTaskStatus(taskId, status);
		await invalidateAll();
	}

	async function moveTask(taskId: string, newPhaseId: string): Promise<void> {
		const updated = await MoveTask(taskId, newPhaseId);
		if (updated) {
			await invalidateAll();
		}
	}

	async function editPhase(values: {
		description: string,
		startDate: string,
		endDate: string,
	}): Promise<void> {
		await UpdatePhase(formatUuid(data.phase.id), new types.PhaseSpec({
			domainId: formatUuid(data.phase.domainId),
			description: values.description,
			startDate: formatDateForWails(values.startDate),
			endDate: formatDateForWails(values.endDate),
		}));
		await invalidateAll();
	}
</script>

<main>
	<div class="section">
		<h1>{data.domain.name} · {formatAsRoman(data.phase.index)}</h1>
		<p>{data.phase.description}</p>
		<p>{formatDisplayDate(data.phase.startDate)} to {formatDisplayDate(data.phase.endDate)}</p>
	</div>
	<div class="section">
		<PhaseForm
			initialValues={phaseFormValues}
			submitLabel="Save Phase"
			resetOnSubmit={false}
			onSubmit={editPhase}
		/>
	</div>
	<div class="section">
		<TaskTable
			tasks={sortedTasks}
			domainId={params.domainId}
			phaseId={params.phaseId}
			{nextPhaseId}
			{previousPhaseId}
			onTaskStatusChange={setTaskStatus}
			onTaskMove={moveTask}
		/>
	</div>
</main>

{@render children()}
