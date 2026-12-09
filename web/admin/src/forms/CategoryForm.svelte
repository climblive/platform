<script lang="ts" module>
  import {
    categoryTimestampSchema,
    shortTextSchema,
  } from "@climblive/lib/models";
  import { z } from "@climblive/lib/utils";

  const oneMonth = 31 * 24 * 60 * 60 * 1_000;

  export const formSchema = z
    .object({
      name: shortTextSchema(45).min(1),
      description: shortTextSchema(255).optional(),
      timeBegin: categoryTimestampSchema,
      timeEnd: categoryTimestampSchema,
    })
    .check((ctx) => {
      const data = ctx.value;

      if (data.timeEnd.getTime() - data.timeBegin.getTime() > oneMonth) {
        ctx.issues.push({
          code: "custom",
          message: "Total duration must not exceed 31 days",
          input: data,
          path: ["timeEnd"],
        });
      }

      if (data.timeEnd <= data.timeBegin) {
        ctx.issues.push({
          code: "custom",
          message: "Time must follow chronological order",
          input: data,
          path: ["timeEnd"],
        });
      }
    });
</script>

<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/input/input.js";
  import type WaInput from "@awesome.me/webawesome/dist/components/input/input.js";
  import { GenericForm, name } from "@climblive/lib/forms";
  import type { Category } from "@climblive/lib/models";
  import { addSeconds, format } from "date-fns";
  import { type Snippet } from "svelte";

  type T = $$Generic<Partial<Category>>;

  interface Props {
    data: Partial<T>;
    schema: z.ZodType<T, unknown>;
    submit: (value: T) => void;
    children?: Snippet;
  }

  let { data, schema, submit, children }: Props = $props();

  let previousTimeBegin = $derived(data.timeBegin);

  let timeBeginInput: WaInput | undefined = $state();
  let timeEndInput: WaInput | undefined = $state();

  function handleTimeBeginChange() {
    let begin: Date;
    let end: Date;

    if (timeBeginInput && timeBeginInput.value) {
      begin = new Date(timeBeginInput.value);
    } else {
      return;
    }

    try {
      if (!timeEndInput || !timeEndInput.value || !previousTimeBegin) {
        return;
      }

      end = new Date(timeEndInput.value);
      const diff = end.getTime() - previousTimeBegin.getTime();

      end.setTime(begin.getTime() + diff);
      timeEndInput.value = format(end, "yyyy-MM-dd'T'HH:mm");
    } finally {
      previousTimeBegin = begin;
    }
  }

  const extendTimeEnd = (minutes: number) => {
    if (!timeEndInput || !timeEndInput.value) {
      return;
    }

    const end = new Date(timeEndInput.value);
    timeEndInput.value = format(
      addSeconds(end, minutes * 60),
      "yyyy-MM-dd'T'HH:mm",
    );
  };
</script>

<GenericForm {schema} {submit}>
  <fieldset>
    <wa-input
      size="s"
      {@attach name("name")}
      label="Name"
      type="text"
      required
      value={data.name}
      placeholder="Males or Females"
    ></wa-input>
    <wa-input
      size="s"
      {@attach name("description")}
      label="Description"
      type="text"
      value={data.description}
    ></wa-input>
    <wa-input
      bind:this={timeBeginInput}
      size="s"
      onchange={handleTimeBeginChange}
      {@attach name("timeBegin")}
      label="Start time"
      type="datetime-local"
      required
      value={data.timeBegin
        ? format(data.timeBegin, "yyyy-MM-dd'T'HH:mm")
        : undefined}
    ></wa-input>
    <wa-input
      bind:this={timeEndInput}
      size="s"
      {@attach name("timeEnd")}
      label="End time"
      type="datetime-local"
      required
      value={data.timeEnd
        ? format(data.timeEnd, "yyyy-MM-dd'T'HH:mm")
        : undefined}
    ></wa-input>
    <div class="quick-controls">
      <wa-button pill size="s" onclick={() => extendTimeEnd(5)}>
        +5 min
      </wa-button>
      <wa-button pill size="s" onclick={() => extendTimeEnd(15)}>
        +15 min
      </wa-button>
    </div>
    {@render children?.()}
  </fieldset>
</GenericForm>

<style>
  fieldset {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }

  .quick-controls {
    display: flex;
    gap: var(--wa-space-xs);
  }
</style>
