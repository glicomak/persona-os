<script lang="ts">
	import { formatDisplayDate } from '$lib/date';
	import type { types } from '$lib/wailsjs/go/models';

	let { children, data }: {
		children: any,
		data: { domain: types.Domain, task: types.Task },
	} = $props();

	const statusClass = $derived(
		data.task.status === 'active' ? 'text-amber-400' :
		data.task.status === 'completed' ? 'text-green-400' :
		'text-gray-400',
	);
</script>

<main>
	<div class="section">
		<h1>{data.domain.code}-{data.task.index} · {data.task.name}</h1>
		<p>{data.task.description}</p>
		<p>{formatDisplayDate(data.task.startDate)} to {formatDisplayDate(data.task.endDate)}</p>
		<p class="capitalize {statusClass}">{data.task.status || 'draft'}</p>
	</div>
</main>

{@render children()}
