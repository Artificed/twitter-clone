<script lang="ts">
    import { onMount } from "svelte";
    import { toastStore } from "$lib/stores/toastStore";
    
    // Types
    interface NewsletterHistory {
        id: string;
        title: string;
        content: string;
        sent_at: string;
        recipient_count: number;
        open_count: number;
    }
    
    // State
    let isLoading = $state(true);
    let newsletters = $state<NewsletterHistory[]>([]);
    let showCreateModal = $state(false);
    let showPreviewModal = $state(false);
    let newsletterTitle = $state("");
    let newsletterContent = $state("");
    let selectedNewsletter = $state<NewsletterHistory | null>(null);
    let isSending = $state(false);
    let subscriberCount = $state(0);
    
    onMount(async () => {
        await Promise.all([
            loadNewsletterHistory(),
            getSubscriberCount()
        ]);
    });
    
    async function loadNewsletterHistory() {
        isLoading = true;
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            // Mock data
            newsletters = Array.from({ length: 5 }, (_, i) => ({
                id: `newsletter-${i + 1}`,
                title: `Newsletter #${i + 1}: ${getRandomTitle()}`,
                content: getRandomContent(),
                sent_at: new Date(2024, 4 - i, Math.floor(Math.random() * 28) + 1).toISOString(),
                recipient_count: Math.floor(Math.random() * 5000) + 1000,
                open_count: Math.floor(Math.random() * 3000) + 500
            }));
            
            // Sort by sent_at (newest first)
            newsletters.sort((a, b) => new Date(b.sent_at).getTime() - new Date(a.sent_at).getTime());
        } catch (error) {
            console.error('Error loading newsletter history:', error);
            toastStore.show("Error", "Failed to load newsletter history", "error");
        } finally {
            isLoading = false;
        }
    }
    
    async function getSubscriberCount() {
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 800));
            
            // Mock subscriber count
            subscriberCount = Math.floor(Math.random() * 20000) + 5000;
        } catch (error) {
            console.error('Error getting subscriber count:', error);
            subscriberCount = 0;
        }
    }
    
    function openCreateModal() {
        newsletterTitle = "";
        newsletterContent = "";
        showCreateModal = true;
    }
    
    function closeCreateModal() {
        showCreateModal = false;
    }
    
    function openPreviewModal(newsletter: NewsletterHistory) {
        selectedNewsletter = newsletter;
        showPreviewModal = true;
    }
    
    function closePreviewModal() {
        showPreviewModal = false;
        selectedNewsletter = null;
    }
    
    async function sendNewsletter() {
        if (!newsletterTitle.trim() || !newsletterContent.trim()) {
            toastStore.show("Error", "Please fill in both title and content", "error");
            return;
        }
        
        isSending = true;
        
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 2000));
            
            // Create a new newsletter object
            const newNewsletter: NewsletterHistory = {
                id: `newsletter-${Date.now()}`,
                title: newsletterTitle,
                content: newsletterContent,
                sent_at: new Date().toISOString(),
                recipient_count: subscriberCount,
                open_count: 0
            };
            
            // Add to the top of the newsletters array
            newsletters = [newNewsletter, ...newsletters];
            
            toastStore.show("Success", "Newsletter sent successfully!", "success");
            closeCreateModal();
        } catch (error) {
            console.error('Error sending newsletter:', error);
            toastStore.show("Error", "Failed to send newsletter", "error");
        } finally {
            isSending = false;
        }
    }
    
    function getRandomTitle(): string {
        const titles = [
            "Latest Platform Updates",
            "New Features Announcement",
            "Community Spotlight",
            "Monthly Roundup",
            "Platform Security Update",
            "Tips and Tricks",
            "User Showcase",
            "Special Announcement",
            "Premium Features Preview"
        ];
        return titles[Math.floor(Math.random() * titles.length)];
    }
    
    function getRandomContent(): string {
        return `
            <h2>Hello, community members!</h2>
            <p>We're excited to share our latest updates with you.</p>
            <p>Over the past month, we've been working hard to improve your experience on our platform.</p>
            <h3>New Features:</h3>
            <ul>
                <li>Enhanced search capabilities</li>
                <li>Improved user interface</li>
                <li>New community tools</li>
                <li>Better mobile experience</li>
            </ul>
            <p>Thank you for being a valued member of our community.</p>
            <p>Best regards,<br>The Team</p>
        `;
    }
    
    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleDateString('en-US', {
            year: 'numeric',
            month: 'long',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit'
        });
    }
    
    function calculateOpenRate(newsletter: NewsletterHistory): string {
        if (newsletter.recipient_count === 0) return '0%';
        const rate = (newsletter.open_count / newsletter.recipient_count) * 100;
        return `${rate.toFixed(1)}%`;
    }
</script>

<div class="newsletter-management">
    <h2>Newsletter Management</h2>
    <p class="description">Create and send newsletters to subscribers. Track newsletter performance.</p>
    
    <div class="subscriber-count">
        <div class="count-badge">
            <span class="count-number">{subscriberCount.toLocaleString()}</span>
            <span class="count-label">Total Subscribers</span>
        </div>
        
        <button class="create-button" on:click={openCreateModal}>
            Create New Newsletter
        </button>
    </div>
    
    <h3>Newsletter History</h3>
    
    {#if isLoading}
        <div class="loading">
            <div class="loading-spinner"></div>
            <p>Loading newsletter history...</p>
        </div>
    {:else if newsletters.length === 0}
        <div class="empty-state">
            <p>No newsletters have been sent yet.</p>
            <button class="create-button" on:click={openCreateModal}>
                Create Your First Newsletter
            </button>
        </div>
    {:else}
        <div class="newsletter-list">
            <table>
                <thead>
                    <tr>
                        <th>Title</th>
                        <th>Sent Date</th>
                        <th>Recipients</th>
                        <th>Open Rate</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {#each newsletters as newsletter}
                        <tr>
                            <td class="title-cell">{newsletter.title}</td>
                            <td>{formatDate(newsletter.sent_at)}</td>
                            <td>{newsletter.recipient_count.toLocaleString()}</td>
                            <td>{calculateOpenRate(newsletter)}</td>
                            <td>
                                <button 
                                    class="view-button" 
                                    on:click={() => openPreviewModal(newsletter)}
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
    
    {#if showCreateModal}
        <div class="modal-overlay">
            <div class="modal large-modal">
                <div class="modal-header">
                    <h3>Create Newsletter</h3>
                    <button class="close-button" on:click={closeCreateModal}>×</button>
                </div>
                <div class="modal-content">
                    <div class="form-group">
                        <label for="newsletter-title">Newsletter Title</label>
                        <input 
                            type="text" 
                            id="newsletter-title" 
                            bind:value={newsletterTitle} 
                            placeholder="Enter newsletter title"
                        />
                    </div>
                    
                    <div class="form-group">
                        <label for="newsletter-content">Content (supports HTML)</label>
                        <textarea 
                            id="newsletter-content" 
                            rows="12" 
                            bind:value={newsletterContent} 
                            placeholder="Enter newsletter content (HTML supported)"
                        ></textarea>
                    </div>
                    
                    <div class="recipient-info">
                        <p>This newsletter will be sent to <strong>{subscriberCount.toLocaleString()}</strong> subscribers.</p>
                    </div>
                    
                    <div class="modal-actions">
                        <button class="cancel-button" on:click={closeCreateModal}>Cancel</button>
                        <button 
                            class="send-button" 
                            on:click={sendNewsletter}
                            disabled={isSending || !newsletterTitle.trim() || !newsletterContent.trim()}
                        >
                            {isSending ? 'Sending...' : 'Send Newsletter'}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
    
    {#if showPreviewModal && selectedNewsletter}
        <div class="modal-overlay">
            <div class="modal preview-modal">
                <div class="modal-header">
                    <h3>Newsletter Preview</h3>
                    <button class="close-button" on:click={closePreviewModal}>×</button>
                </div>
                <div class="modal-content">
                    <div class="newsletter-meta">
                        <p><strong>Title:</strong> {selectedNewsletter.title}</p>
                        <p><strong>Sent:</strong> {formatDate(selectedNewsletter.sent_at)}</p>
                        <p><strong>Recipients:</strong> {selectedNewsletter.recipient_count.toLocaleString()}</p>
                        <p><strong>Opens:</strong> {selectedNewsletter.open_count.toLocaleString()} ({calculateOpenRate(selectedNewsletter)})</p>
                    </div>
                    
                    <div class="newsletter-divider"></div>
                    
                    <div class="newsletter-preview">
                        {@html selectedNewsletter.content}
                    </div>
                    
                    <div class="modal-actions">
                        <button class="close-preview-button" on:click={closePreviewModal}>Close</button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .newsletter-management {
        width: 100%;
    }
    
    h2 {
        font-size: 20px;
        font-weight: 700;
        margin-bottom: 8px;
    }
    
    h3 {
        font-size: 18px;
        font-weight: 600;
        margin: 24px 0 16px;
    }
    
    .description {
        color: var(--secondary-text-color);
        margin-bottom: 24px;
    }
    
    .subscriber-count {
        display: flex;
        justify-content: space-between;
        align-items: center;
        margin-bottom: 24px;
        background-color: var(--hover-overlay-color);
        border-radius: 8px;
        padding: 20px;
    }
    
    .count-badge {
        display: flex;
        flex-direction: column;
    }
    
    .count-number {
        font-size: 24px;
        font-weight: 700;
    }
    
    .count-label {
        font-size: 14px;
        color: var(--secondary-text-color);
    }
    
    .create-button {
        background-color: var(--primary-accent-color);
        color: white;
        border: none;
        border-radius: 4px;
        padding: 10px 20px;
        font-weight: 600;
        cursor: pointer;
        transition: background-color 0.2s;
    }
    
    .create-button:hover {
        opacity: 0.9;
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
    
    .empty-state p {
        margin-bottom: 16px;
    }
    
    .empty-state .create-button {
        display: inline-block;
    }
    
    .newsletter-list {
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
    
    .title-cell {
        font-weight: 600;
        max-width: 300px;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
    }
    
    tr:hover {
        background-color: var(--hover-overlay-color);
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
    
    .large-modal {
        max-width: 800px;
    }
    
    .preview-modal {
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
    
    .form-group {
        margin-bottom: 16px;
    }
    
    .form-group label {
        display: block;
        margin-bottom: 8px;
        font-weight: 600;
    }
    
    .form-group input,
    .form-group textarea {
        width: 100%;
        padding: 10px;
        border-radius: 4px;
        border: 1px solid var(--border-color);
        background-color: var(--bg-color);
        color: var(--text-color);
        font-size: 14px;
    }
    
    .form-group textarea {
        resize: vertical;
        min-height: 120px;
        font-family: monospace;
    }
    
    .recipient-info {
        background-color: var(--hover-overlay-color);
        padding: 12px;
        border-radius: 4px;
        margin-bottom: 16px;
    }
    
    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 12px;
        margin-top: 16px;
    }
    
    .cancel-button {
        padding: 10px 16px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        color: var(--text-color);
        cursor: pointer;
    }
    
    .send-button {
        padding: 10px 16px;
        background-color: var(--primary-accent-color);
        color: white;
        border: none;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
    }
    
    .send-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }
    
    .newsletter-meta {
        margin-bottom: 16px;
    }
    
    .newsletter-meta p {
        margin: 4px 0;
    }
    
    .newsletter-divider {
        height: 1px;
        background-color: var(--border-color);
        margin: 16px 0;
    }
    
    .newsletter-preview {
        padding: 20px;
        background-color: var(--hover-overlay-color);
        border-radius: 4px;
        margin-bottom: 16px;
    }
    
    .newsletter-preview h2 {
        font-size: 20px;
        margin-bottom: 16px;
    }
    
    .newsletter-preview h3 {
        font-size: 18px;
        margin: 16px 0 8px;
    }
    
    .newsletter-preview p {
        margin-bottom: 12px;
        line-height: 1.5;
    }
    
    .newsletter-preview ul {
        margin: 0 0 16px 24px;
    }
    
    .newsletter-preview li {
        margin-bottom: 6px;
    }
    
    .close-preview-button {
        padding: 10px 16px;
        background-color: transparent;
        border: 1px solid var(--border-color);
        border-radius: 4px;
        color: var(--text-color);
        cursor: pointer;
        display: block;
        margin-left: auto;
    }
    
    @media (max-width: 768px) {
        .subscriber-count {
            flex-direction: column;
            align-items: flex-start;
            gap: 16px;
        }
        
        .create-button {
            width: 100%;
        }
        
        th, td {
            padding: 8px;
            font-size: 14px;
        }
    }
</style>