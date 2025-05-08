<script lang="ts">
  let { size = 24, color = "currentColor" } = $props<{
    size?: number;
    color?: string;
  }>();
</script>

<div class="spinner-container" style="--spinner-size: {size}px; --spinner-color: {color};">
  <svg class="spinner" viewBox="0 0 50 50" aria-label="Loading">
    <circle class="path" cx="25" cy="25" r="20" fill="none" stroke-width="5"></circle>
  </svg>
</div>

<style>
  .spinner-container {
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  
  .spinner {
    width: var(--spinner-size);
    height: var(--spinner-size);
    animation: rotate 2s linear infinite;
  }
  
  .path {
    stroke: var(--spinner-color);
    stroke-linecap: round;
    animation: dash 1.5s ease-in-out infinite;
  }
  
  @keyframes rotate {
    100% {
      transform: rotate(360deg);
    }
  }
  
  @keyframes dash {
    0% {
      stroke-dasharray: 1, 150;
      stroke-dashoffset: 0;
    }
    50% {
      stroke-dasharray: 90, 150;
      stroke-dashoffset: -35;
    }
    100% {
      stroke-dasharray: 90, 150;
      stroke-dashoffset: -124;
    }
  }
</style>