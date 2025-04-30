<script>
  import LeftSidebar from './LeftSidebar.svelte';
  import RightSidebar from './RightSidebar.svelte';
  import { Router, Route } from 'svelte-routing';
  import Home from '../../routes/home/Home.svelte';
  // Import other routes as needed
</script>

<div class="layout-container">
  <LeftSidebar />
  <main class="main-content">
    <Router>
      <Route path="/home">
        <Home />
      </Route>
      <!-- Add more routes here -->
    </Router>
  </main>
  <RightSidebar />
</div>

<style>
.layout-container {
  display: flex;
  flex-direction: row;
  height: 100vh;
  width: 100vw;
  overflow: hidden;
}
.main-content {
  flex: 1 1 0%;
  min-width: 0;
  height: 100vh;
  overflow-y: auto;
  padding: 2rem 1rem;
  box-sizing: border-box;
}
</style>
