<script lang="ts">
	import { invalidateAll } from '$app/navigation';

	import DomainForm from '$components/DomainForm.svelte';
	import { CreateDomain } from '$lib/wailsjs/go/main/App';

	async function addDomain(
		code: string,
		name: string,
		description: string,
		bgColor: string,
		fgColor: string,
	): Promise<void> {
		await CreateDomain({ code, name, description, bgColor, fgColor });
		await invalidateAll();
	}
</script>

<div class="section">
	<DomainForm
		onSubmit={(values) => addDomain(values.code, values.name, values.description, values.bgColor, values.fgColor)}
	/>
</div>
