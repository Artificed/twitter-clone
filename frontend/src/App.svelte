<script lang="ts">
  import { Router, Route } from "svelte-routing";
  import Register from "./routes/auth/register/register.svelte";
  import GoogleCallback from "./routes/auth/callback/+page.svelte";

  export let url = "";
</script>

<Router {url}>
  <Route path="/register">
    <Register />
  </Route>
  <Route path="/auth/callback">
    <GoogleCallback />
  </Route>
  <!-- <Route path="/login"></Route> -->
</Router>

<style>
  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
    font-family: "Poppins", sans-serif;
  }
</style>
