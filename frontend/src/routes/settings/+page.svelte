<script lang="ts">
	import { onMount } from 'svelte';

	import { GetDataPath, SelectDataDirectory, SetDataPath } from '$lib/wailsjs/go/main/App';
	import { WindowReloadApp } from '$lib/wailsjs/runtime/runtime';

	let dataPath = $state('');
	let error = $state('');
	let busy = $state(false);

	onMount(async () => {
		dataPath = await GetDataPath();
	});

	async function chooseDataDirectory(): Promise<void> {
		error = '';
		busy = true;

		try {
			const selectedPath = await SelectDataDirectory();
			if (!selectedPath) {
				return;
			}

			await SetDataPath(selectedPath);
			dataPath = selectedPath;
			WindowReloadApp();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to update data directory.';
		} finally {
			busy = false;
		}
	}
</script>

<main>
	<div class="section">
		<h1>Settings</h1>
	</div>
	<div class="section">
		<h2 class="settings-heading">Data</h2>
		<p class="settings-path">{dataPath || 'Loading…'}</p>
		<button class="form-button" type="button" disabled={busy} onclick={chooseDataDirectory}>
			{busy ? 'Updating…' : 'Choose'}
		</button>
		{#if error}
			<p class="settings-error">{error}</p>
		{/if}
	</div>
</main>

<style>
	.settings-heading {
		font-size: 1rem;
		font-weight: 500;
		margin: 0 0 0.5rem;
	}

	.settings-path {
		margin: 0 0 1rem;
		color: #9ca3af;
		word-break: break-all;
	}

	.settings-error {
		margin: 0.75rem 0 0;
		color: #f87171;
	}
</style>
