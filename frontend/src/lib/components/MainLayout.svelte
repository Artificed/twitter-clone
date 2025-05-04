<script>
  import LeftSidebar from "./LeftSidebar.svelte";
  import RightSidebar from "./RightSidebar.svelte";
  import MobileNavigation from "./MobileNavigation.svelte";
  import { onMount } from "svelte";

  let { showLeftSidebar = true, showRightSidebar = true } = $props();

  let isSmallScreen = $state(false);
  let isMobileView = $state(false);
  
  function handleResize() {
    isSmallScreen = window.innerWidth < 1024;
    isMobileView = window.innerWidth < 768;
  }

  onMount(() => {
    handleResize();
    window.addEventListener('resize', handleResize);
    
    return () => {
      window.removeEventListener('resize', handleResize);
    };
  });
</script>

<div class="layout-container" class:small-screen={isSmallScreen} class:mobile-view={isMobileView}>
  {#if showLeftSidebar}
    <LeftSidebar />
  {/if}
  <main class="main-content">
    <slot></slot>
  </main>
  {#if showRightSidebar}
    <RightSidebar />
  {/if}
  {#if isMobileView}
    <MobileNavigation />
  {/if}
</div>

<style>
  .layout-container {
    background-color: var(--bg-color);
    padding-inline: 8rem;
    display: flex;
    flex-direction: row;
    height: 100vh;
    width: 100vw;
    overflow: hidden;
    position: relative;
  }

  .main-content {
    flex: 1 1 0%;
    min-width: 0;
    height: 100vh;
    overflow-y: auto;
    box-sizing: border-box;
  }

  @media (max-width: 1280px) {
    .layout-container {
      padding-inline: 2rem;
    }
  }

  @media (max-width: 1024px) {
    .layout-container {
      padding-inline: 0;
    }
    
    .small-screen .main-content {
      border-left: 1px solid var(--border-color, rgba(47, 51, 54, 0.5));
      border-right: 1px solid var(--border-color, rgba(47, 51, 54, 0.5));
    }
  }

  @media (max-width: 768px) {
    .layout-container {
      padding-inline: 0;
    }
    
    .mobile-view .main-content {
      margin-left: 60px; 
      height: 100%;
      width: calc(100% - 60px);
    }
  }

  @media (max-width: 480px) {
    .mobile-view .main-content {
      width: 100%;
      margin-left: 54px;
      padding-bottom: 60px; 
    }
  }
</style>
