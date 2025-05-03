<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  let currentPath = $state("");
  
  onMount(() => {
    currentPath = window.location.pathname;
    
    const handleLocationChange = () => {
      currentPath = window.location.pathname;
    };
    window.addEventListener('popstate', handleLocationChange);
    
    return () => {
      window.removeEventListener('popstate', handleLocationChange);
    };
  });
  
  function navigateTo(path: string) {
    navigate(path);
    currentPath = path;
  }
  
  function isActive(path: string): boolean {
    if (path === '/home' && currentPath === '/home') return true;
    if (path === '/explore' && currentPath.startsWith('/explore')) return true;
    if (path === '/notifications' && currentPath.startsWith('/notifications')) return true;
    if (path === '/messages' && currentPath.startsWith('/messages')) return true;
    if (path === '/profile' && currentPath.includes('/profile')) return true;
    return false;
  }
</script>

<nav class="mobile-nav">
  <button 
    class="nav-button" 
    class:active={isActive('/home')} 
    on:click={() => navigateTo('/home')}
    aria-label="Home"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <g>
        <path d="M12 1.696L.622 8.807l1.06 1.696L3 9.679V19.5C3 20.881 4.119 22 5.5 22h13c1.381 0 2.5-1.119 2.5-2.5V9.679l1.318.824 1.06-1.696L12 1.696zM12 16.5c-1.933 0-3.5-1.567-3.5-3.5s1.567-3.5 3.5-3.5 3.5 1.567 3.5 3.5-1.567 3.5-3.5 3.5z"></path>
      </g>
    </svg>
  </button>
  
  <button 
    class="nav-button" 
    class:active={isActive('/explore')} 
    on:click={() => navigateTo('/explore')}
    aria-label="Explore"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <g>
        <path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z"></path>
      </g>
    </svg>
  </button>
  
  <button 
    class="nav-button" 
    class:active={isActive('/notifications')} 
    on:click={() => navigateTo('/notifications')}
    aria-label="Notifications"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <g>
        <path d="M19.993 9.042C19.48 5.017 16.054 2 11.996 2s-7.49 3.021-7.999 7.051L2.866 18H7.1c.463 2.282 2.481 4 4.9 4s4.437-1.718 4.9-4h4.236l-1.143-8.958zM12 20c-1.306 0-2.417-.835-2.829-2h5.658c-.412 1.165-1.523 2-2.829 2zm-6.866-4l.847-6.698C6.364 6.272 8.941 4 11.996 4s5.627 2.268 6.013 5.295L18.864 16H5.134z"></path>
      </g>
    </svg>
  </button>
  
  <button 
    class="nav-button" 
    class:active={isActive('/messages')} 
    on:click={() => navigateTo('/messages')}
    aria-label="Messages"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <g>
        <path d="M1.998 5.5c0-1.381 1.119-2.5 2.5-2.5h15c1.381 0 2.5 1.119 2.5 2.5v13c0 1.381-1.119 2.5-2.5 2.5h-15c-1.381 0-2.5-1.119-2.5-2.5v-13zm2.5-.5c-.276 0-.5.224-.5.5v2.764l8 3.638 8-3.636V5.5c0-.276-.224-.5-.5-.5h-15zm15.5 5.463l-8 3.636-8-3.638V18.5c0 .276.224.5.5.5h15c.276 0 .5-.224.5-.5v-8.037z"></path>
      </g>
    </svg>
  </button>
  
  <button 
    class="nav-button" 
    class:active={isActive('/profile')} 
    on:click={() => navigateTo('/profile')}
    aria-label="Profile"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <g>
        <path d="M5.651 19h12.698c-.337-1.8-1.023-3.21-1.945-4.19C15.318 13.65 13.838 13 12 13s-3.317.65-4.404 1.81c-.922.98-1.608 2.39-1.945 4.19zm.486-5.56C7.627 11.85 9.648 11 12 11s4.373.85 5.863 2.44c1.477 1.58 2.366 3.8 2.632 6.46l.11 1.1H3.395l.11-1.1c.266-2.66 1.155-4.88 2.632-6.46zM12 4c-1.105 0-2 .9-2 2s.895 2 2 2 2-.9 2-2-.895-2-2-2zM8 6c0-2.21 1.791-4 4-4s4 1.79 4 4-1.791 4-4 4-4-1.79-4-4z"></path>
      </g>
    </svg>
  </button>
</nav>

<style>
  .mobile-nav {
    display: none;
    position: fixed;
    bottom: 0;
    left: 0;
    width: 100%;
    height: 60px;
    background-color: var(--bg-color);
    border-top: 1px solid var(--border-color);
    z-index: 1000;
    justify-content: space-around;
    align-items: center;
    padding: 0 10px;
  }
  
  .nav-button {
    background: none;
    border: none;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--secondary-text-color);
    width: 48px;
    height: 48px;
    border-radius: 50%;
    cursor: pointer;
    transition: background-color 0.2s;
  }
  
  .nav-button:hover {
    background-color: var(--hover-overlay-color);
  }
  
  .nav-button.active {
    color: var(--primary-accent-color);
  }
  
  .nav-button svg {
    width: 26px;
    height: 26px;
    fill: currentColor;
  }
  
  @media (max-width: 480px) {
    .mobile-nav {
      display: flex;
    }
  }
</style>