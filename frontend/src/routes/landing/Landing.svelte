<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import logoDark from "../../assets/logo-dark.jpeg";
  import logoLight from "../../assets/logo-light.jpeg";
  import { writable } from "svelte/store";
  import authService from "$lib/api/services/auth-service";

  const theme = writable<"light" | "dark">("light");
  let observer: MutationObserver | null = null;

  onMount(async () => {
    const status = await authService.checkAuthStatus();
    if (status.isAuthenticated) {
      authService.redirectAuthenticated();
    }

    const stored = localStorage.getItem("theme");
    if (
      stored === "dark" ||
      (!stored && window.matchMedia("(prefers-color-scheme: dark)").matches)
    ) {
      theme.set("dark");
    } else {
      theme.set("light");
    }

    observer = new MutationObserver(() => {
      const t = document.documentElement.getAttribute("data-theme");
      if (t === "dark" || t === "light") theme.set(t);
    });
    observer.observe(document.documentElement, { attributes: true });
  });

  onDestroy(() => {
    if (observer) {
      observer.disconnect();
    }
  });
</script>

<div class="landing-main">
  <div class="landing-left">
    {#if $theme === "dark"}
      <img src={logoDark} alt="AY.com Logo" class="ay-logo" />
    {:else}
      <img src={logoLight} alt="AY.com Logo" class="ay-logo" />
    {/if}
  </div>
  <div class="landing-right">
    <h1 class="happening">Happening now</h1>
    <h2 class="join">Join today.</h2>
    <p class="desc">Connect, share, engage.</p>
    <div class="cta-group">
      <span class="cta-label">Don't have an account?</span>
      <a href="/register" class="cta-btn create">Create account</a>
      <div class="terms">
        By signing up, you agree to the <a href="/terms">Terms of Service</a>
        and
        <a href="/privacy">Privacy Policy</a>, including
        <a href="/cookies">Cookie Use</a>.
      </div>
    </div>
    <div class="cta-group alt">
      <span class="cta-label">Already have an account?</span>
      <a href="/login" class="cta-btn signin">Sign in</a>
    </div>
  </div>
</div>

<style>
  .landing-main {
    display: flex;
    min-height: 100vh;
    background: var(--primary-color);
    color: var(--white-color);
    font-family: var(--font-family);
    transition:
      color var(--transition-speed),
      background-color var(--transition-speed);
  }
  .landing-left {
    flex: 1 1 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--primary-color);
    transition:
      color var(--transition-speed),
      background-color var(--transition-speed);
  }
  .ay-logo {
    width: 60%;
    max-width: 520px;
    min-width: 320px;
    height: auto;
    display: block;
    transition: opacity var(--transition-speed);
  }
  .landing-right {
    flex: 1 1 0;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 0 6vw;
    background: var(--primary-color);
    color: var(--secondary-color);
    min-width: 350px;
    transition:
      color var(--transition-speed),
      background-color var(--transition-speed);
  }
  .happening {
    font-size: 3.2rem;
    font-weight: 800;
    margin-bottom: 1.5rem;
    letter-spacing: -2px;
  }
  .join {
    font-size: 2.1rem;
    font-weight: 700;
    margin-bottom: 0.7rem;
  }
  .desc {
    font-size: 1.25rem;
    font-weight: 400;
    margin-bottom: 2.5rem;
    color: #bcbcbc;
  }
  .cta-group {
    margin-bottom: 2.2rem;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
  }
  .cta-label {
    font-size: 1.1rem;
    font-weight: 500;
    margin-bottom: 0.7rem;
  }
  .cta-btn {
    display: block;
    width: 260px;
    max-width: 100%;
    padding: 0.95rem 0;
    border-radius: 999px;
    font-size: 1.15rem;
    font-weight: 700;
    text-align: center;
    text-decoration: none;
    margin-bottom: 0.7rem;
    transition:
      background 0.18s,
      color 0.18s,
      box-shadow 0.18s;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
    border: none;
    outline: none;
    cursor: pointer;
  }
  .cta-btn.create {
    background: #1da1f2;
    color: #fff;
  }
  .cta-btn.create:hover {
    background: #1a8cd8;
  }
  .terms {
    font-size: 0.85rem;
    color: #bcbcbc;
    max-width: 320px;
    line-height: 1.4;
  }
  .terms a {
    color: #1da1f2;
    text-decoration: underline;
  }
  .cta-group.alt {
    margin-top: 2.5rem;
  }
  .cta-btn.signin {
    background: transparent;
    color: #1da1f2;
    border: 2px solid #1da1f2;
  }
  .cta-btn.signin:hover {
    background: #1a8cd8;
    color: #fff;
  }
  @media (max-width: 900px) {
    .landing-main {
      flex-direction: column;
    }
    .landing-left,
    .landing-right {
      min-width: 0;
      width: 100%;
      padding: 2rem 0;
    }
    .landing-right {
      padding: 2rem 5vw;
      align-items: center;
    }
    .ay-logo {
      width: 40vw;
      min-width: 180px;
      max-width: 320px;
    }
  }
</style>
