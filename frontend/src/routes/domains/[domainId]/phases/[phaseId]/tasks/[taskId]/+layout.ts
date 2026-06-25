import { GetTask } from '$lib/wailsjs/go/main/App';

export async function load({ params }: { params: { taskId: string } }) {
	const task = await GetTask(params.taskId);
	return { task };
}
