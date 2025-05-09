<script lang="ts">
    import { onMount } from "svelte";
    import { toastStore } from "$lib/stores/toastStore";
    
    // Types
    interface Report {
        id: string;
        type: 'thread' | 'comment' | 'user' | 'community';
        content_id: string;
        content_preview: string;
        reported_by: {
            id: string;
            name: string;
            username: string;
            profile_image_url: string;
        };
        reason: string;
        additional_info?: string;
        created_at: string;
        status: 'pending' | 'reviewed' | 'actioned' | 'dismissed';
        reported_user?: {
            id: string;
            name: string;
            username: string;
            profile_image_url: string;
        };
    }
    
    // State
    let isLoading = $state(true);
    let reports = $state<Report[]>([]);
    let showDetailModal = $state(false);
    let selectedReport = $state<Report | null>(null);
    let actionNotes = $state("");
    let isProcessing = $state(false);
    
    // Filter state
    let statusFilter = $state<'all' | 'pending' | 'reviewed' | 'actioned' | 'dismissed'>('all');
    let typeFilter = $state<'all' | 'thread' | 'comment' | 'user' | 'community'>('all');
    
    // Derived state
    let pendingCount = $derived(
        reports.filter(report => report.status === 'pending').length
    );
    
    let filteredReports = $derived(
        reports.filter(report => {
            const matchesStatus = statusFilter === 'all' || report.status === statusFilter;
            const matchesType = typeFilter === 'all' || report.type === typeFilter;
            return matchesStatus && matchesType;
        })
    );
    
    onMount(async () => {
        await loadReports();
    });
    
    async function loadReports() {
        isLoading = true;
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            // Mock data
            reports = Array.from({ length: 20 }, (_, i) => {
                const types: ('thread' | 'comment' | 'user' | 'community')[] = 
                    ['thread', 'comment', 'user', 'community'];
                const statuses: ('pending' | 'reviewed' | 'actioned' | 'dismissed')[] = 
                    ['pending', 'reviewed', 'actioned', 'dismissed'];
                
                // More pending than others for demo purposes
                const typeIndex = i % 4;
                const statusIndex = i < 12 ? 0 : i % 3 + 1;
                
                // Generate appropriate content preview based on type
                let contentPreview = '';
                switch(types[typeIndex]) {
                    case 'thread':
                        contentPreview = `This is a preview of reported thread #${i + 1} content...`;
                        break;
                    case 'comment':
                        contentPreview = `This is an inappropriate comment that was reported: Comment #${i + 1}`;
                        break;
                    case 'user':
                        contentPreview = `User behavior: Repeatedly posting inappropriate content`;
                        break;
                    case 'community':
                        contentPreview = `Community "${i % 5 === 0 ? 'Gaming' : i % 3 === 0 ? 'Politics' : 'Technology'}" has rules that violate platform guidelines`;
                        break;
                }
                
                return {
                    id: `report-${i + 1}`,
                    type: types[typeIndex],
                    content_id: `content-${i + 1}`,
                    content_preview: contentPreview,
                    reported_by: {
                        id: `user-${i * 3 + 5}`,
                        name: `User ${i * 3 + 5}`,
                        username: `user${i * 3 + 5}`,
                        profile_image_url: `https://i.pravatar.cc/150?u=user${i * 3 + 5}`
                    },
                    reason: getReportReason(types[typeIndex]),
                    additional_info: i % 3 === 0 ? 'They have been doing this repeatedly and ignoring warnings.' : undefined,
                    created_at: new Date(2024, 4, Math.floor(Math.random() * 30) + 1).toISOString(),
                    status: statuses[statusIndex],
                    reported_user: types[typeIndex] !== 'community' ? {
                        id: `user-${i * 2 + 10}`,
                        name: `User ${i * 2 + 10}`,
                        username: `user${i * 2 + 10}`,
                        profile_image_url: `https://i.pravatar.cc/150?u=user${i * 2 + 10}`
                    } : undefined
                };
            });
            
            // Sort by created_at (newest first) and status (pending first)
            reports.sort((a, b) => {
                if (a.status === 'pending' && b.status !== 'pending') return -1;
                if (a.status !== 'pending' && b.status === 'pending') return 1;
                return new Date(b.created_at).getTime() - new Date(a.created_at).getTime();
            });
            
        } catch (error) {
            console.error('Error loading reports:', error);
            toastStore.show("Error", "Failed to load reports", "error");
        } finally {
            isLoading = false;
        }
    }
    
    function getReportReason(type: 'thread' | 'comment' | 'user' | 'community'): string {
        const reasons = {
            thread: [
                'Contains hate speech',
                'Spreads misinformation',
                'Promotes violence',
                'Sexually explicit content',
                'Spam content'
            ],
            comment: [
                'Harassing language',
                'Threatening content',
                'Inappropriate language',
                'Off-topic spam',
                'Personal attack'
            ],
            user: [
                'Repeatedly posting harmful content',
                'Threatening other users',
                'Impersonating others',
                'Spamming the platform',
                'Ban evasion'
            ],
            community: [
                'Violates platform guidelines',
                'Promotes harmful activities',
                'Inappropriate community rules',
                'Misleading information',
                'Duplicate community'
            ]
        };
        
        const reasonList = reasons[type];
        return reasonList[Math.floor(Math.random() * reasonList.length)];
    }
    
    function viewReportDetails(report: Report) {
        selectedReport = report;
        actionNotes = "";
        showDetailModal = true;
    }
    
    function closeDetailModal() {
        showDetailModal = false;
        selectedReport = null;
    }
    
    async function markAsReviewed() {
        if (!selectedReport) return;
        isProcessing = true;
        
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 800));
            
            // Update the report status locally
            reports = reports.map(report => {
                if (report.id === selectedReport!.id) {
                    return { ...report, status: 'reviewed' };
                }
                return report;
            });
            
            toastStore.show("Success", "Report marked as reviewed", "success");
            closeDetailModal();
        } catch (error) {
            console.error('Error updating report:', error);
            toastStore.show("Error", "Failed to update report status", "error");
        } finally {
            isProcessing = false;
        }
    }
    
    async function takeAction() {
        if (!selectedReport || !actionNotes.trim()) {
            toastStore.show("Error", "Please provide action notes", "error");
            return;
        }
        
        isProcessing = true;
        
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            // Update the report status locally
            reports = reports.map(report => {
                if (report.id === selectedReport!.id) {
                    return { ...report, status: 'actioned' };
                }
                return report;
            });
            
            // Log action that would be taken based on report type
            console.log(`Action taken on ${selectedReport.type} report: ${actionNotes}`);
            
            // Would also notify reported user here in a real implementation
            if (selectedReport.reported_user) {
                console.log(`Notification would be sent to user ${selectedReport.reported_user.username}`);
            }
            
            toastStore.show("Success", "Action taken on report", "success");
            closeDetailModal();
        } catch (error) {
            console.error('Error taking action:', error);
            toastStore.show("Error", "Failed to take action on report", "error");
        } finally {
            isProcessing = false;
        }
    }
    
    async function dismissReport() {
        if (!selectedReport) return;
        isProcessing = true;
        
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 800));
            
            // Update the report status locally
            reports = reports.map(report => {
                if (report.id === selectedReport!.id) {
                    return { ...report, status: 'dismissed' };
                }
                return report;
            });
            
            toastStore.show("Success", "Report dismissed", "success");
            closeDetailModal();
        } catch (error) {
            console.error('Error dismissing report:', error);
            toastStore.show("Error", "Failed to dismiss report", "error");
        } finally {
            isProcessing = false;
        }
    }
    
    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleDateString('en-US', {
            year: 'numeric',
            month: 'short',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit'
        });
    }
    
    function getReportTypeLabel(type: 'thread' | 'comment' | 'user' | 'community'): string {
        const labels = {
            thread: 'Thread',
            comment: 'Comment',
            user: 'User',
            community: 'Community'
        };
        return labels[type];
    }
    
    function getStatusClass(status: 'pending' | 'reviewed' | 'actioned' | 'dismissed'): string {
        return status;
    }
</script>

<div class="reports-management">
    <h2>Reports Management</h2>
    <p class="description">Review and manage reported content from users.</p>
    
    <div class="stats-bar">
        <div class="stats-item pending">
            <span class="stats-count">{pendingCount}</span>
            <span class="stats-label">Pending Reports</span>
        </div>
    </div>
    
    <div class="filter-bar">
        <div class="filter-group">
            <label for="status-filter">Status:</label>
            <select id="status-filter" bind:value={statusFilter}>
                <option value="all">All Statuses</option>
                <option value="pending">Pending</option>
                <option value="reviewed">Reviewed</option>
                <option value="actioned">Actioned</option>
                <option value="dismissed">Dismissed</option>
            </select>
        </div>
        
        <div class="filter-group">
            <label for="type-filter">Type:</label>
            <select id="type-filter" bind:value={typeFilter}>
                <option value="all">All Types</option>
                <option value="thread">Threads</option>
                <option value="comment">Comments</option>
                <option value="user">Users</option>
                <option value="community">Communities</option>
            </select>
        </div>
    </div>
    
    {#if isLoading}
        <div class="loading">
            <div class="loading-spinner"></div>
            <p>Loading reports...</p>
        </div>
    {:else if filteredReports.length === 0}
        <div class="empty-state">
            <p>No reports found matching your filters.</p>
        </div>
    {:else}
        <div class="reports-list">
            <table>
                <thead>
                    <tr>
                        <th>Type</th>
                        <th>Content</th>
                        <th>Reason</th>
                        <th>Reported By</th>
                        <th>Date</th>
                        <th>Status</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {#each filteredReports as report}
                        <tr class={report.status}>
                            <td>
                                <span class={`type-badge ${report.type}`}>
                                    {getReportTypeLabel(report.type)}
                                </span>
                            </td>
                            <td class="content-cell">
                                <div class="content-preview">{report.content_preview.substring(0, 60)}{report.content_preview.length > 60 ? '...' : ''}</div>
                                {#if report.reported_user}
                                    <div class="reported-user">
                                        <img src={report.reported_user.profile_image_url} alt={report.reported_user.name} class="user-avatar" />
                                        <span>@{report.reported_user.username}</span>
                                    </div>
                                {/if}
                            </td>
                            <td class="reason-cell">{report.reason}</td>
                            <td>
                                <div class="user-info">
                                    <img src={report.reported_by.profile_image_url} alt={report.reported_by.name} class="user-avatar" />
                                    <span>@{report.reported_by.username}</span>
                                </div>
                            </td>
                            <td>{formatDate(report.created_at)}</td>
                            <td>
                                <span class={`status-badge ${getStatusClass(report.status)}`}>
                                    {report.status.charAt(0).toUpperCase() + report.status.slice(1)}
                                </span>
                            </td>
                            <td>
                                <button 
                                    class="view-button" 
                                    on:click={() => viewReportDetails(report)}
                                >
                                    View
                                </button>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>
    {/if}
    
    {#if showDetailModal && selectedReport}
        <div class="modal-overlay">
            <div class="modal detail-modal">
                <div class="modal-header">
                    <h3>Report Details</h3>
                    <button class="close-button" on:click={closeDetailModal}>×</button>
                </div>
                <div class="modal-content">
                    <div class="detail-header">
                        <div class="report-type">
                            <span class={`type-badge ${selectedReport.type}`}>
                                {getReportTypeLabel(selectedReport.type)}
                            </span>
                        </div>
                        
                        <div class="report-status">
                            <span class={`status-badge ${getStatusClass(selectedReport.status)}`}>
                                {selectedReport.status.charAt(0).toUpperCase() + selectedReport.status.slice(1)}
                            </span>
                        </div>
                    </div>
                    
                    <div class="detail-item">
                        <strong>Report ID:</strong> {selectedReport.id}
                    </div>
                    
                    <div class="detail-item">
                        <strong>Date Reported:</strong> {formatDate(selectedReport.created_at)}
                    </div>
                    
                    <div class="detail-item">
                        <strong>Reported By:</strong>
                        <div class="user-info">
                            <img src={selectedReport.reported_by.profile_image_url} alt={selectedReport.reported_by.name} class="user-avatar" />
                            <span>{selectedReport.reported_by.name} (@{selectedReport.reported_by.username})</span>
                        </div>
                    </div>
                    
                    {#if selectedReport.reported_user}
                        <div class="detail-item">
                            <strong>Reported User:</strong>
                            <div class="user-info">
                                <img src={selectedReport.reported_user.profile_image_url} alt={selectedReport.reported_user.name} class="user-avatar" />
                                <span>{selectedReport.reported_user.name} (@{selectedReport.reported_user.username})</span>
                            </div>
                        </div>
                    {/if}
                    
                    <div class="detail-item">
                        <strong>Reason for Report:</strong>
                        <div class="reason-text">{selectedReport.reason}</div>
                    </div>
                    
                    {#if selectedReport.additional_info}
                        <div class="detail-item">
                            <strong>Additional Information:</strong>
                            <div class="additional-info">{selectedReport.additional_info}</div>
                        </div>
                    {/if}
                    
                    <div class="detail-item">
                        <strong>Content:</strong>
                        <div class="content-box">
                            {selectedReport.content_preview}
                            
                            <div class="content-actions">
                                <button class="view-content-button">
                                    View Full Content
                                </button>
                            </div>
                        </div>
                    </div>
                    
                    {#if selectedReport.status === 'pending' || selectedReport.status === 'reviewed'}
                        <div class="action-section">
                            <h4>Take Action</h4>
                            
                            <div class="action-notes">
                                <label for="action-notes">Action Notes:</label>
                                <textarea 
                                    id="action-notes" 
                                    rows="3" 
                                    bind:value={actionNotes} 
                                    placeholder="Describe the action you're taking..."
                                ></textarea>
                            </div>
                            
                            <div class="modal-actions">
                                <button class="cancel-button" on:click={closeDetailModal}>Cancel</button>
                                <button 
                                    class="dismiss-button" 
                                    on:click={dismissReport}
                                    disabled={isProcessing}
                                >
                                    {isProcessing ? 'Processing...' : 'Dismiss Report'}
                                </button>
                                {#if selectedReport.status === 'pending'}
                                    <button 
                                        class="review-button" 
                                        on:click={markAsReviewed}
                                        disabled={isProcessing}
                                    >
                                        {isProcessing ? 'Processing...' : 'Mark as Reviewed'}
                                    </button>
                                {/if}
                                <button 
                                    class="action-button" 
                                    on:click={takeAction}
                                    disabled={isProcessing || !actionNotes.trim()}
                                >
                                    {isProcessing ? 'Processing...' : 'Take Action'}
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
    .reports-management {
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
    
    .stats-item.pending {
        background-color: rgba(244, 67, 54, 0.1);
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
        gap: 16px;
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
    
    .reports-list {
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
        background-color: rgba(244, 67, 54, 0.05);
    }
    
    .type-badge {
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: 600;
    }
    
    .type-badge.thread {
        background-color: rgba(33, 150, 243, 0.1);
        color: rgb(33, 150, 243);
    }
    
    .type-badge.comment {
        background-color: rgba(156, 39, 176, 0.1);
        color: rgb(156, 39, 176);
    }
    
    .type-badge.user {
        background-color: rgba(255, 152, 0, 0.1);
        color: rgb(255, 152, 0);
    }
    
    .type-badge.community {
        background-color: rgba(76, 175, 80, 0.1);
        color: rgb(76, 175, 80);
    }
    
    .content-cell {
        max-width: 250px;
    }
    
    .content-preview {
        margin-bottom: 4px;
        font-size: 14px;
    }
    
    .reported-user {
        display: flex;
        align-items: center;
        gap: 6px;
        font-size: 12px;
        color: var(--secondary-text-color);
    }
    
    .reason-cell {
        max-width: 200px;
        font-size: 14px;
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
        background-color: rgba(244, 67, 54, 0.1);
        color: rgb(244, 67, 54);
    }
    
    .status-badge.reviewed {
        background-color: rgba(255, 193, 7, 0.1);
        color: rgb(255, 193, 7);
    }
    
    .status-badge.actioned {
        background-color: rgba(76, 175, 80, 0.1);
        color: rgb(76, 175, 80);
    }
    
    .status-badge.dismissed {
        background-color: rgba(158, 158, 158, 0.1);
        color: rgb(158, 158, 158);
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
    }
    
    .detail-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 16px;
    }
    
    .detail-item {
        margin-bottom: 16px;
    }
    
    .reason-text, .additional-info {
        margin-top: 8px;
        padding: 12px;
        background-color: var(--hover-overlay-color);
        border-radius: 4px;
        font-size: 14px;
    }
    
    .content-box {
        margin-top: 8px;
        padding: 16px;
        background-color: var(--hover-overlay-color);
        border-radius: 4px;
        white-space: pre-wrap;
    }
    
    .content-actions {
        margin-top: 12px;
        display: flex;
        justify-content: flex-end;
    }
    
    .view-content-button {
        padding: 6px 12px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        font-size: 12px;
        cursor: pointer;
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
    
    .action-notes {
        margin-bottom: 16px;
    }
    
    .action-notes label {
        display: block;
        margin-bottom: 8px;
        font-weight: 600;
    }
    
    .action-notes textarea {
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
    
    .dismiss-button {
        padding: 10px 16px;
        background-color: rgb(158, 158, 158);
        color: white;
        border: none;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
    }
    
    .review-button {
        padding: 10px 16px;
        background-color: rgb(255, 193, 7);
        color: white;
        border: none;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
    }
    
    .action-button {
        padding: 10px 16px;
        background-color: rgb(76, 175, 80);
        color: white;
        border: none;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
    }
    
    .button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }
    
    @media (max-width: 768px) {
        .filter-bar {
            flex-direction: column;
            gap: 12px;
        }
        
        th, td {
            padding: 8px;
            font-size: 14px;
        }
    }
</style>