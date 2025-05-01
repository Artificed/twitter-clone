<div class="thread skeleton-thread">
  <div class="thread-avatar skeleton"></div>
  <div class="thread-content">
    <div class="thread-header">
      <div class="thread-name skeleton"></div>
      <div class="thread-username skeleton"></div>
    </div>
    <div class="thread-text skeleton"></div>
    <div class="thread-text skeleton short"></div>
    <div class="thread-actions">
      <div class="thread-action skeleton"></div>
      <div class="thread-action skeleton"></div>
      <div class="thread-action skeleton"></div>
    </div>
  </div>
</div>

<style>
  .skeleton {
    background: linear-gradient(
      90deg,
      var(--skeleton-base-color) 25%,
      var(--skeleton-highlight-color) 50%,
      var(--skeleton-base-color) 75%
    );
    background-size: 200% 100%;
    animation: loading 1.5s infinite;
    border-radius: 4px;
  }

  .skeleton-thread {
    display: flex;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    pointer-events: none;
  }

  .skeleton-thread .thread-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    margin-right: 12px;
    flex-shrink: 0;
  }

  .skeleton-thread .thread-content {
    flex-grow: 1;
  }

  .skeleton-thread .thread-header {
    display: flex;
    gap: 8px;
    margin-bottom: 8px;
  }

  .skeleton-thread .thread-name {
    width: 100px;
    height: 14px;
  }

  .skeleton-thread .thread-username {
    width: 80px;
    height: 14px;
  }

  .skeleton-thread .thread-text {
    height: 16px;
    margin-bottom: 8px;
    width: 100%;
  }
  .skeleton-thread .thread-text.short {
    width: 60%;
  }

  .skeleton-thread .thread-actions {
    display: flex;
    justify-content: space-between;
    max-width: 425px;
    margin-top: 12px;
  }

  .skeleton-thread .thread-action {
    width: 60px;
    height: 20px;
    border-radius: 9999px;
  }

  @keyframes loading {
    0% {
      background-position: 200% 0;
    }
    100% {
      background-position: -200% 0;
    }
  }
</style>
