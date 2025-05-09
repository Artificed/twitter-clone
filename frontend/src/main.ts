import { mount } from "svelte";
import "./app.css";
import App from "./App.svelte";

(function initTheme() {
  const savedTheme = localStorage.getItem("theme");
  document.documentElement.setAttribute("data-theme", savedTheme);
})();

const app = mount(App, {
  target: document.getElementById("app")!,
});

export default app;
