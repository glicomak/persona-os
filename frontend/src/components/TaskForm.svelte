<script lang="ts">
  import DateField from '$components/DateField.svelte';

  export type TaskFormValues = {
    name: string;
    description: string;
    startDate: string;
    endDate: string;
  };

  const emptyValues: TaskFormValues = {
    name: "",
    description: "",
    startDate: "",
    endDate: "",
  };

  let {
    initialValues = emptyValues,
    onSubmit,
    submitLabel = "Add Task",
    resetOnSubmit = true,
  }: {
    initialValues?: TaskFormValues;
    onSubmit: (values: TaskFormValues) => void;
    submitLabel?: string;
    resetOnSubmit?: boolean;
  } = $props();

  let name = $state("");
  let description = $state("");
  let startDate = $state("");
  let endDate = $state("");

  $effect(() => {
    name = initialValues.name;
    description = initialValues.description;
    startDate = initialValues.startDate;
    endDate = initialValues.endDate;
  });

  function reset(): void {
    name = emptyValues.name;
    description = emptyValues.description;
    startDate = emptyValues.startDate;
    endDate = emptyValues.endDate;
  }

  function submit(event: SubmitEvent): void {
    event.preventDefault();
    onSubmit({ name, description, startDate, endDate });
    if (resetOnSubmit) {
      reset();
    }
  }
</script>

<form class="entity-form" onsubmit={submit}>
  <label class="form-field form-field--grow">
    <span class="form-label">Name</span>
    <input class="form-input" type="text" bind:value={name} />
  </label>
  <label class="form-field form-field--grow">
    <span class="form-label">Description</span>
    <input class="form-input" type="text" bind:value={description} />
  </label>
  <label class="form-field form-field--date">
    <span class="form-label">Start</span>
    <DateField bind:value={startDate} />
  </label>
  <label class="form-field form-field--date">
    <span class="form-label">End</span>
    <DateField bind:value={endDate} />
  </label>
  <button class="form-button" type="submit">{submitLabel}</button>
</form>
