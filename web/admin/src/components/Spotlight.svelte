<script lang="ts">
  import Loader from "@/components/Loader.svelte";
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import "@awesome.me/webawesome/dist/components/dialog/dialog.js";
  import "@awesome.me/webawesome/dist/components/icon/icon.js";
  import "@awesome.me/webawesome/dist/components/tooltip/tooltip.js";
  import {
    getCompetitorsByCompetitionQuery,
    getCompetitionsByUserQuery,
    getSelfQuery,
  } from "@climblive/lib/queries";
  import { navigate, useLocation } from "svelte-routing";

  const id = $props.id();
  const location = useLocation();
  let open = $state(false);
  let tooltipOpen = $state(false);
  let search = $state("");
  let selectedIndex = $state(0);
  let input = $state<HTMLInputElement>();

  const selfQuery = $derived(open ? getSelfQuery() : undefined);
  const competitionsQuery = $derived(
    open ? getCompetitionsByUserQuery(selfQuery?.data?.id) : undefined,
  );

  const competitionId = $derived(
    $location.pathname.match(/^\/admin\/competitions\/([^/]+)(?:\/|$)/)?.[1],
  );
  const competitionName = $derived(
    competitionsQuery?.data?.find(({ id }) => id === competitionId)?.name,
  );
  const competitorsQuery = $derived(
    open && competitionId
      ? getCompetitorsByCompetitionQuery(competitionId)
      : undefined,
  );

  const normalizeSearchText = (text: string) =>
    text.normalize("NFD").replace(/\p{M}/gu, "").toLocaleLowerCase();
  const words = $derived(normalizeSearchText(search).trim().split(/\s+/));
  const matches = (name: string) => {
    const normalized = normalizeSearchText(name);
    return words.every((word) => normalized.includes(word));
  };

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
      ...(competitorsQuery?.data ?? [])
        .filter(({ name, scrubbedAt }) => name && !scrubbedAt)
        .map((competitor) => ({
          group: "Competitors",
          href: `/admin/competitors/${competitor.id}`,
          name: competitor.name ?? "",
          description: competitionName ?? "",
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
  const selected = $derived(results[selectedIndex] ?? results[0]);
  const queries = $derived([selfQuery, competitionsQuery, competitorsQuery]);
  const loading = $derived(queries.some((query) => query?.isPending));
  const failed = $derived(queries.some((query) => query?.isError));

  const show = () => {
    tooltipOpen = false;
    search = "";
    selectedIndex = 0;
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

  const handleKeydown = (event: KeyboardEvent) => {
    if (event.isComposing || results.length === 0) {
      return;
    }

    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      const direction = event.key === "ArrowDown" ? 1 : -1;
      selectedIndex =
        (selected.index + direction + results.length) % results.length;
      document.getElementById(`${id}-result-${selectedIndex}`)?.scrollIntoView({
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
  appearance="plain"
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
          selectedIndex = 0;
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
                onpointermove={() => (selectedIndex = result.index)}
                onclick={(event) => {
                  event.preventDefault();
                  select(result.href);
                }}
              >
                <wa-icon name={result.icon}></wa-icon>
                <span>
                  {result.name}
                  {#if result.description}
                    <small>{result.description}</small>
                  {/if}
                </span>
              </a>
            {/each}
          </section>
        {/if}
      {/each}
    </div>
    {#if loading && !failed}
      <div class="loading" role="status" aria-label="Loading search results">
        <Loader />
      </div>
    {:else if failed || !results.length}
      <p role="status">
        {#if failed}
          Some results could not be loaded. Close search and try again.
        {:else}
          {search.trim() ? "No results found." : "No competitions found."}
        {/if}
      </p>
    {/if}
  </wa-dialog>
{/if}

<style>
  wa-dialog {
    --spacing: 0;
    --backdrop-filter: blur(6px);
    --top-offset: 10dvh;

    &::part(dialog) {
      margin-block: var(--top-offset) 0;
      max-height: calc(100dvh - var(--top-offset) - var(--wa-space-m));
    }

    &::part(body) {
      display: flex;
      flex-direction: column;
    }

    @media (max-width: 768px) {
      --top-offset: var(--wa-space-m);
    }
  }

  label {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: var(--wa-space-m);
    padding: var(--wa-space-s) var(--wa-space-l);
    border-block-end: var(--wa-border-width-s) var(--wa-border-style)
      var(--wa-color-surface-border);

    input {
      width: 100%;
      min-width: 0;
      height: var(--wa-form-control-height);
      padding: 0;
      border: 0;
      outline: none;
      background: transparent;
      color: var(--wa-color-text-normal);
      font: inherit;

      &::placeholder {
        color: var(--wa-form-control-placeholder-color);
      }
    }
  }

  wa-dialog wa-icon {
    flex-shrink: 0;
    font-size: var(--wa-font-size-m);
    color: var(--wa-color-text-quiet);
    opacity: 0.6;
  }

  .results {
    overflow-y: auto;
    font-size: var(--wa-font-size-s);

    section {
      padding: var(--wa-space-s);

      & + section {
        border-block-start: var(--wa-border-width-s) var(--wa-border-style)
          var(--wa-color-surface-border);
      }
    }

    h2 {
      margin: 0;
      padding: var(--wa-space-xs) var(--wa-space-s);
      color: var(--wa-color-text-quiet);
      font: inherit;
    }

    a {
      display: flex;
      align-items: center;
      gap: var(--wa-space-m);
      padding: var(--wa-space-xs) var(--wa-space-s);
      border-radius: var(--wa-border-radius-m);
      color: var(--wa-color-text-normal);
      font-weight: var(--wa-font-weight-semibold);

      & + a {
        margin-block-start: var(--wa-space-3xs);
      }

      &[aria-selected="true"] {
        background: var(--wa-color-brand-fill-quiet);

        wa-icon {
          color: var(--wa-color-brand-fill-loud);
          opacity: 1;
        }
      }

      span {
        min-width: 0;
      }
    }

    span,
    small {
      overflow: hidden;
      white-space: nowrap;
      text-overflow: ellipsis;
    }

    small {
      display: block;
      margin-block-start: var(--wa-space-3xs);
      color: var(--wa-color-text-quiet);
      font-size: var(--wa-font-size-xs);
      font-weight: var(--wa-font-weight-normal);
      line-height: var(--wa-line-height-normal);
    }
  }

  p,
  .loading {
    margin: var(--wa-space-l);
    color: var(--wa-color-text-quiet);
  }
</style>
