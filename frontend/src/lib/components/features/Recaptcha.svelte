<script lang="ts">
  import { onMount, tick, onDestroy } from "svelte";

  export let siteKey: string = "6LdbNScrAAAAAMV4uuM58GegvmuElzgCY4wSyZqB";
  export let theme: "light" | "dark" = "light";
  export let size: "normal" | "compact" = "normal";
  export let tabindex: number = 0;

  import { createEventDispatcher } from "svelte";
  const dispatch = createEventDispatcher();

  let response = "";
  export { response };

  let recaptchaContainer: HTMLDivElement;
  let widgetId: number | null = null;

  function renderRecaptcha() {
    if (typeof window.grecaptcha !== "undefined" && recaptchaContainer) {
      if (widgetId !== null) {
        (window.grecaptcha as unknown as { reset(id: number): void }).reset(
          widgetId,
        );
        return;
      }
      widgetId = window.grecaptcha.render(recaptchaContainer, {
        sitekey: siteKey,
        theme,
        size,
        tabindex,
        callback: (token: string) => {
          // console.log("Recaptcha callback fired", token);
          // response = token;
          // const event = new CustomEvent("verify", { detail: { token } });
          dispatch("verify", { token });
        },
        "expired-callback": () => {
          response = "";
          const event = new CustomEvent("expired");
          recaptchaContainer.dispatchEvent(event);
        },
      });
    }
  }

  function loadScript(): Promise<void> {
    return new Promise((resolve, reject) => {
      if (window.grecaptcha) {
        resolve();
        return;
      }
      if (document.getElementById("recaptcha-script")) {
        // Already loading, wait for it
        const check = () => {
          if (window.grecaptcha) resolve();
          else setTimeout(check, 50);
        };
        check();
        return;
      }
      const script = document.createElement("script");
      script.id = "recaptcha-script";
      script.src = "https://www.google.com/recaptcha/api.js";
      script.async = true;
      script.defer = true;
      script.onload = () => resolve();
      script.onerror = reject;
      document.body.appendChild(script);
    });
  }

  function waitForGrecaptcha(): Promise<void> {
    return new Promise((resolve) => {
      function check() {
        if (
          window.grecaptcha &&
          typeof window.grecaptcha.render === "function"
        ) {
          resolve();
        } else {
          setTimeout(check, 50);
        }
      }
      check();
    });
  }

  onMount(async () => {
    await loadScript();
    await waitForGrecaptcha();
    await tick();
    renderRecaptcha();
  });

  onDestroy(() => {
    if (widgetId !== null && window.grecaptcha) {
      (window.grecaptcha as unknown as { reset(id: number): void }).reset(
        widgetId,
      );
    }
  });
</script>

<div bind:this={recaptchaContainer}></div>
