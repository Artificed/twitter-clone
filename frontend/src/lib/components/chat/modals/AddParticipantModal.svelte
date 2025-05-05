<script lang="ts">
    import { onMount } from 'svelte';
    import userService from '$lib/api/services/user-service';
    import chatService from '$lib/api/services/chat-service';
    import type { UserSummaryDto } from '$lib/api/dtos/user/response/summary';
    import { websocketActions } from '$lib/stores/websocketStore';

    export let show: boolean;
    export let chatId: string;
    export let close: () => void;

    let users: UserSummaryDto[] = [];
    let currentParticipantIds = new Set<string>();
    let loading = false;
    let error: string | null = null;

    async function fetchData() { 
        if (!show || !chatId) return;
        loading = true;
        error = null;
        users = [];
        currentParticipantIds.clear();

        try {
            const [usersResponse, participantsResponse] = await Promise.all([
                userService.getAllUsers(),
                chatService.getChatParticipants({ chatId })
            ]);

            console.log('All Users API Response:', usersResponse);
            console.log('Participants API Response:', participantsResponse);

            if (usersResponse.statusCode === 200 && usersResponse.payload) {
                users = usersResponse.payload.users || [];
            } else {
                throw new Error(usersResponse.error || `Failed to fetch users (Status: ${usersResponse.statusCode})`);
            }

            if (participantsResponse.statusCode === 200 && participantsResponse.payload) {
                participantsResponse.payload.participants.forEach(p => currentParticipantIds.add(p.id));
            } else {
                console.error('Failed to fetch current participants:', participantsResponse.error || 'Unknown error');
            }

        } catch (err: any) {
            console.error('Error fetching data for modal:', err);
            error = err.message || 'An unexpected error occurred.';
        } finally {
            loading = false;
        }
    }

    async function handleAddParticipant(userId: string) {
        if (!chatId) return;
        try {
            websocketActions.addParticipant({ chat_id: chatId, user_id: userId });

            // Optimistically update the UI
            currentParticipantIds.add(userId);
            currentParticipantIds = currentParticipantIds; // Trigger reactivity

            console.log(`Sent request to add participant ${userId} to chat ${chatId}`);
        } catch (err) {
            console.error(`Failed to send add participant request for user ${userId}:`, err);
            // Optionally show an error message to the user
            error = `Failed to add participant. Please try again.`;
        }
    }

    $: if (show && chatId) {
        fetchData();
    }
</script>

{#if show}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="modal-overlay" onclick={close}>
        <div class="modal-container" onclick={e => e.stopPropagation()}>
            <div class="modal-header">
                <button class="close-button" aria-label="close-button" onclick={close}>
                    <svg viewBox="0 0 24 24" aria-hidden="true">
                        <g><path d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"></path></g>
                    </svg>
                </button>
                <h2 class="modal-title">Add Participants</h2>
                <div class="placeholder-button"></div>
            </div>

            <div class="modal-content">
                {#if loading}
                    <div class="loading-indicator">Loading...</div> 
                {:else if error}
                    <div class="error-message">Error: {error}</div>
                {:else if users.length === 0}
                    <div class="no-results">No users found.</div>
                {:else}
                    <ul class="user-list">
                        {#each users as user (user.user_id)}
                            {@const isParticipant = currentParticipantIds.has(user.user_id)} 
                            <li class="user-item">
                                <div class="user-avatar">
                                    <img
                                        src={user.profile_image_url || '/vite.svg'}
                                        alt={user.username}
                                    />
                                </div>
                                <div class="user-info">
                                    <div class="user-name">{user.name}</div>
                                    <div class="user-handle">@{user.username}</div>
                                </div>
                                <button
                                    class="add-button"
                                    class:disabled={isParticipant}
                                    onclick={() => handleAddParticipant(user.user_id)}
                                    disabled={isParticipant}
                                >
                                    {isParticipant ? 'Added' : 'Add'} 
                                </button>
                            </li>
                        {/each}
                    </ul>
                {/if}
            </div>
        </div>
    </div>
{/if}

<style>
    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: rgba(0, 0, 0, 0.4);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 1000;
    }

    .modal-container {
        background-color: var(--bg-color);
        border-radius: 16px;
        width: 600px;
        max-width: 90vw;
        height: 600px;
        max-height: 90vh;
        display: flex;
        flex-direction: column;
        overflow: hidden;
        box-shadow: 0 10px 25px rgba(0, 0, 0, 0.1);
        color: var(--text-color);
    }

    .modal-header {
        display: flex;
        align-items: center;
        padding: 12px 16px;
        border-bottom: 1px solid var(--gray-color);
        flex-shrink: 0; 
    }

    .close-button {
        display: flex;
        align-items: center;
        justify-content: center;
        background: none;
        border: none;
        color: var(--text-color);
        cursor: pointer;
        padding: 8px;
        border-radius: 50%;
        width: 36px;
        height: 36px;
    }

    .close-button:hover {
        background-color: var(--light-gray-muted-color);
    }

    .close-button svg {
        width: 20px;
        height: 20px;
        fill: currentColor;
    }

    .modal-title {
        margin: 0 12px;
        font-size: 20px;
        font-weight: bold;
        flex-grow: 1;
        color: var(--text-color);
    }

    .placeholder-button {
        width: 36px;
        min-width: 36px;
    }

    .modal-content {
        flex-grow: 1;
        overflow-y: auto;
        padding: 0; 
    }

    .loading-indicator,
    .error-message,
    .no-results {
        padding: 20px;
        text-align: center;
        color: var(--dark-gray-color);
    }

    .error-message {
        color: var(--error-color);
    }

    .user-list {
        list-style: none;
        padding: 0;
        margin: 0;
    }

    .user-item {
        display: flex;
        align-items: center;
        padding: 12px 16px;
        border-bottom: 1px solid var(--light-gray-color);
    }

    .user-item:last-child {
        border-bottom: none;
    }

    .user-avatar {
        width: 48px;
        height: 48px;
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
        margin-right: 1rem; 
    }

    .user-name {
        font-weight: bold;
        font-size: 15px;
    }

    .user-handle {
        color: var(--dark-gray-color);
        font-size: 14px;
    }

    .add-button {
        background-color: var(--secondary-color);
        color: var (--primary-color);
        border: none;
        border-radius: 24px;
        padding: 6px 12px; 
        font-weight: bold;
        cursor: pointer;
        font-size: 14px;
        transition: background-color var(--fast-transition-speed);
        flex-shrink: 0;
    }

    .add-button:hover {
        opacity: 0.9;
    }

    .add-button.disabled {
        background-color: var(--dark-gray-color);
        cursor: not-allowed;
        opacity: 0.6;
    }

    .add-button.disabled:hover {
        opacity: 0.6; 
    }

    @media (max-width: 480px) {
        .modal-container {
            width: 100%;
            height: 100%;
            max-width: 100%;
            max-height: 100%;
            border-radius: 0;
        }
    }
</style>