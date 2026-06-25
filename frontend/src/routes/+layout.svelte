<script lang="ts">
	import Navbar from '$components/Navbar.svelte';
	import favicon from '$lib/assets/favicon.svg';

	import '../app.css';

	let { children } = $props();
</script>

<svelte:head>
	<title>Persona OS</title>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="app-shell">
	<Navbar />
	<div class="app-content">
		{@render children()}
	</div>
</div>
