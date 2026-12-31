<script lang="ts">
  import { basicRecoveryLink } from "@/utils/recovery";
  import { basicRegistrationLink } from "@/utils/registration";
  const basicPath =
    location.pathname === "/recover"
      ? basicRecoveryLink()
      : location.pathname === "/register"
        ? basicRegistrationLink()
        : `/failsafe${location.pathname === "/" ? "" : location.pathname}`;
</script>

<p>
  If none of that is possible, you can use a basic version of the app instead.

  <a href={basicPath}>
    <button class="wa-success">Use basic version</button>
  </a>
</p>

<style>
  a {
    display: block;
    margin-block-start: var(--wa-space-m);
  }

  button {
    width: 100%;
  }
</style>
