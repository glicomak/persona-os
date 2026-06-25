<script lang="ts">
	import { invalidateAll } from '$app/navigation';

	import TaskForm from '$components/TaskForm.svelte';
	import { formatDateForWails } from '$lib/date';
	import { CreateTask } from '$lib/wailsjs/go/main/App';
	import { types } from '$lib/wailsjs/go/models';

	let { params }: { params: { phaseId: string } } = $props();

	async function addTask(
		name: string,
		description: string,
		startDate: string,
		endDate: string,
	): Promise<void> {
		await CreateTask(new types.TaskSpec({
			phaseId: params.phaseId,
			name,
			description,
			status: 'draft',
			startDate: formatDateForWails(startDate),
			endDate: formatDateForWails(endDate),
		}));
		await invalidateAll();
	}
</script>

<div class="section">
	<TaskForm
		onSubmit={(values) => addTask(values.name, values.description, values.startDate, values.endDate)}
	/>
</div>
