<script lang="ts">
	import { page } from '$app/state';

	import { navigateTo } from '$lib/navigation';

	const pathname = $derived(page.url.pathname);

	const tasksActive = $derived(pathname === '/domains' || pathname.startsWith('/domains/'));
	const settingsActive = $derived(pathname === '/settings' || pathname.startsWith('/settings/'));
</script>

<nav class="navbar" aria-label="Main navigation">
	<button
		type="button"
		class="nav-action"
		class:nav-action--active={tasksActive}
		aria-label="Tasks"
		title="Tasks"
		aria-current={tasksActive ? 'page' : undefined}
		onclick={() => navigateTo('/domains')}
	>
		<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
			<path d="M2.5 4.5h11M2.5 8h11M2.5 11.5h7" stroke-linecap="round" />
		</svg>
	</button>
	<button
		type="button"
		class="nav-action"
		class:nav-action--active={settingsActive}
		aria-label="Settings"
		title="Settings"
		aria-current={settingsActive ? 'page' : undefined}
		onclick={() => navigateTo('/settings')}
	>
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" />
			<circle cx="12" cy="12" r="3" />
		</svg>
	</button>
</nav>
