<script lang="ts">
  import type { Competitor, Ticket } from "@climblive/lib/models";
  import {
    claimTicketMutation,
    getCategoriesQuery,
  } from "@climblive/lib/queries";

  const {
    ticket,
    onRegistered,
  }: { ticket: Ticket; onRegistered: (competitor: Competitor) => void } =
    $props();
  const categories = $derived(getCategoriesQuery(ticket.competitionId));
  const claim = $derived(
    claimTicketMutation(ticket.competitionId, ticket.registrationCode),
  );

  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    const data = new FormData(event.currentTarget as HTMLFormElement);
    claim.mutate(
      {
        name: String(data.get("name")),
        categoryId: Number(data.get("categoryId")),
        withdrawnFromFinals: false,
      },
      {
        onSuccess: onRegistered,
        onError: () =>
          window.alert(
            "Registration failed. Check your details and try again.",
          ),
      },
    );
  };
</script>

<h2>Register</h2>
<form onsubmit={submit}>
  <label>Name <input name="name" required maxlength="64" /></label>
  <label>
    Category
    <select name="categoryId" required>
      {#each categories.data ?? [] as category (category.id)}
        <option value={category.id}>{category.name}</option>
      {/each}
    </select>
  </label>
  <button type="submit" disabled={claim.isPending}>Register</button>
</form>
