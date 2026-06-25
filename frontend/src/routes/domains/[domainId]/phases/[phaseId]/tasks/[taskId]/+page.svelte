<script lang="ts">
	import { invalidateAll } from '$app/navigation';

	import TaskForm from '$components/TaskForm.svelte';
	import { formatDateForWails, formatInputDate } from '$lib/date';
	import { formatUuid } from '$lib/uuid';
	import { UpdateTask } from '$lib/wailsjs/go/main/App';
	import { types } from '$lib/wailsjs/go/models';

	let { data }: { data: { task: types.Task } } = $props();

	const taskFormValues = $derived({
		name: data.task.name,
		description: data.task.description,
		startDate: formatInputDate(data.task.startDate),
		endDate: formatInputDate(data.task.endDate),
	});

	async function editTask(values: {
		name: string,
		description: string,
		startDate: string,
		endDate: string,
	}): Promise<void> {
		await UpdateTask(formatUuid(data.task.id), new types.TaskSpec({
			phaseId: formatUuid(data.task.phaseId),
			name: values.name,
			description: values.description,
			status: data.task.status,
			startDate: formatDateForWails(values.startDate),
			endDate: formatDateForWails(values.endDate),
		}));
		await invalidateAll();
	}
</script>

<div class="section">
	<TaskForm
		initialValues={taskFormValues}
		submitLabel="Save Task"
		resetOnSubmit={false}
		onSubmit={editTask}
	/>
</div>
