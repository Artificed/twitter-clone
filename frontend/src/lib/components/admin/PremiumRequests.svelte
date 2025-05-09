<script lang="ts">
    import { onMount } from "svelte";
    import { toastStore } from "$lib/stores/toastStore";
    import userService from "$lib/api/services/user-service";
    
    interface PremiumRequest {
        id: string;
        user_id: string;
        identity_card_number: number;
        reason: string;
        face_image_url: string;
        status: string;
        approve_at?: string;
        created_at: string;
        updated_at: string;
    }
    
    let isLoading = $state(true);
    let premiumRequests = $state<PremiumRequest[]>([]);
    let showDetailModal = $state(false);
    let selectedRequest = $state<PremiumRequest | null>(null);
    let rejectionReason = $state("");
    let isProcessing = $state(false);
    let pendingCount = $derived(
        premiumRequests.filter(req => req.status === 'pending').length
    );
    
    let statusFilter = $state<'all' | 'pending' | 'approved' | 'rejected'>('all');
    
    let filteredRequests = $derived(
        statusFilter === 'all' 
            ? premiumRequests 
            : premiumRequests.filter(req => req.status.toLowerCase() === statusFilter)
    );
    
    onMount(async () => {
        await loadPremiumRequests();
    });
    
    async function loadPremiumRequests() {
        isLoading = true;
        try {
            const response = await userService.getAllPremiumRequests();
            
            if (response.payload) {
                premiumRequests = response.payload.premium_requests;
                premiumRequests.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());
            } else {
                toastStore.show("Error", "Failed to load premium requests", "error");
            }
        } catch (error) {
            console.error('Error loading premium requests:', error);
            toastStore.show("Error", "Failed to load premium requests", "error");
        } finally {
            isLoading = false;
        }
    }
    
    function viewRequestDetails(request: PremiumRequest) {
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
            const response = await userService.approvePremiumRequest({
                request_id: selectedRequest.id
            });
            
            if (response.payload) {
                // Update the request in the local state
                premiumRequests = premiumRequests.map(req => {
                    if (req.id === selectedRequest!.id) {
                        return response.payload.premium_request;
                    }
                    return req;
                });
                
                toastStore.show("Success", "Premium request approved", "success");
                closeDetailModal();
                await loadPremiumRequests(); // Reload to get latest status
            } else {
                toastStore.show("Error", "Failed to approve premium request", "error");
            }
        } catch (error) {
            console.error('Error approving request:', error);
            toastStore.show("Error", "Failed to approve premium request", "error");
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
            const response = await userService.rejectPremiumRequest({
                request_id: selectedRequest.id
            });
            
            if (response.payload) {
                premiumRequests = premiumRequests.map(req => {
                    if (req.id === selectedRequest!.id) {
                        return response.payload.premium_request;
                    }
                    return req;
                });
                
                toastStore.show("Success", "Premium request rejected", "success");
                closeDetailModal();
                await loadPremiumRequests(); 
            } else {
                toastStore.show("Error", "Failed to reject premium request", "error");
            }
        } catch (error) {
            console.error('Error rejecting request:', error);
            toastStore.show("Error", "Failed to reject premium request", "error");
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

<div class="premium-requests">
    <h2>Premium Membership Requests</h2>
    <p class="description">Review and manage requests for premium membership.</p>
    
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
            <p>Loading premium requests...</p>
        </div>
    {:else if filteredRequests.length === 0}
        <div class="empty-state">
            <p>No premium requests found.</p>
        </div>
    {:else}
        <div class="requests-list">
            <table>
                <thead>
                    <tr>
                        <th>User ID</th>
                        <th>ID Card Number</th>
                        <th>Request Date</th>
                        <th>Status</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {#each filteredRequests as request}
                        <tr class={request.status.toLowerCase()}>
                            <td>{request.user_id}</td>
                            <td>{request.identity_card_number}</td>
                            <td>{formatDate(request.created_at)}</td>
                            <td>
                                <span class={`status-badge ${request.status.toLowerCase()}`}>
                                    {request.status.charAt(0).toUpperCase() + request.status.slice(1).toLowerCase()}
                                </span>
                            </td>
                            <td>
                                <button 
                                    class="view-button" 
                                    onclick={() => viewRequestDetails(request)}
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
                    <h3>Premium Request Details</h3>
                    <button class="close-button" onclick={closeDetailModal}>×</button>
                </div>
                <div class="modal-content">
                    <div class={`status-indicator ${selectedRequest.status.toLowerCase()}`}>
                        {selectedRequest.status.charAt(0).toUpperCase() + selectedRequest.status.slice(1).toLowerCase()}
                    </div>
                    
                    <div class="detail-section">
                        <h4>User Information</h4>
                        
                        <div class="detail-item">
                            <strong>User ID:</strong> {selectedRequest.user_id}
                        </div>
                        
                        <div class="detail-item">
                            <strong>ID Card Number:</strong> {selectedRequest.identity_card_number}
                        </div>
                    </div>
                    
                    <div class="detail-section">
                        <h4>Request Details</h4>
                        
                        <div class="detail-item">
                            <strong>Request Date:</strong> {formatDate(selectedRequest.created_at)}
                        </div>
                        
                        <div class="detail-item">
                            <strong>Reason:</strong> {selectedRequest.reason}
                        </div>
                        
                        {#if selectedRequest.approve_at}
                        <div class="detail-item">
                            <strong>Approved Date:</strong> {formatDate(selectedRequest.approve_at)}
                        </div>
                        {/if}
                    </div>
                    
                    <div class="detail-section">
                        <h4>Verification Image</h4>
                        
                        <div class="face-image">
                            <img src={selectedRequest.face_image_url} alt="Face verification image" />
                        </div>
                    </div>
                    
                    {#if selectedRequest.status.toLowerCase() === 'pending'}
                        <div class="action-section">
                            <h4>Take Action</h4>
                            
                            <div class="rejection-reason">
                                <label for="rejection-reason">Reason for rejection (required if rejecting):</label>
                                <textarea 
                                    id="rejection-reason" 
                                    rows="3" 
                                    bind:value={rejectionReason} 
                                    placeholder="Provide a reason for rejecting this premium request..."
                                ></textarea>
                            </div>
                            
                            <div class="modal-actions">
                                <button class="cancel-button" onclick={closeDetailModal}>Cancel</button>
                                <button 
                                    class="reject-button" 
                                    onclick={rejectRequest}
                                    disabled={isProcessing || !rejectionReason.trim()}
                                >
                                    {isProcessing ? 'Processing...' : 'Reject Request'}
                                </button>
                                <button 
                                    class="approve-button" 
                                    onclick={approveRequest}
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
    .premium-requests {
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
    
    .user-info {
        display: flex;
        align-items: center;
        gap: 8px;
    }
    
    .user-avatar {
        width: 36px;
        height: 36px;
        border-radius: 50%;
    }
    
    .user-details {
        display: flex;
        flex-direction: column;
    }
    
    .user-name {
        font-weight: 600;
    }
    
    .user-handle {
        font-size: 12px;
        color: var(--secondary-text-color);
    }
    
    .plan-info {
        display: flex;
        flex-direction: column;
    }
    
    .plan-type {
        font-weight: 600;
    }
    
    .plan-price {
        font-size: 12px;
        color: var(--secondary-text-color);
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
        max-width: 600px;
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
    
    .user-profile {
        display: flex;
        align-items: center;
        gap: 16px;
        margin-bottom: 24px;
        padding-bottom: 16px;
        border-bottom: 1px solid var(--border-color);
    }
    
    .profile-image {
        width: 64px;
        height: 64px;
        border-radius: 50%;
    }
    
    .user-details h4 {
        margin: 0 0 4px 0;
        font-size: 18px;
    }
    
    .user-details p {
        margin: 0;
        color: var(--secondary-text-color);
    }
    
    .user-email {
        margin-top: 4px !important;
        font-size: 14px;
    }
    
    .detail-section {
        margin-bottom: 24px;
        padding-bottom: 16px;
        border-bottom: 1px solid var(--border-color);
    }
    
    .detail-section h4 {
        margin: 0 0 12px 0;
        font-size: 16px;
    }
    
    .detail-item {
        display: flex;
        margin-bottom: 8px;
        font-size: 14px;
    }
    
    .detail-item strong {
        width: 150px;
        font-weight: 600;
    }
    
    .face-image {
        margin-top: 10px;
        text-align: center;
    }
    
    .face-image img {
        max-width: 100%;
        max-height: 300px;
        border-radius: 8px;
        border: 1px solid var(--border-color);
    }
    
    .action-section {
        margin-top: 24px;
    }
    
    .action-section h4 {
        margin: 0 0 16px 0;
        font-size: 16px;
    }
    
    .rejection-reason {
        margin-bottom: 16px;
    }
    
    .rejection-reason label {
        display: block;
        margin-bottom: 8px;
        font-weight: 600;
        font-size: 14px;
    }
    
    .rejection-reason textarea {
        width: 100%;
        padding: 10px;
        border-radius: 4px;
        border: 1px solid var(--border-color);
        background-color: var(--bg-color);
        color: var(--text-color);
        resize: vertical;
        font-size: 14px;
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
        .user-profile {
            flex-direction: column;
            align-items: flex-start;
            gap: 12px;
        }
        
        .detail-item {
            flex-direction: column;
        }
        
        .detail-item strong {
            width: 100%;
            margin-bottom: 4px;
        }
    }
</style>