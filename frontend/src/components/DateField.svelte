<script lang="ts">
	import { tick } from 'svelte';
	import { DatePicker } from 'date-picker-svelte';

	import { parseInputDate, toInputDateString } from '$lib/date';

	let { value = $bindable('') }: { value?: string } = $props();

	const minDate = new Date(2000, 0, 1);
	const maxDate = new Date(2100, 11, 31);

	let visible = $state(false);
	let inputEl = $state<HTMLInputElement | null>(null);
	let pickerEl = $state<HTMLDivElement | null>(null);
	let showAbove = $state(false);
	let pickerLeft = $state<string | null>(null);

	let pickerDate = $state<Date | null>(null);

	$effect(() => {
		pickerDate = value ? parseInputDate(value) : null;
	});

	$effect(() => {
		const next = pickerDate ? toInputDateString(pickerDate) : '';
		if (next !== (value || '')) {
			value = next;
		}
	});

	function updatePosition(): void {
		showAbove = false;
		pickerLeft = null;

		if (!inputEl || !pickerEl) return;

		const inputRect = inputEl.getBoundingClientRect();
		const horizontalOverflow = pickerEl.offsetWidth - inputRect.width;
		const bottomThreshold = inputRect.bottom + pickerEl.offsetHeight + 5;
		const rightThreshold = inputRect.left + pickerEl.offsetWidth + 5;

		if (bottomThreshold > window.innerHeight) {
			showAbove = true;
		}

		if (rightThreshold > window.innerWidth) {
			pickerLeft = `${-horizontalOverflow}px`;
			if (inputRect.left < horizontalOverflow + 5) {
				const windowCenterPos = window.innerWidth / 2;
				const newPos = windowCenterPos - pickerEl.offsetWidth / 2;
				pickerLeft = `${newPos - inputRect.left}px`;
			}
		}
	}

	async function open(): Promise<void> {
		visible = true;
		await tick();
		requestAnimationFrame(() => updatePosition());
	}

	function close(): void {
		visible = false;
	}

	function onSelect(event: CustomEvent<Date>): void {
		pickerDate = event.detail;
		value = toInputDateString(event.detail);
		close();
	}

	function onFocusOut(event: FocusEvent): void {
		const current = event.currentTarget;
		if (
			current instanceof HTMLElement &&
			event.relatedTarget instanceof Node &&
			current.contains(event.relatedTarget)
		) {
			return;
		}
		close();
	}
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="date-field" onfocusout={onFocusOut}>
	<input
		bind:this={inputEl}
		class="date-input"
		type="text"
		autocomplete="off"
		placeholder="YYYY-MM-DD"
		readonly
		{value}
		onfocus={open}
		onmousedown={open}
	/>
	{#if visible}
		<div
			bind:this={pickerEl}
			class="picker"
			class:above={showAbove}
			style:left={pickerLeft}
		>
			<DatePicker
				bind:value={pickerDate}
				min={minDate}
				max={maxDate}
				on:select={onSelect}
				on:focusout={onFocusOut}
			/>
		</div>
	{/if}
</div>

<style>
	.date-field {
		--date-picker-foreground: #ebeff3;
		--date-picker-background: #2c2c2e;
		--date-picker-highlight-border: #9ca3af;
		--date-picker-highlight-shadow: rgba(156, 163, 175, 0.35);
		--date-picker-selected-background: rgba(156, 163, 175, 0.25);
		--date-picker-today-border: rgba(156, 163, 175, 0.45);
		position: relative;
		width: 100%;
	}

	.date-input {
		width: 100%;
		padding: 0.375rem 0.5rem;
		font-size: 0.875rem;
		line-height: 1.25rem;
		color: #ebeff3;
		background-color: #2c2c2e;
		border: 0;
		outline: none;
		cursor: pointer;
	}

	.picker {
		position: absolute;
		top: 100%;
		left: 0;
		z-index: 50;
		padding: 1px;
	}

	.picker.above {
		top: auto;
		bottom: 100%;
	}
</style>
