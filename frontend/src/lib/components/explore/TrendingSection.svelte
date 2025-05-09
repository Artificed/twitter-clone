<script lang="ts">
    import type { TrendingHashtagDTO } from "$lib/api/dtos/content/response/trending-hashtags";
    import { navigate } from "svelte-routing";
    import LoadingSkeleton from "$lib/components/home/LoadingSkeleton.svelte";
    
    // Props
    let { hashtags, isLoading } = $props<{
        hashtags: TrendingHashtagDTO[];
        isLoading: boolean;
    }>();
    
    function navigateToHashtagResults(hashtag: string) {
        navigate(`/explore?query=%23${encodeURIComponent(hashtag)}`);
    }
</script>

<div class="trending-section">
    <h2>Trending</h2>
    
    {#if isLoading}
        <div class="trending-loading">
            <LoadingSkeleton />
        </div>
    {:else if hashtags.length === 0}
        <div class="trending-empty">
            <p>No trending topics available right now.</p>
        </div>
    {:else}
        <div class="trending-list">
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            {#each hashtags as hashtag, index}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore event_directive_deprecated -->
                <div 
                    class="trending-item" 
                    on:click={() => navigateToHashtagResults(hashtag.text.replace('#', ''))}
                >
                    <div class="trending-rank">
                        <span>{index + 1}</span>
                    </div>
                    <div class="trending-content">
                        <span class="trending-category">Trending</span>
                        <h3 class="trending-hashtag">{hashtag.text}</h3>
                        <span class="trending-count">{hashtag.thread_count} threads</span>
                    </div>
                </div>
            {/each}
        </div>
    {/if}
</div>

<style>
    .trending-section {
        width: 100%;
        margin-top: 16px;
    }

    h2 {
        font-size: 20px;
        font-weight: 700;
        margin: 0 0 16px 16px;
    }

    .trending-loading,
    .trending-empty {
        padding: 16px;
    }

    .trending-empty p {
        color: var(--secondary-text-color);
        text-align: center;
        padding: 32px 0;
    }

    .trending-list {
        display: flex;
        flex-direction: column;
    }

    .trending-item {
        display: flex;
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .trending-item:hover {
        background-color: rgba(255, 255, 255, 0.05);
    }

    .trending-rank {
        width: 24px;
        height: 24px;
        margin-right: 12px;
        font-weight: 600;
        color: var(--secondary-text-color);
    }

    .trending-content {
        flex: 1;
    }

    .trending-category {
        display: block;
        font-size: 13px;
        color: var(--secondary-text-color);
        margin-bottom: 4px;
    }

    .trending-hashtag {
        font-size: 16px;
        font-weight: 700;
        margin: 0 0 4px;
    }

    .trending-count {
        font-size: 13px;
        color: var(--secondary-text-color);
    }

    @media (max-width: 768px) {
        .trending-item {
            padding: 12px 16px;
        }
        
        .trending-hashtag {
            font-size: 15px;
        }
    }
</style>