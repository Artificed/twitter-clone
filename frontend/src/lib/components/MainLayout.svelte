<script>
  import Home from "../../routes/home/Home.svelte";
  import LeftSidebar from "./LeftSidebar.svelte";
  import RightSidebar from "./RightSidebar.svelte";
  import ThreadDetails from "../../routes/thread/ThreadDetails.svelte"; 
</script>

<div class="layout-container">
  <LeftSidebar />
  <main class="main-content">
    <slot></slot>
  </main>
  <RightSidebar />
</div>

<style>
  .layout-container {
    background-color: var(--bg-color);
    padding-inline: 5rem;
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
    box-sizing: border-box;
  }
</style>
