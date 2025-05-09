<script lang="ts">
    import { onMount } from "svelte";
    import { toastStore } from "$lib/stores/toastStore";
    
    // Types
    interface PremiumRequest {
        id: string;
        user: {
            id: string;
            name: string;
            username: string;
            profile_image_url: string;
            email: string;
        };
        request_date: string;
        status: 'pending' | 'approved' | 'rejected';
        payment_method: string;
        payment_details: string;
        subscription_plan: 'monthly' | 'annual';
        subscription_price: number;
    }
    
    // State
    let isLoading = $state(true);
    let premiumRequests = $state<PremiumRequest[]>([]);
    let showDetailModal = $state(false);
    let selectedRequest = $state<PremiumRequest | null>(null);
    let rejectionReason = $state("");
    let isProcessing = $state(false);
    let pendingCount = $derived(
        premiumRequests.filter(req => req.status === 'pending').length
    );
    
    // Filter state
    let statusFilter = $state<'all' | 'pending' | 'approved' | 'rejected'>('all');
    
    // Filtered requests
    let filteredRequests = $derived(
        statusFilter === 'all' 
            ? premiumRequests 
            : premiumRequests.filter(req => req.status === statusFilter)
    );
    
    onMount(async () => {
        await loadPremiumRequests();
    });
    
    async function loadPremiumRequests() {
        isLoading = true;
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            // Mock data
            const paymentMethods = ['Credit Card', 'PayPal', 'Bank Transfer', 'Cryptocurrency'];
            const subscriptionPlanOptions: ('monthly' | 'annual')[] = ['monthly', 'annual']; // Corrected definition
            
            premiumRequests = Array.from({ length: 20 }, (_, i) => {
                const status: ('pending' | 'approved' | 'rejected')[] = ['pending', 'approved', 'rejected'];
                // More pending than others for demo purposes
                const statusIdx = i < 10 ? 0 : i < 15 ? 1 : 2;
                const planTypeIdx = i % 2;
                const planType = subscriptionPlanOptions[planTypeIdx]; // Corrected usage
                
                return {
                    id: `pr-${i + 1}`,
                    user: {
                        id: `user-${i + 20}`,
                        name: `User ${i + 20}`,
                        username: `user${i + 20}`,
                        profile_image_url: `https://i.pravatar.cc/150?u=user${i + 20}`,
                        email: `user${i + 20}@example.com`
                    },
                    request_date: new Date(2024, 4, Math.floor(Math.random() * 30) + 1).toISOString(),
                    status: status[statusIdx],
                    payment_method: paymentMethods[i % paymentMethods.length],
                    payment_details: `**** **** **** ${1000 + i}`,
                    subscription_plan: planType,
                    subscription_price: planType === 'monthly' ? 9.99 : 99.99
                };
            });
            
            // Sort by request_date (newest first)
            premiumRequests.sort((a, b) => new Date(b.request_date).getTime() - new Date(a.request_date).getTime());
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
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            // Update the request status locally
            premiumRequests = premiumRequests.map(req => {
                if (req.id === selectedRequest!.id) {
                    return { ...req, status: 'approved' };
                }
                return req;
            });
            
            // Mock email notification
            console.log(`Email would be sent to ${selectedRequest.user.email} informing them their premium request was approved`);
            
            toastStore.show("Success", "Premium request approved", "success");
            closeDetailModal();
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
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            // Update the request status locally
            premiumRequests = premiumRequests.map(req => {
                if (req.id === selectedRequest!.id) {
                    return { ...req, status: 'rejected' };
                }
                return req;
            });
            
            // Mock email notification
            console.log(`Email would be sent to ${selectedRequest.user.email} informing them their premium request was rejected with reason: ${rejectionReason}`);
            
            toastStore.show("Success", "Premium request rejected", "success");
            closeDetailModal();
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
    
    function formatCurrency(amount: number): string {
        return new Intl.NumberFormat('en-US', {
            style: 'currency',
            currency: 'USD'
        }).format(amount);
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
                        <th>User</th>
                        <th>Date</th>
                        <th>Plan</th>
                        <th>Payment Method</th>
                        <th>Status</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {#each filteredRequests as request}
                        <tr class={request.status}>
                            <td>
                                <div class="user-info">
                                    <img src={request.user.profile_image_url} alt={request.user.name} class="user-avatar" />
                                    <div class="user-details">
                                        <div class="user-name">{request.user.name}</div>
                                        <div class="user-handle">@{request.user.username}</div>
                                    </div>
                                </div>
                            </td>
                            <td>{formatDate(request.request_date)}</td>
                            <td>
                                <div class="plan-info">
                                    <div class="plan-type">{request.subscription_plan.charAt(0).toUpperCase() + request.subscription_plan.slice(1)}</div>
                                    <div class="plan-price">{formatCurrency(request.subscription_price)}</div>
                                </div>
                            </td>
                            <td>{request.payment_method}</td>
                            <td>
                                <span class={`status-badge ${request.status}`}>
                                    {request.status.charAt(0).toUpperCase() + request.status.slice(1)}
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
                    <div class={`status-indicator ${selectedRequest.status}`}>
                        {selectedRequest.status.charAt(0).toUpperCase() + selectedRequest.status.slice(1)}
                    </div>
                    
                    <div class="user-profile">
                        <img src={selectedRequest.user.profile_image_url} alt={selectedRequest.user.name} class="profile-image" />
                        <div class="user-details">
                            <h4>{selectedRequest.user.name}</h4>
                            <p>@{selectedRequest.user.username}</p>
                            <p class="user-email">{selectedRequest.user.email}</p>
                        </div>
                    </div>
                    
                    <div class="detail-section">
                        <h4>Subscription Details</h4>
                        
                        <div class="detail-item">
                            <strong>Plan:</strong> {selectedRequest.subscription_plan.charAt(0).toUpperCase() + selectedRequest.subscription_plan.slice(1)}
                        </div>
                        
                        <div class="detail-item">
                            <strong>Price:</strong> {formatCurrency(selectedRequest.subscription_price)} 
                            {selectedRequest.subscription_plan === 'monthly' ? 'per month' : 'per year'}
                        </div>
                        
                        <div class="detail-item">
                            <strong>Request Date:</strong> {formatDate(selectedRequest.request_date)}
                        </div>
                    </div>
                    
                    <div class="detail-section">
                        <h4>Payment Information</h4>
                        
                        <div class="detail-item">
                            <strong>Payment Method:</strong> {selectedRequest.payment_method}
                        </div>
                        
                        <div class="detail-item">
                            <strong>Payment Details:</strong> {selectedRequest.payment_details}
                        </div>
                    </div>
                    
                    {#if selectedRequest.status === 'pending'}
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