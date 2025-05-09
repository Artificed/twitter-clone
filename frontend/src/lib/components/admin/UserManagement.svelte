<script lang="ts">
    import { onMount } from "svelte";
    import { toastStore } from "$lib/stores/toastStore";
    import userService from "$lib/api/services/user-service"; // Added import
    import type { UserDetailsDTO } from "$lib/api/dtos/user/response/summary"; // Added import
    
    // Updated User interface to match UserDetailsDTO and component needs
    interface User {
        id: string;
        name: string;
        username: string;
        email: string;
        profile_image_url: string;
        is_verified: boolean;
        is_banned: boolean;
        subscribed_to_newsletter: boolean; // Added from UserDetailsDTO
    }
    
    // State
    let users = $state<User[]>([]);
    let filteredUsers = $state<User[]>([]);
    let isLoading = $state(true);
    let searchQuery = $state("");
    let showBanModal = $state(false);
    let selectedUser = $state<User | null>(null);
    
    // Pagination
    let currentPage = $state(1);
    let itemsPerPage = $state(10);
    let totalPages = $derived(Math.ceil(filteredUsers.length / itemsPerPage));
    let paginatedUsers = $derived(
        filteredUsers.slice((currentPage - 1) * itemsPerPage, currentPage * itemsPerPage)
    );
    
    onMount(async () => {
        await loadUsers();
    });
    
    async function loadUsers() {
        isLoading = true;
        try {
            const response = await userService.getAllUserDetails();
            if (response.statusCode === 200 && response.payload) {
                users = response.payload.users.map((dto: UserDetailsDTO) => ({
                    id: dto.id,
                    name: dto.name,
                    username: dto.username,
                    email: dto.email,
                    profile_image_url: dto.profile_image_url,
                    is_verified: dto.is_verified,
                    is_banned: dto.is_banned,
                    subscribed_to_newsletter: dto.subscribed_to_newsletter,
                }));
                applyFilters();
            } else {
                toastStore.show("Error", "Failed to load users", "error");
                users = []; // Clear users on error
                filteredUsers = [];
            }
        } catch (error) {
            console.error('Error loading users:', error);
            toastStore.show("Error", "An unexpected error occurred while loading users.", "error");
            users = []; // Clear users on error
            filteredUsers = [];
        } finally {
            isLoading = false;
        }
    }
    
    function applyFilters() {
        const query = searchQuery.toLowerCase();
        
        filteredUsers = users.filter(user => 
            user.name.toLowerCase().includes(query) ||
            user.username.toLowerCase().includes(query) ||
            user.email.toLowerCase().includes(query)
        );
        
        // Reset to first page when filters change
        currentPage = 1;
    }
    
    function handleSearchInput() {
        applyFilters();
    }
    
    function openBanModal(user: User) {
        selectedUser = user;
        showBanModal = true;
    }
    
    function closeBanModal() {
        showBanModal = false;
        selectedUser = null;
    }
    
    async function toggleBanUser() {
        if (!selectedUser) return;
        
        const newBanStatus = !selectedUser.is_banned;
        
        try {
            const response = await userService.updateUserBan(selectedUser.id, { is_banned: newBanStatus });

            console.log(response)
            
            if (response.statusCode === 200) {
                // Update local state
                users = users.map(user => {
                    if (user.id === selectedUser!.id) {
                        return {
                            ...user,
                            is_banned: newBanStatus
                        };
                    }
                    return user;
                });
                applyFilters(); // Re-apply filters to update filteredUsers and paginatedUsers
                
                const action = newBanStatus ? 'banned' : 'unbanned';
                toastStore.show("Success",  `User ${selectedUser.username} has been ${action}.`, "success");
                
                // If this was a ban action (not an unban), we might send an email notification
                // This logic would typically be on the backend.
                if (newBanStatus) {
                    // Mock email notification for now, or remove if handled by backend
                    console.log(`Email notification for ban would be sent to ${selectedUser.email}`);
                }
                
                closeBanModal();
            } else {
                toastStore.show("Error", "Failed to update user ban status", "error");
            }
        } catch (error) {
            console.error('Error toggling ban status:', error);
            toastStore.show("Error", "An unexpected error occurred while updating ban status.", "error");
        }
    }
    
    function nextPage() {
        if (currentPage < totalPages) {
            currentPage++;
        }
    }
    
    function prevPage() {
        if (currentPage > 1) {
            currentPage--;
        }
    }
</script>

<div class="user-management">
    <h2>User Management</h2>
    <p class="description">Manage users, view user information, and ban/unban users.</p>
    
    <div class="search-bar">
        <input 
            type="text" 
            placeholder="Search by name, username, or email" 
            bind:value={searchQuery}
            oninput={handleSearchInput}
        />
    </div>
    
    {#if isLoading}
        <div class="loading">
            <div class="loading-spinner"></div>
            <p>Loading users...</p>
        </div>
    {:else if filteredUsers.length === 0}
        <div class="empty-state">
            <p>No users found matching your search.</p>
        </div>
    {:else}
        <div class="user-list">
            <table>
                <thead>
                    <tr>
                        <th>User</th>
                        <th>Email</th>
                        <th>Status</th>
                        <th>Newsletter</th> 
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {#each paginatedUsers as user}
                        <tr class:banned={user.is_banned}>
                            <td class="user-cell">
                                <div class="user-info">
                                    <img src={user.profile_image_url || '/vite.svg'} alt={user.name} class="user-avatar" />
                                    <div>
                                        <div class="user-name">
                                            {user.name}
                                            {#if user.is_verified}
                                                <span class="verified-badge">
                                                    <svg viewBox="0 0 24 24" width="16" height="16">
                                                        <path fill="#1DA1F2" d="M22.5 12.5c0-1.58-.875-2.95-2.148-3.6.154-.435.238-.905.238-1.4 0-2.21-1.71-3.998-3.818-3.998-.47 0-.92.084-1.336.25C14.818 2.415 13.51 1.5 12 1.5s-2.816.917-3.437 2.25c-.415-.165-.866-.25-1.336-.25-2.11 0-3.818 1.79-3.818 4 0 .494.083.964.237 1.4-1.272.65-2.147 2.018-2.147 3.6 0 1.495.782 2.798 1.942 3.486-.02.17-.032.34-.032.514 0 2.21 1.708 4 3.818 4 .47 0 .92-.086 1.335-.25.62 1.334 1.926 2.25 3.437 2.25 1.512 0 2.818-.916 3.437-2.25.415.163.865.248 1.336.248 2.11 0 3.818-1.79 3.818-4 0-.174-.012-.344-.033-.513 1.158-.687 1.943-1.99 1.943-3.484zm-6.616-3.334l-4.334 6.5c-.145.217-.382.334-.625.334-.143 0-.288-.04-.416-.126l-.115-.094-2.415-2.415c-.293-.293-.293-.768 0-1.06s.768-.294 1.06 0l1.77 1.767 3.825-5.74c.23-.345.696-.436 1.04-.207.346.23.44.696.21 1.04z" />
                                                    </svg>
                                                </span>
                                            {/if}
                                        </div>
                                        <div class="user-username">@{user.username}</div>
                                    </div>
                                </div>
                            </td>
                            <td>{user.email}</td>
                            <td>
                                <span class="status-badge {user.is_banned ? 'banned' : 'active'}">
                                    {user.is_banned ? 'Banned' : 'Active'}
                                </span>
                            </td>
                            <td>
                                <span class="subscription-badge {user.subscribed_to_newsletter ? 'subscribed' : 'unsubscribed'}">
                                    {user.subscribed_to_newsletter ? 'Subscribed' : 'Not Subscribed'}
                                </span>
                            </td>
                            <td>
                                <button 
                                    class="ban-button {user.is_banned ? 'unban' : 'ban'}" 
                                    onclick={() => openBanModal(user)}
                                >
                                    {user.is_banned ? 'Unban' : 'Ban'}
                                </button>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
            
            <div class="pagination">
                <button 
                    class="pagination-button" 
                    onclick={prevPage} 
                    disabled={currentPage === 1}
                >
                    Previous
                </button>
                <span class="pagination-info">
                    Page {currentPage} of {totalPages}
                </span>
                <button 
                    class="pagination-button" 
                    onclick={nextPage} 
                    disabled={currentPage === totalPages}
                >
                    Next
                </button>
            </div>
        </div>
    {/if}
    
    {#if showBanModal && selectedUser}
        <div class="modal-overlay">
            <div class="modal">
                <div class="modal-header">
                    <h3>{selectedUser.is_banned ? 'Unban User' : 'Ban User'}</h3>
                    <button class="close-button" onclick={closeBanModal}>×</button>
                </div>
                <div class="modal-content">
                    <p class="user-info-modal">
                        <strong>User:</strong> {selectedUser.name} (@{selectedUser.username})
                    </p>
                    
                    <div class="modal-actions">
                        <button class="cancel-button" onclick={closeBanModal}>Cancel</button>
                        <button 
                            class="confirm-button {selectedUser.is_banned ? 'unban' : 'ban'}" 
                            onclick={toggleBanUser}
                        >
                            {selectedUser.is_banned ? 'Confirm Unban' : 'Confirm Ban'}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .user-management {
        width: 100%;
    }
    
    h2 {
        font-size: 20px;
        font-weight: 700;
        margin-bottom: 8px;
    }
    
    .description {
        color: var(--secondary-text-color);
        margin-bottom: 24px;
    }
    
    .search-bar {
        margin-bottom: 16px;
    }
    
    .search-bar input {
        width: 100%;
        padding: 10px 16px;
        border-radius: 4px;
        border: 1px solid var(--border-color);
        background-color: var(--bg-color);
        color: var(--text-color);
        font-size: 14px;
    }
    
    .loading {
        display: flex;
        flex-direction: column;
        align-items: center;
        padding: 40px 0;
    }
    
    .loading-spinner {
        width: 30px;
        height: 30px;
        border: 3px solid rgba(255, 255, 255, 0.3);
        border-top: 3px solid var(--primary-accent-color);
        border-radius: 50%;
        animation: spin 1s linear infinite;
        margin-bottom: 16px;
    }
    
    @keyframes spin {
        0% { transform: rotate(0deg); }
        100% { transform: rotate(360deg); }
    }
    
    .empty-state {
        text-align: center;
        padding: 40px 0;
        color: var(--secondary-text-color);
    }
    
    .user-list {
        overflow-x: auto;
    }
    
    table {
        width: 100%;
        border-collapse: collapse;
    }
    
    th {
        text-align: left;
        padding: 12px;
        border-bottom: 1px solid var(--border-color);
        color: var(--secondary-text-color);
        font-weight: 600;
        font-size: 14px;
    }
    
    td {
        padding: 12px;
        border-bottom: 1px solid var(--border-color);
    }
    
    tr:hover {
        background-color: var(--hover-overlay-color);
    }
    
    tr.banned {
        background-color: rgba(244, 33, 46, 0.1);
    }
    
    tr.banned:hover {
        background-color: rgba(244, 33, 46, 0.15);
    }
    
    .user-cell {
        width: 220px;
    }
    
    .user-info {
        display: flex;
        align-items: center;
    }
    
    .user-avatar {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        margin-right: 12px;
    }
    
    .user-name {
        font-weight: 600;
        display: flex;
        align-items: center;
    }
    
    .verified-badge {
        margin-left: 4px;
    }
    
    .user-username {
        color: var(--secondary-text-color);
        font-size: 14px;
    }
    
    .status-badge {
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: 600;
    }
    
    .status-badge.active {
        background-color: rgba(0, 186, 124, 0.1);
        color: rgb(0, 186, 124);
    }
    
    .status-badge.banned {
        background-color: rgba(244, 33, 46, 0.1);
        color: rgb(244, 33, 46);
    }
    
    .subscription-badge {
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: 600;
    }
    
    .subscription-badge.subscribed {
        background-color: rgba(0, 186, 124, 0.1); /* Similar to active */
        color: rgb(0, 186, 124);
    }
    
    .subscription-badge.unsubscribed {
        background-color: rgba(110, 118, 125, 0.1); /* Similar to free/neutral */
        color: var(--secondary-text-color);
    }
    
    .ban-button {
        padding: 4px 12px;
        border-radius: 4px;
        font-size: 14px;
        font-weight: 600;
        cursor: pointer;
        border: none;
        transition: all 0.2s;
    }
    
    .ban-button.ban {
        background-color: rgba(244, 33, 46, 0.1);
        color: rgb(244, 33, 46);
    }
    
    .ban-button.ban:hover {
        background-color: rgba(244, 33, 46, 0.2);
    }
    
    .ban-button.unban {
        background-color: rgba(0, 186, 124, 0.1);
        color: rgb(0, 186, 124);
    }
    
    .ban-button.unban:hover {
        background-color: rgba(0, 186, 124, 0.2);
    }
    
    .pagination {
        display: flex;
        justify-content: center;
        align-items: center;
        margin-top: 24px;
        gap: 16px;
    }
    
    .pagination-button {
        padding: 8px 16px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        color: var(--text-color);
        cursor: pointer;
        transition: all 0.2s;
    }
    
    .pagination-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }
    
    .pagination-button:not(:disabled):hover {
        background-color: var(--hover-overlay-color);
    }
    
    .pagination-info {
        color: var(--secondary-text-color);
    }
    
    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: rgba(0, 0, 0, 0.6);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 1000;
    }
    
    .modal {
        background-color: var(--bg-color);
        border-radius: 8px;
        width: 90%;
        max-width: 500px;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    }
    
    .modal-header {
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
        display: flex;
        justify-content: space-between;
        align-items: center;
    }
    
    .modal-header h3 {
        margin: 0;
        font-size: 18px;
    }
    
    .close-button {
        background: transparent;
        border: none;
        font-size: 24px;
        cursor: pointer;
        color: var(--secondary-text-color);
    }
    
    .modal-content {
        padding: 16px;
    }
    
    .user-info-modal {
        margin-bottom: 16px;
    }
    
    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 12px;
        margin-top: 16px; 
    }
    
    .cancel-button {
        padding: 8px 16px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        color: var(--text-color);
        cursor: pointer;
    }
    
    .confirm-button {
        padding: 8px 16px;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
        border: none;
    }
    
    .confirm-button.ban {
        background-color: rgb(244, 33, 46);
        color: white;
    }
    
    /* Removed disabled state for ban button as reason is no longer required */
    
    .confirm-button.unban {
        background-color: rgb(0, 186, 124);
        color: white;
    }
    
    @media (max-width: 768px) {
        .user-cell {
            width: 180px;
        }
        
        .user-avatar {
            width: 32px;
            height: 32px;
        }
        
        th, td {
            padding: 8px;
            font-size: 14px;
        }
        
        .user-username {
            font-size: 12px;
        }
    }
</style>