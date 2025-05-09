<script lang="ts">
  import type { UserProfileResponse } from "$lib/api/dtos/user/response/profile.d";
  import authService from "$lib/api/services/auth-service";
  import { toastStore } from "$lib/stores/toastStore";
  import { onMount } from "svelte";
  import ThemeToggle from "./ui/ThemeToggle.svelte";
  import CreatePost from "$lib/components/features/post/CreatePost.svelte";
  import { JwtUtil } from "$lib/utils/jwt";
  import logoDark from "../../assets/logo-dark.jpeg";
  import logoLight from "../../assets/logo-light.jpeg";

  let user: UserProfileResponse | null = $state(null);
  let isAdmin: boolean = $state(false);
  let userId: string | null = $state(null);
  let isLoading = $state(true);
  let showLogoutPopup = $state(false);
  let closeTimer: number | null = $state(null);
  let showPostModal = $state(false);
  let isCollapsed = $state(false); 

  let theme = localStorage.getItem("theme") 

  onMount(() => {
    const accessToken = localStorage.getItem("access_token");
    if (accessToken) {
      userId = JwtUtil.getUserId(accessToken);
      isAdmin = JwtUtil.isAdmin(accessToken);
    }
    const loadUserProfile = async () => {
      isLoading = true;
      try {
        const response = await authService.getCurrentUserProfile();
        if (
          response.statusCode >= 200 &&
          response.statusCode < 300 &&
          response.payload
        ) {
          user = response.payload;
        } else {
          toastStore.show(
            "Error!",
            `Failed to get user data: ${response.error || "Unknown error"}`,
            "error",
          );
          user = null;
        }
      } catch (e: unknown) {
        if (e instanceof Error) {
          toastStore.show(
            "Error!",
            `Failed to get user data: ${e.message || "Exception occurred"}`,
            "error",
          );
        }
        user = null;
      } finally {
        isLoading = false;
      }
    };

    loadUserProfile();

    const handleThemeChange = () => {
      theme = localStorage.getItem("theme");
    }
    window.addEventListener('storage', handleThemeChange);
    checkScreenSize();
    window.addEventListener('resize', checkScreenSize);

    return () => {
      window.removeEventListener('resize', checkScreenSize);
      window.removeEventListener('storage', handleThemeChange);
    };
  });

  function checkScreenSize() {
    if (window.innerWidth < 1000) {
      isCollapsed = true;
    } else {
      isCollapsed = false;
    }
  }

  const logout = () => {
    authService.logout();
  };

  const clearCloseTimer = () => {
    if (closeTimer) {
      clearTimeout(closeTimer);
      closeTimer = null;
    }
  };

  const startCloseTimer = () => {
    clearCloseTimer();
    closeTimer = setTimeout(() => {
      showLogoutPopup = false;
    }, 300);
  };

  const handleContainerMouseEnter = () => {
    clearCloseTimer();
    showLogoutPopup = true;
  };

  const handleContainerMouseLeave = () => {
    startCloseTimer();
  };

  const handlePopupMouseEnter = () => {
    clearCloseTimer();
  };

  const handlePopupMouseLeave = () => {
    startCloseTimer();
  };

  function toggleSidebar() {
    isCollapsed = !isCollapsed;
  }
</script>

<aside class="left-sidebar" class:collapsed={isCollapsed}>
  <div class="sidebar-content">
    <div class="logo">
      <div class="logo-container">
      {#if theme === "light"}
        <img src={logoLight} alt="Logo" />
      {:else}
        <img src={logoDark} alt="Logo" />
      {/if}
      </div>
      <button type="button" class="toggle-sidebar-button" onclick={toggleSidebar} aria-label="Toggle sidebar">
        <svg viewBox="0 0 24 24" width="24" height="24">
          <path d="M4 6h16v2H4zm0 5h16v2H4zm0 5h16v2H4z" fill="currentColor"></path>
        </svg>
      </button>
    </div>

    <nav class="navigation">
      <ul>
        <li class="nav-item">
          <a href="/home" class="nav-link" title="Home">
            <div class="nav-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <g>
                  <path
                    d="M12 1.696L.622 8.807l1.06 1.696L3 9.679V19.5C3 20.881 4.119 22 5.5 22h13c1.381 0 2.5-1.119 2.5-2.5V9.679l1.318.824 1.06-1.696L12 1.696zM12 16.5c-1.933 0-3.5-1.567-3.5-3.5s1.567-3.5 3.5-3.5 3.5 1.567 3.5 3.5-1.567 3.5-3.5 3.5z"
                  ></path>
                </g>
              </svg>
            </div>
            <span class="nav-text">Home</span>
          </a>
        </li>
        <li class="nav-item">
          <a href="/explore" class="nav-link" title="Explore">
            <div class="nav-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <g>
                  <path
                    d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z"
                  ></path>
                </g>
              </svg>
            </div>
            <span class="nav-text">Explore</span>
          </a>
        </li>
        <li class="nav-item">
          <a href="/notifications" class="nav-link" title="Notifications">
            <div class="nav-icon notification-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <g>
                  <path
                    d="M19.993 9.042C19.48 5.017 16.054 2 11.996 2s-7.49 3.021-7.999 7.051L2.866 18H7.1c.463 2.282 2.481 4 4.9 4s4.437-1.718 4.9-4h4.236l-1.143-8.958zM12 20c-1.306 0-2.417-.835-2.829-2h5.658c-.412 1.165-1.523 2-2.829 2zm-6.866-4l.847-6.698C6.364 6.272 8.941 4 11.996 4s5.627 2.268 6.013 5.295L18.864 16H5.134z"
                  ></path>
                </g>
              </svg>
              <span class="notification-badge">13</span>
            </div>
            <span class="nav-text">Notifications</span>
          </a>
        </li>
        <li class="nav-item">
          <a href="/chat" class="nav-link" title="Messages">
            <div class="nav-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true"> 
                <g>
                  <path
                    d="M1.998 5.5c0-1.381 1.119-2.5 2.5-2.5h15c1.381 0 2.5 1.119 2.5 2.5v13c0 1.381-1.119 2.5-2.5 2.5h-15c-1.381 0-2.5-1.119-2.5-2.5v-13zm2.5-.5c-.276 0-.5.224-.5.5v2.764l8 3.638 8-3.636V5.5c0-.276-.224-.5-.5-.5h-15zm15.5 5.463l-8 3.636-8-3.638V18.5c0 .276.224.5.5.5h15c.276 0 .5-.224.5-.5v-8.037z"
                  ></path>
                </g>
              </svg>
            </div>
            <span class="nav-text">Messages</span>
          </a>
        </li>
        <li class="nav-item">
          <a href="/bookmarks" class="nav-link" title="Bookmarks">
            <div class="nav-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <g>
                  <path
                    d="M4 4.5A2.5 2.5 0 0 1 6.5 2h11A2.5 2.5 0 0 1 20 4.5v18.44l-8-5.71-8 5.71V4.5z"
                  ></path>
                </g>
              </svg>
            </div>
            <span class="nav-text">Bookmarks</span>
          </a>
        </li>
        <li class="nav-item">
          <a href="/communities" class="nav-link" title="Communities">
            <div class="nav-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <g>
                  <path
                    d="M7.501 19.917L7.471 21H.472l.029-1.027c.184-6.618 3.736-8.977 7-8.977.963 0 1.95.212 2.87.672a9.115 9.115 0 0 1 2.129 1.73c.884.952 1.46 1.853 1.46 2.237 0 .529-.341.922-.907 1.122-.576.205-1.227.079-1.852-.358a6.756 6.756 0 0 0-1.198-.707c-.622-.293-1.262-.443-1.873-.443-1.237 0-3.045.461-3.629 5.668zM10.5 2a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7zM16.5 19.917L16.471 21h7l-.03-1.027c-.184-6.618-3.736-8.977-7-8.977-.963 0-1.95.212-2.87.672a9.115 9.115 0 0 0-2.129 1.73c-.884.952-1.46 1.853-1.46 2.237 0 .529.341.922.907 1.122.576.205 1.227.079 1.852-.358.466-.319.821-.526 1.198-.707.622-.293 1.262-.443 1.873-.443 1.237 0 3.045.461 3.629 5.668zM13.5 2a3.5 3.5 0 1 1 0 7 3.5 3.5 0 0 1 0-7z"
                  ></path>
                </g>
              </svg>
            </div>
            <span class="nav-text">Communities</span>
          </a>
        </li>
        <li class="nav-item">
          <a href="/premium" class="nav-link" title="Premium">
            <div class="nav-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <g>
                  <path
                    d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"
                  ></path>
                </g>
              </svg>
            </div>
            <span class="nav-text">Premium</span>
          </a>
        </li>
        <li class="nav-item">
          <a href="/profile/{userId}" class="nav-link" title="Profile">
            <div class="nav-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <g>
                  <path
                    d="M5.651 19h12.698c-.337-1.8-1.023-3.21-1.945-4.19C15.318 13.65 13.838 13 12 13s-3.317.65-4.404 1.81c-.922.98-1.608 2.39-1.945 4.19zm.486-5.56C7.627 11.85 9.648 11 12 11s4.373.85 5.863 2.44c1.477 1.58 2.366 3.8 2.632 6.46l.11 1.1H3.395l.11-1.1c.266-2.66 1.155-4.88 2.632-6.46zM12 4c-1.105 0-2 .9-2 2s.895 2 2 2 2-.9 2-2-.895-2-2-2zM8 6c0-2.21 1.791-4 4-4s4 1.79 4 4-1.791 4-4 4-4-1.79-4-4z"
                  ></path>
                </g>
              </svg>
            </div>
            <span class="nav-text">Profile</span>
          </a>
        </li>
        <li class="nav-item">
          <a href="/settings" class="nav-link" title="Settings">
            <div class="nav-icon">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <g>
                  <path
                    d="M3.75 12c0-4.56 3.69-8.25 8.25-8.25s8.25 3.69 8.25 8.25-3.69 8.25-8.25 8.25S3.75 16.56 3.75 12zM12 1.75C6.34 1.75 1.75 6.34 1.75 12S6.34 22.25 12 22.25 22.25 17.66 22.25 12 17.66 1.75 12 1.75zm-4.75 11.5c.69 0 1.25-.56 1.25-1.25s-.56-1.25-1.25-1.25S6 11.31 6 12s.56 1.25 1.25 1.25zm9.5 0c.69 0 1.25-.56 1.25-1.25s-.56-1.25-1.25-1.25-1.25.56-1.25 1.25.56 1.25 1.25 1.25zM13.25 12c0 .69-.56 1.25-1.25 1.25s-1.25-.56-1.25-1.25.56-1.25 1.25-1.25 1.25.56 1.25 1.25z"
                  ></path>
                </g>
              </svg>
            </div>
            <span class="nav-text">Settings</span>
          </a>
        </li>
        {#if isAdmin}
          <li class="nav-item">
            <a href="/admin" class="nav-link" title="Admin">
              <div class="nav-icon">
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <g>
                    <path d="M12 4a4 4 0 1 0 0 8 4 4 0 0 0 0-8zm0 2a2 2 0 1 1 0 4 2 2 0 0 1 0-4zm-7 8a7 7 0 0 1 14 0c-.33-1.8-1.02-3.21-1.94-4.19C15.32 13.65 13.84 13 12 13s-3.32.65-4.4.81c-.92.98-1.61 2.39-1.94 4.19zM5 14a5 5 0 0 0 10 0H5zM3 21v-2c0-2.76 2.24-5 5-5h8c2.76 0 5 2.24 5 5v2H3z"/>
                    <path d="M19 10l-2 2 2 2V10z"/>
                  </g>
                </svg>
              </div>
              <span class="nav-text">Admin</span>
            </a>
          </li>
        {/if}
        <li class="nav-item">
          <div class="nav-link theme-nav-link">
            <div class="nav-icon">
              <ThemeToggle />
            </div>
            <span class="nav-text">Toggle theme</span>
          </div>
        </li>
      </ul>
    </nav>

    <button
      class="post-button"
      type="button"
      onclick={() => (showPostModal = true)}
    >
      <span class="post-text">Post</span>
      <svg class="post-icon" viewBox="0 0 24 24" aria-hidden="true">
        <g>
          <path
            d="M23 3c-6.62-.1-10.38 2.421-13.05 6.03C7.29 12.61 6 17.331 6 22h2c0-1.007.07-2.012.19-3H12c4.1 0 7.48-3.082 7.94-7.054C22.79 10.147 23.17 6.359 23 3zm-7 8h-1.5v2H16c.63-.016 1.2-.08 1.72-.188C16.95 15.24 14.68 17 12 17H8.55c.57-2.512 1.57-4.851 3-6.78 2.16-2.912 5.29-4.911 9.45-5.187C20.95 8.079 19.9 11 16 11zM4 9V6H1V4h3V1h2v3h3v2H6v3H4z"
          ></path>
        </g>
      </svg>
    </button>

    <CreatePost show={showPostModal} onClose={() => (showPostModal = false)} />

    {#if isLoading}
      <div class="user-profile-loading">Loading profile...</div>
    {:else if user}
      <div
        class="user-profile-container"
        role="button"
        tabindex="0"
        aria-haspopup="true"
        aria-expanded={showLogoutPopup}
        onmouseenter={handleContainerMouseEnter}
        onmouseleave={handleContainerMouseLeave}
        onfocusin={handleContainerMouseEnter}
        onfocusout={handleContainerMouseLeave}
      >
        <button type="button" class="user-profile" tabindex="-1">
          <div class="user-avatar">
            <img
              src={user.profile_image_url || "https://via.placeholder.com/40"}
              alt="User avatar"
            />
          </div>
          <div class="user-info">
            <p class="user-name">{user.name || "User Name"}</p>
            <p class="user-handle">@{user.username || "username"}</p>
          </div>
          <div class="more-options">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <g>
                <path
                  d="M3 12c0-1.1.9-2 2-2s2 .9 2 2-.9 2-2 2-2-.9-2-2zm9 2c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm7 0c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2z"
                ></path>
              </g>
            </svg>
          </div>
        </button>

        {#if showLogoutPopup}
          <div
            class="logout-popup"
            role="menu"
            tabindex="-1"
            onmouseenter={handlePopupMouseEnter}
            onmouseleave={handlePopupMouseLeave}
          >
            <button
              type="button"
              role="menuitem"
              class="logout-button"
              onclick={logout}
            >
              Log out @{user.username || "username"}
            </button>
          </div>
        {/if}
      </div>
    {:else}
      <div class="user-profile-error">Could not load profile.</div>
    {/if}
  </div>
</aside>

<style>
  .left-sidebar {
    width: 275px;
    min-width: 88px; 
    height: 100vh;
    overflow-y: auto;
    background-color: var(--bg-color, #000);
    border-right: 1px solid rgb(47, 51, 54);
    display: flex;
    flex-direction: column; 
    transition: width 0.3s ease, min-width 0.3s ease;
    position: relative; 
  }

  .sidebar-content {
    width: 100%;
    padding: 0 12px; 
    display: flex;
    flex-direction: column;
    color: var(--text-color, #fff);
    height: 100%; 
  }

  .logo {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin: 2px 0;
    min-height: 52px; 
  }

  .logo-container {
    width: 52px;
    height: 52px;
    display: flex;
    justify-content: center;
    align-items: center;
    border-radius: 50%;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .logo-container:hover {
    background-color: rgba(231, 233, 234, 0.1);
  }
  
  .logo-container img {
    width: 30px; 
    height: 30px;
    border-radius: 3px; 
  }

  .toggle-sidebar-button {
    display: none; 
    background: none;
    border: none;
    color: var(--text-color);
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
  }

  .toggle-sidebar-button:hover {
    background-color: rgba(231, 233, 234, 0.1);
  }

  .navigation ul {
    list-style: none;
    padding: 0;
    margin: 0;
    width: 100%;
  }

  .nav-item {
    margin: 4px 0;
    width: 100%;
  }

  .nav-link {
    display: flex;
    align-items: center;
    padding: 12px;
    border-radius: 9999px;
    color: inherit;
    text-decoration: none;
    font-size: 20px;
    font-weight: 400;
    transition: background-color 0.2s;
  }

  .nav-link:hover {
    background-color: rgba(231, 233, 234, 0.1);
  }

  .nav-icon {
    margin-right: 20px;
    display: flex;
    align-items: center;
    width: 26.25px;
    height: 26.25px;
    position: relative; 
    flex-shrink: 0; 
  }

  .nav-icon svg {
    width: 100%;
    height: 100%;
    fill: currentColor;
  }
  
  .nav-text { 
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .notification-icon {
    position: relative;
  }

  .notification-badge {
    position: absolute;
    top: -5px;
    right: -5px;
    background-color: rgb(29, 155, 240);
    color: white;
    border-radius: 50%;
    min-width: 18px;
    height: 18px;
    font-size: 11px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
  }

  .post-button {
    margin: 16px 0; 
    padding: 15px 0;
    width: 90%; 
    max-width: 250px; 
    align-self: flex-start; 
    border: none;
    border-radius: 9999px;
    background-color: var(--primary-blue); 
    color: white;
    font-size: 17px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
    display: flex;
    justify-content: center;
    align-items: center;
  }

  .post-button:hover {
    background-color: var(--primary-blue-hover);
  }

  .post-icon {
    display: none; 
    width: 24px; 
    height: 24px;
    fill: white; 
  }
  
  .post-text {
    display: inline; 
  }

  .user-profile-container {
    position: relative;
    margin-top: auto;
    margin-bottom: 12px;
    border-radius: 9999px;
    outline: none;
    width: 100%; 
  }

  .user-profile-container:focus-visible {
    box-shadow: 0 0 0 2px var(--primary-color);
  }

  .logout-popup {
    position: absolute;
    bottom: calc(100% + 10px); 
    left: 0;
    right: 0; 
    margin-left: auto; 
    margin-right: auto;
    width: 90%; 
    max-width: 250px; 
    background-color: var(--bg-color, #000);
    border: 1px solid rgb(56, 68, 77);
    border-radius: 12px;
    box-shadow:
      rgba(136, 153, 166, 0.2) 0px 0px 15px,
      rgba(136, 153, 166, 0.15) 0px 0px 3px 1px;
    z-index: 10;
    overflow: hidden;
  }

  .logout-button {
    background: none;
    border: none;
    color: inherit;
    padding: 16px;
    width: 100%;
    text-align: left;
    cursor: pointer;
    font-size: 15px;
    font-weight: bold;
    transition: background-color 0.2s;
    display: block;
  }

  .logout-button:hover {
    background-color: rgba(231, 233, 234, 0.1);
  }

  .user-profile {
    background: none;
    border: none;
    padding: 12px;
    margin: 0;
    width: 100%;
    text-align: left;
    color: inherit;
    font: inherit;
    display: flex;
    align-items: center;
    border-radius: 9999px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .user-profile-container:hover .user-profile {
    background-color: rgba(231, 233, 234, 0.1);
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
    flex-shrink: 0; 
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-info {
    flex-grow: 1;
    min-width: 0; 
  }

  .user-name, .user-handle {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    margin: 0;
    font-size: 15px;
  }
  .user-name {
    font-weight: 700;
  }
  .user-handle {
    color: rgb(113, 118, 123);
  }

  .more-options {
    width: 20px;
    height: 20px;
    flex-shrink: 0;
  }

  .more-options svg {
    width: 100%;
    height: 100%;
    fill: currentColor;
  }

  .user-profile-loading,
  .user-profile-error {
    margin-top: auto; 
    padding: 12px;
    margin-bottom: 12px;
    color: rgb(113, 118, 123);
    font-size: 15px;
    display: flex;
    align-items: center;
    justify-content: center; 
    height: 64px; 
    text-align: center;
  }

  @media (max-width: 1280px) {
    .left-sidebar:not(.collapsed) { 
      width: 230px;
    }
  }

  @media (max-width: 1000px) {
    .toggle-sidebar-button {
      display: flex; 
      align-items: center;
      justify-content: center;
    }

    .left-sidebar {
      position: fixed; 
      z-index: 1000;
      height: 100vh;
      width: 68px; /* ADJUSTED from 88px */
      min-width: 68px; /* ADJUSTED from 88px */
    }
    
    .left-sidebar.collapsed {
        width: 68px; /* ADJUSTED from 88px */
        min-width: 68px; /* ADJUSTED from 88px */
    }

    .left-sidebar .sidebar-content {
      padding: 0 4px; 
      align-items: center; 
    }

    .left-sidebar .logo {
      justify-content: center; 
      width: 100%;
    }
     .left-sidebar .logo .logo-container {
       margin-right: 0; 
     }

    .left-sidebar .nav-link {
      justify-content: center; 
      width: fit-content; 
      padding: 12px;
      margin: 4px auto; 
    }

    .left-sidebar .nav-text,
    .left-sidebar .user-info,
    .left-sidebar .more-options,
    .left-sidebar .post-text {
      display: none;
    }

    .left-sidebar .nav-icon {
      margin-right: 0;
    }
    
    .left-sidebar .user-avatar {
       margin-right: 0;
    }
    
    .left-sidebar .user-profile {
        justify-content: center;
    }

    .left-sidebar .post-icon {
      display: block;
    }

    .left-sidebar .post-button {
      width: 50px; 
      height: 50px;
      padding: 0;
      border-radius: 50%;
      align-self: center; 
    }
    
    .left-sidebar .logout-popup {
      left: 100%; 
      bottom: auto;
      top: 50%;
      transform: translateY(-50%);
      margin-left: 10px; 
      width: 220px; 
    }

    .left-sidebar:not(.collapsed) {
      width: 250px; 
      min-width: 250px;
      box-shadow: 0 0 15px rgba(0, 0, 0, 0.2); 
    }

    .left-sidebar:not(.collapsed) .sidebar-content {
      padding: 0 12px; 
      align-items: stretch; 
    }

    .left-sidebar:not(.collapsed) .logo {
      justify-content: space-between; 
    }

    .left-sidebar:not(.collapsed) .nav-link {
      justify-content: flex-start; 
      width: 100%; 
      margin: 4px 0; 
    }

    .left-sidebar:not(.collapsed) .nav-text,
    .left-sidebar:not(.collapsed) .user-info,
    .left-sidebar:not(.collapsed) .more-options {
      display: block; 
    }
     .left-sidebar:not(.collapsed) .nav-text {
       display: inline; 
     }

    .left-sidebar:not(.collapsed) .post-text {
      display: inline;
    }

    .left-sidebar:not(.collapsed) .nav-icon {
      margin-right: 20px;
    }
    
    .left-sidebar:not(.collapsed) .user-avatar {
       margin-right: 12px;
    }
    
    .left-sidebar:not(.collapsed) .user-profile {
        justify-content: flex-start;
    }

    .left-sidebar:not(.collapsed) .post-icon {
      display: none;
    }

    .left-sidebar:not(.collapsed) .post-button {
      width: 90%; 
      height: auto;
      padding: 15px 0;
      border-radius: 9999px;
      align-self: flex-start;
    }
    
    .left-sidebar:not(.collapsed) .logout-popup {
        left: 0;
        right: 0;
        top: auto;
        bottom: calc(100% + 10px);
        transform: none;
        margin-left: auto;
        margin-right: auto;
        width: 90%;
    }
  }

  .theme-nav-link {
    cursor: default;
  }
  .theme-nav-link:hover {
    background-color: transparent; 
  }
</style>