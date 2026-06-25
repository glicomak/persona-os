<script lang="ts">
  import DateField from '$components/DateField.svelte';

  export type PhaseFormValues = {
    description: string;
    startDate: string;
    endDate: string;
  };

  const emptyValues: PhaseFormValues = {
    description: "",
    startDate: "",
    endDate: "",
  };

  let {
    initialValues = emptyValues,
    onSubmit,
    submitLabel = "Add Phase",
    resetOnSubmit = true,
  }: {
    initialValues?: PhaseFormValues;
    onSubmit: (values: PhaseFormValues) => void;
    submitLabel?: string;
    resetOnSubmit?: boolean;
  } = $props();

  let description = $state("");
  let startDate = $state("");
  let endDate = $state("");

  $effect(() => {
    description = initialValues.description;
    startDate = initialValues.startDate;
    endDate = initialValues.endDate;
  });

  function reset(): void {
    description = emptyValues.description;
    startDate = emptyValues.startDate;
    endDate = emptyValues.endDate;
  }

  function submit(event: SubmitEvent): void {
    event.preventDefault();
    onSubmit({ description, startDate, endDate });
    if (resetOnSubmit) {
      reset();
    }
  }
</script>

<form class="entity-form" onsubmit={submit}>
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
