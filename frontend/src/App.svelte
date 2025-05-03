<script lang="ts">
  import { Router, Route } from "svelte-routing";
  import Register from "./routes/auth/register/register.svelte";
  import GoogleCallback from "./routes/auth/callback/GoogleCallback.svelte";
  import Login from "./routes/auth/login/login.svelte";
  import Toast from "./lib/components/ui/Toast.svelte";
  import Landing from "./routes/landing/Landing.svelte";
  import MainLayout from "./lib/components/MainLayout.svelte";
  import Home from "./routes/home/Home.svelte"; 
  import ThreadDetails from "./routes/thread/ThreadDetails.svelte";
  import UserProfile from "./routes/user/UserProfile.svelte"; 

  export let url = "";
</script>

<Router {url}>
  <Route path="/">
    <Landing />
  </Route>
  <Route path="/register">
    <Register />
  </Route>
  <Route path="/login">
    <Login />
  </Route>
  <Route path="/auth/callback">
    <GoogleCallback />
  </Route>

  <Route path="/home">
    <MainLayout>
      <Home />
    </MainLayout>
  </Route>

  <Route path="/thread/:id" let:params>
    <MainLayout>
      <ThreadDetails threadId={decodeURIComponent(params.id)} />
    </MainLayout>
  </Route>

  <Route path="/profile/:id" let:params>
    <MainLayout>
      <UserProfile userId={decodeURIComponent(params.id)} /> 
    </MainLayout>
  </Route>

  <Toast />
</Router>

<style>
  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
    font-family: "Poppins", sans-serif;
  }
</style>
