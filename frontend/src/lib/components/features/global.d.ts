interface GrecaptchaRenderOptions {
  sitekey: string;
  theme?: "light" | "dark";
  size?: "normal" | "compact";
  tabindex?: number;
  callback?: (token: string) => void;
  "expired-callback"?: () => void;
  "error-callback"?: () => void;
}

interface Window {
  grecaptcha: {
    render(container: HTMLElement, parameters: GrecaptchaRenderOptions): number;
  };
}
