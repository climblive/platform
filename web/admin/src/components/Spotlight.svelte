<script lang="ts">
  import "@awesome.me/webawesome/dist/components/button/button.js";
  import type WaButton from "@awesome.me/webawesome/dist/components/button/button.js";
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

  interface SearchResult {
    href: string;
    name: string;
    description: string;
    icon: string;
  }

  const id = $props.id();
  const location = useLocation();
  let open = $state(false);
  let search = $state("");
  let selectedHref = $state<string>();
  let input = $state<HTMLInputElement>();
  let trigger = $state<WaButton>();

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

  const competitions = $derived<SearchResult[]>(
    (competitionsQuery?.data ?? [])
      .filter(({ name }) => matches(name))
      .sort((a, b) => a.name.localeCompare(b.name))
      .map((competition) => ({
        href: `/admin/competitions/${competition.id}`,
        name: competition.name,
        description: [
          selfQuery?.data?.organizers.find(
            ({ id }) => id === competition.ownership.organizerId,
          )?.name,
          competition.archivedAt ? "Archived" : undefined,
        ]
          .filter(Boolean)
          .join(" · "),
        icon: "trophy",
      })),
  );
  const competitors = $derived<SearchResult[]>(
    search.trim()
      ? (competitorsQuery?.data ?? [])
          .filter(
            ({ name, scrubbedAt }) => name && !scrubbedAt && matches(name),
          )
          .sort((a, b) => (a.name ?? "").localeCompare(b.name ?? ""))
          .map((competitor) => ({
            href: `/admin/competitors/${competitor.id}`,
            name: competitor.name ?? "",
            description: competitionQuery?.data?.name ?? "",
            icon: "user",
          }))
      : [],
  );
  const groups = $derived([
    { label: "Competitions", results: competitions, offset: 0 },
    { label: "Competitors", results: competitors, offset: competitions.length },
  ]);
  const results = $derived(groups.flatMap(({ results }) => results));
  const selectedIndex = $derived(
    Math.max(
      0,
      results.findIndex(({ href }) => href === selectedHref),
    ),
  );
  const loading = $derived(
    selfQuery?.isPending ||
      competitionsQuery?.isPending ||
      contextQuery?.isPending ||
      competitorsQuery?.isPending,
  );
  const failed = $derived(
    selfQuery?.isError ||
      competitionsQuery?.isError ||
      contextQuery?.isError ||
      competitorsQuery?.isError,
  );

  const show = () => {
    search = "";
    selectedHref = undefined;
    open = true;
  };

  const close = async () => {
    open = false;
    await tick();
    trigger?.focus();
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
        (selectedIndex + direction + results.length) % results.length;
      selectedHref = results[next].href;
      await tick();
      document.getElementById(`${id}-result-${next}`)?.scrollIntoView({
        block: "nearest",
      });
    } else if (event.key === "Enter") {
      event.preventDefault();
      select(results[selectedIndex].href);
    }
  };
</script>

<svelte:window onkeydown={handleShortcut} />

<wa-tooltip for="{id}-trigger">Search (Ctrl+K / ⌘K)</wa-tooltip>
<wa-button
  bind:this={trigger}
  id="{id}-trigger"
  size="s"
  variant="neutral"
  appearance="outlined"
  aria-keyshortcuts="Control+k Meta+k"
  onclick={show}
>
  <wa-icon name="magnifying-glass" label="Search"></wa-icon>
</wa-button>

{#if open}
  <wa-dialog label="Search" without-header light-dismiss open onwa-hide={close}>
    <label class="search">
      <wa-icon name="magnifying-glass"></wa-icon>
      <input
        bind:this={input}
        {@attach (element) => {
          const frame = requestAnimationFrame(() => element.focus());
          return () => cancelAnimationFrame(frame);
        }}
        value={search}
        aria-label={competitionId
          ? "Search competitions and competitors"
          : "Search competitions"}
        placeholder="Search for…"
        role="combobox"
        aria-autocomplete="list"
        aria-expanded="true"
        aria-controls="{id}-results"
        aria-activedescendant={results.length
          ? `${id}-result-${selectedIndex}`
          : undefined}
        autocomplete="off"
        spellcheck="false"
        oninput={(event) => {
          search = event.currentTarget.value;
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
      aria-busy={!!loading}
    >
      {#each groups as group, groupIndex (group.label)}
        {#if group.results.length}
          <section role="group" aria-labelledby="{id}-group-{groupIndex}">
            <h2 id="{id}-group-{groupIndex}">{group.label}</h2>
            {#each group.results as result, resultIndex (result.href)}
              {@const index = group.offset + resultIndex}
              <a
                id="{id}-result-{index}"
                href={result.href}
                role="option"
                aria-selected={index === selectedIndex}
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
    <div class="status" role="status">
      {#if failed}
        <p>Some results could not be loaded. Close search and try again.</p>
      {:else if loading}
        <p>Loading…</p>
      {:else if !results.length}
        <p>{search.trim() ? "No results found." : "No competitions found."}</p>
      {/if}
      {#if competitionId && !search.trim()}
        <p>Type a name to find competitors in this competition.</p>
      {/if}
    </div>

    <footer slot="footer">
      <span><kbd>↑</kbd> <kbd>↓</kbd> Navigate</span>
      <span><kbd>↵</kbd> Select</span>
      <wa-button appearance="plain" size="s" onclick={close}>
        Close <kbd>Esc</kbd>
      </wa-button>
    </footer>
  </wa-dialog>
{/if}

<style>
  wa-dialog {
    --width: 38rem;
    --spacing: 0;
    --backdrop-filter: blur(2px);

    &::part(dialog) {
      border-radius: var(--wa-border-radius-l);
      margin-block-start: min(5dvh, 3rem);
    }

    &::part(body) {
      padding: 0;
    }

    &::part(footer) {
      border-block-start: var(--wa-border-width-s) solid
        var(--wa-color-surface-border);
      padding: var(--wa-space-s) var(--wa-space-m);
    }
  }

  .search {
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
      text-decoration: none;

      &[aria-selected="true"] {
        background: var(--wa-color-surface-lowered);
      }

      span {
        min-width: 0;
        overflow-wrap: anywhere;
      }
    }

    small {
      display: block;
      color: var(--wa-color-text-quiet);
    }
  }

  .status p {
    margin: 0;
    padding: var(--wa-space-m) var(--wa-space-l);
    color: var(--wa-color-text-quiet);
  }

  footer {
    flex: 1;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-m);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-s);

    wa-button {
      margin-inline-start: auto;
    }
  }

  kbd {
    padding: var(--wa-space-3xs) var(--wa-space-xs);
    border: var(--wa-border-width-s) solid var(--wa-color-surface-border);
    border-radius: var(--wa-border-radius-s);
    box-shadow: var(--wa-shadow-s);
    font: inherit;
  }
</style>
