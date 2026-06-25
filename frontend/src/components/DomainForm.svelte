<script lang="ts">
  export type DomainFormValues = {
    code: string;
    name: string;
    description: string;
    bgColor: string;
    fgColor: string;
  };

  const emptyValues: DomainFormValues = {
    code: "",
    name: "",
    description: "",
    bgColor: "#1e293b",
    fgColor: "#f8fafc",
  };

  let {
    initialValues = emptyValues,
    onSubmit,
    submitLabel = "Add Domain",
    resetOnSubmit = true,
  }: {
    initialValues?: DomainFormValues;
    onSubmit: (values: DomainFormValues) => void;
    submitLabel?: string;
    resetOnSubmit?: boolean;
  } = $props();

  let code = $state("");
  let name = $state("");
  let description = $state("");
  let bgColor = $state("#1e293b");
  let fgColor = $state("#f8fafc");

  $effect(() => {
    code = initialValues.code;
    name = initialValues.name;
    description = initialValues.description;
    bgColor = initialValues.bgColor;
    fgColor = initialValues.fgColor;
  });

  function reset(): void {
    code = emptyValues.code;
    name = emptyValues.name;
    description = emptyValues.description;
    bgColor = emptyValues.bgColor;
    fgColor = emptyValues.fgColor;
  }

  function submit(event: SubmitEvent): void {
    event.preventDefault();
    onSubmit({ code, name, description, bgColor, fgColor });
    if (resetOnSubmit) {
      reset();
    }
  }
</script>

<form class="entity-form" onsubmit={submit}>
  <label class="form-field form-field--narrow">
    <span class="form-label">Code</span>
    <input class="form-input font-mono" type="text" bind:value={code} />
  </label>
  <label class="form-field form-field--wide">
    <span class="form-label">Name</span>
    <input class="form-input" type="text" bind:value={name} />
  </label>
  <label class="form-field form-field--grow">
    <span class="form-label">Description</span>
    <input class="form-input" type="text" bind:value={description} />
  </label>
  <label class="form-field form-field--color">
    <span class="form-label">Background</span>
    <input class="form-color" type="color" bind:value={bgColor} />
  </label>
  <label class="form-field form-field--color">
    <span class="form-label">Foreground</span>
    <input class="form-color" type="color" bind:value={fgColor} />
  </label>
  <button class="form-button" type="submit">{submitLabel}</button>
</form>
