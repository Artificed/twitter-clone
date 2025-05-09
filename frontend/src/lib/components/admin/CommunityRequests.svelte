<script lang="ts">
    import { onMount } from "svelte";
    import { toastStore } from "$lib/stores/toastStore";
    
    interface CommunityRequest {
        id: string;
        name: string;
        description: string;
        requested_by: {
            id: string;
            name: string;
            username: string;
            profile_image_url: string;
        };
        created_at: string;
        status: 'pending' | 'approved' | 'rejected';
        category: string;
        banner_image_url?: string;
        member_count_goal: number;
        reason: string;
    }
    
    let isLoading = $state(true);
    let communityRequests = $state<CommunityRequest[]>([]);
    let showDetailModal = $state(false);
    let selectedRequest = $state<CommunityRequest | null>(null);
    let rejectionReason = $state("");
    let isProcessing = $state(false);
    let pendingCount = $derived(
        communityRequests.filter(req => req.status === 'pending').length
    );
    
    let statusFilter = $state<'all' | 'pending' | 'approved' | 'rejected'>('all');
    
    let filteredRequests = $derived(
        statusFilter === 'all' 
            ? communityRequests 
            : communityRequests.filter(req => req.status === statusFilter)
    );
    
    onMount(async () => {
        await loadCommunityRequests();
    });
    
    async function loadCommunityRequests() {
        isLoading = true;
        try {
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            communityRequests = Array.from({ length: 15 }, (_, i) => {
                const status: ('pending' | 'approved' | 'rejected')[] = ['pending', 'approved', 'rejected'];
                const categories = ['Gaming', 'Technology', 'Sports', 'Entertainment', 'Education', 'Art', 'Music'];
                
                const statusIdx = i < 8 ? 0 : i < 12 ? 1 : 2;
                
                return {
                    id: `req-${i + 1}`,
                    name: `Community ${i + 1}`,
                    description: `This is a community for people interested in ${categories[i % categories.length].toLowerCase()}.`,
                    requested_by: {
                        id: `user-${i + 10}`,
                        name: `User ${i + 10}`,
                        username: `user${i + 10}`,
                        profile_image_url: `https://i.pravatar.cc/150?u=user${i + 10}`
                    },
                    created_at: new Date(2024, 4, Math.floor(Math.random() * 30) + 1).toISOString(),
                    status: status[statusIdx],
                    category: categories[i % categories.length],
                    banner_image_url: i % 3 === 0 ? `https://picsum.photos/id/${i + 100}/800/200` : undefined,
                    member_count_goal: Math.floor(Math.random() * 9000) + 1000,
                    reason: `I want to create a community for ${categories[i % categories.length].toLowerCase()} enthusiasts to discuss and share content.`
                };
            });
            
            communityRequests.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());
        } catch (error) {
            console.error('Error loading community requests:', error);
            toastStore.show("Error", "Failed to load community requests", "error");
        } finally {
            isLoading = false;
        }
    }
    
    function viewRequestDetails(request: CommunityRequest) {
        selectedRequest = request;
        rejectionReason = "";
        showDetailModal = true;
    }
    
    function closeDetailModal() {
        showDetailModal = false;
        selectedRequest = null;
    }
    
    async function approveRequest() {
        if (!selectedRequest) return;
        isProcessing = true;
        
        try {
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            communityRequests = communityRequests.map(req => {
                if (req.id === selectedRequest!.id) {
                    return { ...req, status: 'approved' };
                }
                return req;
            });
            
            console.log(`Email would be sent to ${selectedRequest.requested_by.username} informing them their community request was approved`);
            
            toastStore.show("Success", "Community request approved", "success");
            closeDetailModal();
        } catch (error) {
            console.error('Error approving request:', error);
            toastStore.show("Error", "Failed to approve community request", "error");
        } finally {
            isProcessing = false;
        }
    }
    
    async function rejectRequest() {
        if (!selectedRequest || !rejectionReason.trim()) {
            toastStore.show("Error", "Please provide a reason for rejection", "error");
            return;
        }
        
        isProcessing = true;
        
        try {
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            communityRequests = communityRequests.map(req => {
                if (req.id === selectedRequest!.id) {
                    return { ...req, status: 'rejected' };
                }
                return req;
            });
            
            console.log(`Email would be sent to ${selectedRequest.requested_by.username} informing them their community request was rejected with reason: ${rejectionReason}`);
            
            toastStore.show("Success", "Community request rejected", "success");
            closeDetailModal();
        } catch (error) {
            console.error('Error rejecting request:', error);
            toastStore.show("Error", "Failed to reject community request", "error");
        } finally {
            isProcessing = false;
        }
    }
    
    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleDateString('en-US', {
            year: 'numeric',
            month: 'short',
            day: 'numeric'
        });
    }
</script>

<div class="community-requests">
    <h2>Community Requests</h2>
    <p class="description">Review and manage requests for new community creation.</p>
    
    <div class="stats-bar">
        <div class="stats-item">
            <span class="stats-count">{pendingCount}</span>
            <span class="stats-label">Pending Requests</span>
        </div>
    </div>
    
    <div class="filter-bar">
        <div class="filter-group">
            <label for="status-filter">Filter by status:</label>
            <select id="status-filter" bind:value={statusFilter}>
                <option value="all">All Requests</option>
                <option value="pending">Pending</option>
                <option value="approved">Approved</option>
                <option value="rejected">Rejected</option>
            </select>
        </div>
    </div>
    
    {#if isLoading}
        <div class="loading">
            <div class="loading-spinner"></div>
            <p>Loading community requests...</p>
        </div>
    {:else if filteredRequests.length === 0}
        <div class="empty-state">
            <p>No community requests found.</p>
        </div>
    {:else}
        <div class="requests-list">
            <table>
                <thead>
                    <tr>
                        <th>Community</th>
                        <th>Requested By</th>
                        <th>Category</th>
                        <th>Date</th>
                        <th>Status</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {#each filteredRequests as request}
                        <tr class={request.status}>
                            <td class="community-cell">
                                <div class="community-name">{request.name}</div>
                                <div class="community-description">{request.description.substring(0, 60)}...</div>
                            </td>
                            <td>
                                <div class="user-info">
                                    <img src={request.requested_by.profile_image_url} alt={request.requested_by.name} class="user-avatar" />
                                    <span>@{request.requested_by.username}</span>
                                </div>
                            </td>
                            <td>{request.category}</td>
                            <td>{formatDate(request.created_at)}</td>
                            <td>
                                <span class={`status-badge ${request.status}`}>
                                    {request.status.charAt(0).toUpperCase() + request.status.slice(1)}
                                </span>
                            </td>
                            <td>
                                <button 
                                    class="view-button" 
                                    on:click={() => viewRequestDetails(request)}
                                >
                                    View Details
                                </button>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>
    {/if}
    
    {#if showDetailModal && selectedRequest}
        <div class="modal-overlay">
            <div class="modal detail-modal">
                <div class="modal-header">
                    <h3>Community Request Details</h3>
                    <button class="close-button" on:click={closeDetailModal}>×</button>
                </div>
                <div class="modal-content">
                    {#if selectedRequest.banner_image_url}
                        <div class="banner-image">
                            <img src={selectedRequest.banner_image_url} alt={`${selectedRequest.name} banner`} />
                        </div>
                    {/if}
                    
                    <div class={`status-indicator ${selectedRequest.status}`}>
                        {selectedRequest.status.charAt(0).toUpperCase() + selectedRequest.status.slice(1)}
                    </div>
                    
                    <h4 class="request-title">{selectedRequest.name}</h4>
                    
                    <div class="detail-item">
                        <strong>Category:</strong> {selectedRequest.category}
                    </div>
                    
                    <div class="detail-item">
                        <strong>Requested By:</strong>
                        <div class="user-info">
                            <img src={selectedRequest.requested_by.profile_image_url} alt={selectedRequest.requested_by.name} class="user-avatar" />
                            <span>{selectedRequest.requested_by.name} (@{selectedRequest.requested_by.username})</span>
                        </div>
                    </div>
                    
                    <div class="detail-item">
                        <strong>Date Requested:</strong> {formatDate(selectedRequest.created_at)}
                    </div>
                    
                    <div class="detail-item">
                        <strong>Member Goal:</strong> {selectedRequest.member_count_goal.toLocaleString()} members
                    </div>
                    
                    <div class="detail-item">
                        <strong>Description:</strong>
                        <p class="description-text">{selectedRequest.description}</p>
                    </div>
                    
                    <div class="detail-item">
                        <strong>Reason for Creation:</strong>
                        <p class="reason-text">{selectedRequest.reason}</p>
                    </div>
                    
                    {#if selectedRequest.status === 'pending'}
                        <div class="action-section">
                            <h4>Take Action</h4>
                            
                            <div class="rejection-reason" class:hidden={selectedRequest.status !== 'pending'}>
                                <label for="rejection-reason">Reason for rejection (required if rejecting):</label>
                                <textarea 
                                    id="rejection-reason" 
                                    rows="3" 
                                    bind:value={rejectionReason} 
                                    placeholder="Provide a reason for rejecting this community request..."
                                ></textarea>
                            </div>
                            
                            <div class="modal-actions">
                                <button class="cancel-button" on:click={closeDetailModal}>Cancel</button>
                                <button 
                                    class="reject-button" 
                                    on:click={rejectRequest}
                                    disabled={isProcessing || !rejectionReason.trim()}
                                >
                                    {isProcessing ? 'Processing...' : 'Reject Request'}
                                </button>
                                <button 
                                    class="approve-button" 
                                    on:click={approveRequest}
                                    disabled={isProcessing}
                                >
                                    {isProcessing ? 'Processing...' : 'Approve Request'}
                                </button>
                            </div>
                        </div>
                    {/if}
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .community-requests {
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
    
    .stats-bar {
        display: flex;
        gap: 16px;
        margin-bottom: 24px;
    }
    
    .stats-item {
        background-color: var(--hover-overlay-color);
        border-radius: 8px;
        padding: 16px;
        display: flex;
        flex-direction: column;
        min-width: 150px;
    }
    
    .stats-count {
        font-size: 24px;
        font-weight: 700;
    }
    
    .stats-label {
        font-size: 14px;
        color: var(--secondary-text-color);
    }
    
    .filter-bar {
        display: flex;
        margin-bottom: 16px;
    }
    
    .filter-group {
        display: flex;
        align-items: center;
        gap: 8px;
    }
    
    .filter-group label {
        font-size: 14px;
        color: var(--secondary-text-color);
    }
    
    .filter-group select {
        padding: 8px 12px;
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
    
    .requests-list {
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
        vertical-align: middle;
    }
    
    tr:hover {
        background-color: var(--hover-overlay-color);
    }
    
    tr.pending {
        background-color: rgba(29, 155, 240, 0.05);
    }
    
    tr.approved {
        background-color: rgba(0, 186, 124, 0.05);
    }
    
    tr.rejected {
        background-color: rgba(244, 33, 46, 0.05);
    }
    
    .community-cell {
        min-width: 200px;
    }
    
    .community-name {
        font-weight: 600;
        margin-bottom: 4px;
    }
    
    .community-description {
        font-size: 12px;
        color: var(--secondary-text-color);
    }
    
    .user-info {
        display: flex;
        align-items: center;
        gap: 8px;
    }
    
    .user-avatar {
        width: 24px;
        height: 24px;
        border-radius: 50%;
    }
    
    .status-badge {
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: 600;
    }
    
    .status-badge.pending {
        background-color: rgba(29, 155, 240, 0.1);
        color: rgb(29, 155, 240);
    }
    
    .status-badge.approved {
        background-color: rgba(0, 186, 124, 0.1);
        color: rgb(0, 186, 124);
    }
    
    .status-badge.rejected {
        background-color: rgba(244, 33, 46, 0.1);
        color: rgb(244, 33, 46);
    }
    
    .view-button {
        padding: 4px 12px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        color: var(--text-color);
        cursor: pointer;
        transition: all 0.2s;
    }
    
    .view-button:hover {
        background-color: var(--hover-overlay-color);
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
        max-width: 600px;
        max-height: 90vh;
        overflow-y: auto;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    }
    
    .detail-modal {
        max-width: 700px;
    }
    
    .modal-header {
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
        display: flex;
        justify-content: space-between;
        align-items: center;
        position: sticky;
        top: 0;
        background-color: var(--bg-color);
        z-index: 1;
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
        position: relative;
    }
    
    .banner-image {
        margin: -16px -16px 16px -16px;
        height: 140px;
        overflow: hidden;
    }
    
    .banner-image img {
        width: 100%;
        height: 100%;
        object-fit: cover;
    }
    
    .status-indicator {
        position: absolute;
        top: 16px;
        right: 16px;
        padding: 4px 12px;
        border-radius: 4px;
        font-size: 14px;
        font-weight: 600;
    }
    
    .status-indicator.pending {
        background-color: rgba(29, 155, 240, 0.1);
        color: rgb(29, 155, 240);
    }
    
    .status-indicator.approved {
        background-color: rgba(0, 186, 124, 0.1);
        color: rgb(0, 186, 124);
    }
    
    .status-indicator.rejected {
        background-color: rgba(244, 33, 46, 0.1);
        color: rgb(244, 33, 46);
    }
    
    .request-title {
        font-size: 22px;
        font-weight: 700;
        margin: 16px 0;
    }
    
    .detail-item {
        margin-bottom: 16px;
    }
    
    .description-text, .reason-text {
        margin-top: 8px;
        line-height: 1.5;
        white-space: pre-line;
        background-color: var(--hover-overlay-color);
        padding: 12px;
        border-radius: 4px;
    }
    
    .action-section {
        margin-top: 24px;
        padding-top: 16px;
        border-top: 1px solid var(--border-color);
    }
    
    .action-section h4 {
        font-size: 18px;
        margin-bottom: 16px;
    }
    
    .rejection-reason {
        margin-bottom: 16px;
    }
    
    .rejection-reason.hidden {
        display: none;
    }
    
    .rejection-reason label {
        display: block;
        margin-bottom: 8px;
        font-weight: 600;
    }
    
    .rejection-reason textarea {
        width: 100%;
        padding: 10px;
        border-radius: 4px;
        border: 1px solid var(--border-color);
        background-color: var(--bg-color);
        color: var(--text-color);
        resize: vertical;
    }
    
    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 12px;
    }
    
    .cancel-button {
        padding: 10px 16px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        color: var(--text-color);
        cursor: pointer;
    }
    
    .reject-button {
        padding: 10px 16px;
        background-color: rgb(244, 33, 46);
        color: white;
        border: none;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
    }
    
    .reject-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }
    
    .approve-button {
        padding: 10px 16px;
        background-color: rgb(0, 186, 124);
        color: white;
        border: none;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
    }
    
    .approve-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }
    
    @media (max-width: 768px) {
        .stats-bar {
            flex-direction: column;
        }
        
        th, td {
            padding: 8px;
            font-size: 14px;
        }
        
        .request-title {
            font-size: 20px;
        }
    }
</style>