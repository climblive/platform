<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/tooltip/tooltip.js";
  import {
    getCategoryQuery,
    getCompetitorQuery,
    getCompetitorsByCompetitionQuery,
    getCompetitionQuery,
    getCompetitionsByUserQuery,
    getProblemQuery,
    getRaffleQuery,
    getSelfQuery,
  } from "@climblive/lib/queries";
  import { tick } from "svelte";
  import { navigate, useLocation } from "svelte-routing";

  const id = $props.id();
  const location = useLocation();
  let open = $state(false);
  let tooltipOpen = $state(false);
  let search = $state("");
  let selectedHref = $state<string>();
  let input = $state<HTMLInputElement>();

  const selfQuery = $derived(open ? getSelfQuery() : undefined);
  const competitionsQuery = $derived(
    open ? getCompetitionsByUserQuery(selfQuery?.data?.id) : undefined,
  );

  const route = $derived(
    $location.pathname.match(
      /^\/admin\/(competitions|competitors|problems|categories|raffles)\/(\d+)(?:\/|$)/,
    ),
  );
  const contextQuery = $derived.by(() => {
    if (!open || !route) {
      return undefined;
    }

    const entityId = Number(route[2]);
    switch (route[1]) {
      case "competitors":
        return getCompetitorQuery(entityId);
      case "problems":
        return getProblemQuery(entityId);
      case "categories":
        return getCategoryQuery(entityId);
      case "raffles":
        return getRaffleQuery(entityId);
      default:
        return undefined;
    }
  });
  const competitionId = $derived(
    route?.[1] === "competitions"
      ? Number(route[2])
      : contextQuery?.data?.competitionId,
  );
  const competitionQuery = $derived(
    open && competitionId ? getCompetitionQuery(competitionId) : undefined,
  );
  const competitorsQuery = $derived(
    open && competitionId
      ? getCompetitorsByCompetitionQuery(competitionId)
      : undefined,
  );

  const words = $derived(search.trim().toLocaleLowerCase().split(/\s+/));
  const matches = (name: string) =>
    words.every((word) => name.toLocaleLowerCase().includes(word));

  const results = $derived(
    [
      ...(competitionsQuery?.data ?? [])
        .filter(({ archivedAt }) => archivedAt == null)
        .map((competition) => ({
          group: "Competitions",
          href: `/admin/competitions/${competition.id}`,
          name: competition.name,
          description:
            selfQuery?.data?.organizers.find(
              ({ id }) => id === competition.ownership.organizerId,
            )?.name ?? "",
          icon: "trophy",
        })),
      ...(search.trim() ? (competitorsQuery?.data ?? []) : [])
        .filter(({ name, scrubbedAt }) => name && !scrubbedAt)
        .map((competitor) => ({
          group: "Competitors",
          href: `/admin/competitors/${competitor.id}`,
          name: competitor.name ?? "",
          description: competitionQuery?.data?.name ?? "",
          icon: "user",
        })),
    ]
      .filter(({ name }) => matches(name))
      .sort(
        (a, b) =>
          a.group.localeCompare(b.group) || a.name.localeCompare(b.name),
      )
      .map((result, index) => ({ ...result, index })),
  );
  const selected = $derived(
    results.find(({ href }) => href === selectedHref) ?? results[0],
  );
  const queries = $derived([
    selfQuery,
    competitionsQuery,
    contextQuery,
    competitorsQuery,
  ]);
  const loading = $derived(queries.some((query) => query?.isPending));
  const failed = $derived(queries.some((query) => query?.isError));

  const show = () => {
    tooltipOpen = false;
    search = "";
    selectedHref = undefined;
    open = true;
  };

  const close = () => {
    tooltipOpen = false;
    open = false;
  };

  const handleShortcut = (event: KeyboardEvent) => {
    if (
      (event.ctrlKey || event.metaKey) &&
      !event.altKey &&
      !event.shiftKey &&
      event.key.toLowerCase() === "k"
    ) {
      event.preventDefault();
      if (!event.repeat) {
        if (open) {
          input?.focus();
        } else {
          show();
        }
      }
    }
  };

  const select = (href: string) => {
    close();
    navigate(href);
  };

  const handleKeydown = async (event: KeyboardEvent) => {
    if (event.isComposing || results.length === 0) {
      return;
    }

    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      const direction = event.key === "ArrowDown" ? 1 : -1;
      const next =
        (selected.index + direction + results.length) % results.length;
      selectedHref = results[next].href;
      await tick();
      document.getElementById(`${id}-result-${next}`)?.scrollIntoView({
        block: "nearest",
      });
    } else if (event.key === "Enter") {
      event.preventDefault();
      select(selected.href);
    }
  };
</script>

<svelte:window onkeydown={handleShortcut} />

<wa-tooltip for="{id}-trigger" trigger="manual" open={tooltipOpen && !open}>
  Search (Ctrl+K / ⌘K)
</wa-tooltip>
<wa-button
  id="{id}-trigger"
  size="s"
  variant="neutral"
  appearance="outlined"
  aria-keyshortcuts="Control+k Meta+k"
  onpointermove={() => (tooltipOpen = true)}
  onpointerleave={() => (tooltipOpen = false)}
  onclick={show}
>
  <wa-icon name="magnifying-glass" label="Search"></wa-icon>
</wa-button>

{#if open}
  <wa-dialog label="Search" without-header light-dismiss open onwa-hide={close}>
    <label>
      <wa-icon name="magnifying-glass"></wa-icon>
      <input
        bind:this={input}
        {@attach (element) => {
          const frame = requestAnimationFrame(() => element.focus());
          return () => cancelAnimationFrame(frame);
        }}
        bind:value={search}
        aria-label={competitionId
          ? "Search competitions and competitors"
          : "Search competitions"}
        placeholder="Search for…"
        role="combobox"
        aria-autocomplete="list"
        aria-expanded="true"
        aria-controls="{id}-results"
        aria-activedescendant={selected
          ? `${id}-result-${selected.index}`
          : undefined}
        autocomplete="off"
        spellcheck="false"
        oninput={() => {
          selectedHref = undefined;
          document.getElementById(`${id}-results`)?.scrollTo(0, 0);
        }}
        onkeydown={handleKeydown}
      />
    </label>

    <div
      id="{id}-results"
      class="results"
      role="listbox"
      aria-label="Search results"
      aria-busy={loading}
    >
      {#each ["Competitions", "Competitors"] as group (group)}
        {@const items = results.filter((result) => result.group === group)}
        {#if items.length}
          <section role="group" aria-labelledby="{id}-{group}">
            <h2 id="{id}-{group}">{group}</h2>
            {#each items as result (result.href)}
              <a
                id="{id}-result-{result.index}"
                href={result.href}
                role="option"
                aria-selected={result === selected}
                tabindex="-1"
                onpointermove={() => (selectedHref = result.href)}
                onclick={(event) => {
                  event.preventDefault();
                  select(result.href);
                }}
              >
                <wa-icon name={result.icon}></wa-icon>
                <span>
                  {result.name}
                  {#if result.description}<small>
                      {result.description}
                    </small>{/if}
                </span>
              </a>
            {/each}
          </section>
        {/if}
      {/each}
    </div>
    {#if failed || loading || !results.length}
      <p role="status">
        {#if failed}
          Some results could not be loaded. Close search and try again.
        {:else if loading}
          Loading…
        {:else}
          {search.trim() ? "No results found." : "No competitions found."}
        {/if}
      </p>
    {/if}
  </wa-dialog>
{/if}

<style>
  wa-dialog {
    --width: 38rem;
    --spacing: 0;
    --backdrop-filter: blur(2px);

    &::part(dialog) {
      margin-block-start: min(5dvh, 3rem);
    }
  }

  label {
    display: flex;
    align-items: center;
    gap: var(--wa-space-m);
    padding: var(--wa-space-l);
    border-block-end: var(--wa-border-width-s) solid
      var(--wa-color-surface-border);

    input {
      width: 100%;
      min-width: 0;
      border: 0;
      outline: none;
      background: transparent;
      color: var(--wa-color-text-normal);
      font: inherit;
      font-size: var(--wa-font-size-l);
    }
  }

  wa-icon {
    flex-shrink: 0;
    color: var(--wa-color-text-quiet);
  }

  .results {
    max-height: 55dvh;
    overflow-y: auto;

    section {
      padding: var(--wa-space-m);

      & + section {
        border-block-start: var(--wa-border-width-s) solid
          var(--wa-color-surface-border);
      }
    }

    h2 {
      margin: 0 var(--wa-space-s) var(--wa-space-s);
      color: var(--wa-color-text-quiet);
      font-size: var(--wa-font-size-s);
      font-weight: var(--wa-font-weight-normal);
    }

    a {
      display: flex;
      align-items: center;
      gap: var(--wa-space-m);
      padding: var(--wa-space-s);
      border-radius: var(--wa-border-radius-m);
      color: var(--wa-color-text-normal);

      &[aria-selected="true"] {
        background: var(--wa-color-surface-lowered);
      }

      span {
        overflow-wrap: anywhere;
      }
    }

    small {
      display: block;
      color: var(--wa-color-text-quiet);
    }
  }

  p {
    margin: var(--wa-space-l);
    color: var(--wa-color-text-quiet);
  }
</style>
