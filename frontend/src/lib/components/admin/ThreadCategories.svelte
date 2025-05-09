<script lang="ts">
    import { onMount } from "svelte";
    import { toastStore } from "$lib/stores/toastStore";
    
    // Types
    interface Category {
        id: string;
        name: string;
        description: string;
        icon: string;
        thread_count: number;
        status: 'active' | 'inactive';
        created_at: string;
    }
    
    // State
    let isLoading = $state(true);
    let categories = $state<Category[]>([]);
    let showAddModal = $state(false);
    let showEditModal = $state(false);
    let selectedCategory = $state<Category | null>(null);
    
    // Form state
    let newCategoryName = $state("");
    let newCategoryDescription = $state("");
    let newCategoryIcon = $state("");
    let isSubmitting = $state(false);
    
    onMount(async () => {
        await loadCategories();
    });
    
    async function loadCategories() {
        isLoading = true;
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            // Mock data
            categories = [
                {
                    id: "cat-1",
                    name: "Technology",
                    description: "Discussion about technology, gadgets, software, etc.",
                    icon: "💻",
                    thread_count: 1245,
                    status: 'active',
                    created_at: "2023-05-15T08:30:00Z"
                },
                {
                    id: "cat-2",
                    name: "Science",
                    description: "Scientific discoveries, research, and discussions",
                    icon: "🔬",
                    thread_count: 834,
                    status: 'active',
                    created_at: "2023-06-20T14:45:00Z"
                },
                {
                    id: "cat-3",
                    name: "Gaming",
                    description: "Video games, gaming news, tips, and strategies",
                    icon: "🎮",
                    thread_count: 2056,
                    status: 'active',
                    created_at: "2023-04-10T11:15:00Z"
                },
                {
                    id: "cat-4",
                    name: "Books",
                    description: "Book recommendations, reviews, and literary discussions",
                    icon: "📚",
                    thread_count: 567,
                    status: 'active',
                    created_at: "2023-07-05T09:20:00Z"
                },
                {
                    id: "cat-5",
                    name: "Fitness",
                    description: "Workouts, nutrition, and general fitness topics",
                    icon: "💪",
                    thread_count: 789,
                    status: 'active',
                    created_at: "2023-08-12T16:30:00Z"
                },
                {
                    id: "cat-6",
                    name: "Movies",
                    description: "Film discussions, reviews, and recommendations",
                    icon: "🎬",
                    thread_count: 912,
                    status: 'active',
                    created_at: "2023-09-08T13:10:00Z"
                },
                {
                    id: "cat-7",
                    name: "Food",
                    description: "Recipes, cooking tips, and food discussions",
                    icon: "🍲",
                    thread_count: 654,
                    status: 'active',
                    created_at: "2023-10-25T10:05:00Z"
                },
                {
                    id: "cat-8",
                    name: "Travel",
                    description: "Travel experiences, recommendations, and advice",
                    icon: "✈️",
                    thread_count: 421,
                    status: 'active',
                    created_at: "2023-11-15T15:40:00Z"
                },
                {
                    id: "cat-9",
                    name: "Music",
                    description: "Music discussions, recommendations, and news",
                    icon: "🎵",
                    thread_count: 876,
                    status: 'active',
                    created_at: "2023-12-03T12:25:00Z"
                },
                {
                    id: "cat-10",
                    name: "Outdated Category",
                    description: "An old category that is no longer relevant",
                    icon: "🗑️",
                    thread_count: 23,
                    status: 'inactive',
                    created_at: "2023-03-18T09:50:00Z"
                }
            ];
            
            // Sort by thread count descending
            categories.sort((a, b) => b.thread_count - a.thread_count);
            
        } catch (error) {
            console.error('Error loading categories:', error);
            toastStore.show("Error", "Failed to load categories", "error");
        } finally {
            isLoading = false;
        }
    }
    
    function openAddModal() {
        newCategoryName = "";
        newCategoryDescription = "";
        newCategoryIcon = "";
        showAddModal = true;
    }
    
    function closeAddModal() {
        showAddModal = false;
    }
    
    function openEditModal(category: Category) {
        selectedCategory = category;
        newCategoryName = category.name;
        newCategoryDescription = category.description;
        newCategoryIcon = category.icon;
        showEditModal = true;
    }
    
    function closeEditModal() {
        showEditModal = false;
        selectedCategory = null;
    }
    
    async function addCategory() {
        if (!newCategoryName.trim()) {
            toastStore.show("Error", "Category name is required", "error");
            return;
        }
        
        isSubmitting = true;
        
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            const newCategory: Category = {
                id: `cat-${categories.length + 1}`,
                name: newCategoryName.trim(),
                description: newCategoryDescription.trim(),
                icon: newCategoryIcon || "📂", // Default icon if none selected
                thread_count: 0,
                status: 'active',
                created_at: new Date().toISOString()
            };
            
            categories = [...categories, newCategory];
            toastStore.show("Success", `Category "${newCategoryName}" added successfully`, "success");
            closeAddModal();
        } catch (error) {
            console.error('Error adding category:', error);
            toastStore.show("Error", "Failed to add category", "error");
        } finally {
            isSubmitting = false;
        }
    }
    
    async function updateCategory() {
        if (!selectedCategory || !newCategoryName.trim()) {
            toastStore.show("Error", "Category name is required", "error");
            return;
        }
        
        isSubmitting = true;
        
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 1000));
            
            categories = categories.map(category => {
                if (category.id === selectedCategory!.id) {
                    return {
                        ...category,
                        name: newCategoryName.trim(),
                        description: newCategoryDescription.trim(),
                        icon: newCategoryIcon || category.icon
                    };
                }
                return category;
            });
            
            toastStore.show("Success", `Category "${newCategoryName}" updated successfully`, "success");
            closeEditModal();
        } catch (error) {
            console.error('Error updating category:', error);
            toastStore.show("Error", "Failed to update category", "error");
        } finally {
            isSubmitting = false;
        }
    }
    
    async function toggleCategoryStatus(category: Category) {
        try {
            // Mock API call - replace with actual API
            await new Promise(resolve => setTimeout(resolve, 800));
            
            const newStatus = category.status === 'active' ? 'inactive' : 'active';
            
            categories = categories.map(cat => {
                if (cat.id === category.id) {
                    return { ...cat, status: newStatus };
                }
                return cat;
            });
            
            toastStore.show(
                "Success", 
                `Category "${category.name}" ${newStatus === 'active' ? 'activated' : 'deactivated'} successfully`, 
                "success"
            );
        } catch (error) {
            console.error('Error toggling category status:', error);
            toastStore.show("Error", "Failed to update category status", "error");
        }
    }
    
    function formatDate(dateString: string): string {
        return new Date(dateString).toLocaleDateString('en-US', {
            year: 'numeric',
            month: 'short',
            day: 'numeric'
        });
    }
    
    // Common emoji options for category icons
    const commonEmojis = [
        "💻", "🔬", "🎮", "📚", "💪", "🎬", "🍲", "✈️", "🎵", "🎨", 
        "⚽", "🏀", "🎯", "🧩", "🌿", "🐾", "🚗", "📱", "💼", "🏠",
        "📷", "🎤", "👗", "💰", "🎓", "🔧", "🌍", "⚖️", "📰", "🧠"
    ];
</script>

<div class="thread-categories">
    <div class="header-area">
        <div>
            <h2>Thread Categories</h2>
            <p class="description">Manage thread categories across the platform</p>
        </div>
        <button class="add-button" on:click={openAddModal}>Add Category</button>
    </div>
    
    {#if isLoading}
        <div class="loading">
            <div class="loading-spinner"></div>
            <p>Loading categories...</p>
        </div>
    {:else if categories.length === 0}
        <div class="empty-state">
            <p>No categories found. Create a new category to get started.</p>
        </div>
    {:else}
        <div class="categories-list">
            <table>
                <thead>
                    <tr>
                        <th>Icon</th>
                        <th>Name</th>
                        <th>Description</th>
                        <th>Threads</th>
                        <th>Created</th>
                        <th>Status</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {#each categories as category}
                        <tr class={category.status === 'inactive' ? 'inactive-row' : ''}>
                            <td class="icon-cell">
                                <span class="category-icon">{category.icon}</span>
                            </td>
                            <td class="name-cell">{category.name}</td>
                            <td class="description-cell">{category.description}</td>
                            <td class="count-cell">{category.thread_count.toLocaleString()}</td>
                            <td>{formatDate(category.created_at)}</td>
                            <td>
                                <span class={`status-badge ${category.status}`}>
                                    {category.status.charAt(0).toUpperCase() + category.status.slice(1)}
                                </span>
                            </td>
                            <td class="actions-cell">
                                <button 
                                    class="edit-button" 
                                    on:click={() => openEditModal(category)}
                                >
                                    Edit
                                </button>
                                <button 
                                    class={category.status === 'active' ? 'deactivate-button' : 'activate-button'}
                                    on:click={() => toggleCategoryStatus(category)}
                                >
                                    {category.status === 'active' ? 'Deactivate' : 'Activate'}
                                </button>
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>
    {/if}
    
    <!-- Add Category Modal -->
    {#if showAddModal}
        <div class="modal-overlay">
            <div class="modal">
                <div class="modal-header">
                    <h3>Add New Category</h3>
                    <button class="close-button" on:click={closeAddModal}>×</button>
                </div>
                <div class="modal-content">
                    <div class="form-group">
                        <label for="category-name">Category Name*</label>
                        <input 
                            type="text" 
                            id="category-name" 
                            bind:value={newCategoryName} 
                            placeholder="Enter category name"
                        />
                    </div>
                    
                    <div class="form-group">
                        <label for="category-description">Description</label>
                        <textarea 
                            id="category-description" 
                            bind:value={newCategoryDescription} 
                            placeholder="Enter category description"
                            rows="3"
                        ></textarea>
                    </div>
                    
                    <div class="form-group">
                        <label>Icon</label>
                        <div class="icon-selector">
                            <div class="selected-icon">
                                <span class="category-icon large">{newCategoryIcon || "📂"}</span>
                            </div>
                            <div class="emoji-grid">
                                {#each commonEmojis as emoji}
                                    <button 
                                        class="emoji-button {newCategoryIcon === emoji ? 'selected' : ''}" 
                                        on:click={() => newCategoryIcon = emoji}
                                    >
                                        {emoji}
                                    </button>
                                {/each}
                            </div>
                        </div>
                    </div>
                    
                    <div class="modal-footer">
                        <button class="cancel-button" on:click={closeAddModal}>Cancel</button>
                        <button 
                            class="submit-button" 
                            on:click={addCategory}
                            disabled={isSubmitting}
                        >
                            {isSubmitting ? 'Adding...' : 'Add Category'}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
    
    <!-- Edit Category Modal -->
    {#if showEditModal && selectedCategory}
        <div class="modal-overlay">
            <div class="modal">
                <div class="modal-header">
                    <h3>Edit Category</h3>
                    <button class="close-button" on:click={closeEditModal}>×</button>
                </div>
                <div class="modal-content">
                    <div class="form-group">
                        <label for="edit-category-name">Category Name*</label>
                        <input 
                            type="text" 
                            id="edit-category-name" 
                            bind:value={newCategoryName} 
                            placeholder="Enter category name"
                        />
                    </div>
                    
                    <div class="form-group">
                        <label for="edit-category-description">Description</label>
                        <textarea 
                            id="edit-category-description" 
                            bind:value={newCategoryDescription} 
                            placeholder="Enter category description"
                            rows="3"
                        ></textarea>
                    </div>
                    
                    <div class="form-group">
                        <label>Icon</label>
                        <div class="icon-selector">
                            <div class="selected-icon">
                                <span class="category-icon large">{newCategoryIcon || selectedCategory.icon}</span>
                            </div>
                            <div class="emoji-grid">
                                {#each commonEmojis as emoji}
                                    <button 
                                        class="emoji-button {newCategoryIcon === emoji ? 'selected' : ''}" 
                                        on:click={() => newCategoryIcon = emoji}
                                    >
                                        {emoji}
                                    </button>
                                {/each}
                            </div>
                        </div>
                    </div>
                    
                    <div class="usage-stats">
                        <div class="stat-item">
                            <span class="stat-label">Thread Count:</span>
                            <span class="stat-value">{selectedCategory.thread_count.toLocaleString()}</span>
                        </div>
                        <div class="stat-item">
                            <span class="stat-label">Created:</span>
                            <span class="stat-value">{formatDate(selectedCategory.created_at)}</span>
                        </div>
                    </div>
                    
                    <div class="modal-footer">
                        <button class="cancel-button" on:click={closeEditModal}>Cancel</button>
                        <button 
                            class="submit-button" 
                            on:click={updateCategory}
                            disabled={isSubmitting}
                        >
                            {isSubmitting ? 'Updating...' : 'Update Category'}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .thread-categories {
        width: 100%;
    }
    
    .header-area {
        display: flex;
        justify-content: space-between;
        align-items: flex-start;
        margin-bottom: 24px;
    }
    
    h2 {
        font-size: 20px;
        font-weight: 700;
        margin-bottom: 8px;
    }
    
    .description {
        color: var(--secondary-text-color);
        margin: 0;
    }
    
    .add-button {
        padding: 8px 16px;
        background-color: var(--primary-accent-color);
        color: white;
        border: none;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
        transition: background-color 0.2s;
    }
    
    .add-button:hover {
        background-color: var(--primary-accent-hover-color);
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
    
    .categories-list {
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
    
    .icon-cell {
        width: 60px;
        text-align: center;
    }
    
    .category-icon {
        font-size: 24px;
        display: inline-block;
    }
    
    .category-icon.large {
        font-size: 36px;
    }
    
    .name-cell {
        font-weight: 600;
    }
    
    .description-cell {
        max-width: 300px;
        color: var(--secondary-text-color);
        font-size: 14px;
    }
    
    .count-cell {
        font-weight: 600;
        color: var(--primary-accent-color);
    }
    
    .actions-cell {
        display: flex;
        gap: 8px;
    }
    
    .inactive-row {
        background-color: rgba(0, 0, 0, 0.05);
        color: var(--secondary-text-color);
    }
    
    tr:hover {
        background-color: var(--hover-overlay-color);
    }
    
    .status-badge {
        padding: 4px 8px;
        border-radius: 4px;
        font-size: 12px;
        font-weight: 600;
    }
    
    .status-badge.active {
        background-color: rgba(76, 175, 80, 0.1);
        color: rgb(76, 175, 80);
    }
    
    .status-badge.inactive {
        background-color: rgba(158, 158, 158, 0.1);
        color: rgb(158, 158, 158);
    }
    
    .edit-button, .deactivate-button, .activate-button {
        padding: 6px 12px;
        border-radius: 4px;
        font-size: 13px;
        border: none;
        cursor: pointer;
        transition: background-color 0.2s;
    }
    
    .edit-button {
        background-color: var(--hover-overlay-color);
        color: var(--text-color);
    }
    
    .edit-button:hover {
        background-color: var(--border-color);
    }
    
    .deactivate-button {
        background-color: rgba(244, 67, 54, 0.1);
        color: rgb(244, 67, 54);
    }
    
    .deactivate-button:hover {
        background-color: rgba(244, 67, 54, 0.2);
    }
    
    .activate-button {
        background-color: rgba(76, 175, 80, 0.1);
        color: rgb(76, 175, 80);
    }
    
    .activate-button:hover {
        background-color: rgba(76, 175, 80, 0.2);
    }
    
    /* Modal Styles */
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
        width: 500px;
        max-width: 90%;
        max-height: 90vh;
        overflow-y: auto;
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
    
    .form-group {
        margin-bottom: 16px;
    }
    
    .form-group label {
        display: block;
        margin-bottom: 8px;
        font-weight: 600;
    }
    
    .form-group input, .form-group textarea {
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
    }
    
    .icon-selector {
        display: flex;
        flex-direction: column;
        gap: 12px;
    }
    
    .selected-icon {
        display: flex;
        justify-content: center;
        align-items: center;
        height: 60px;
        border: 1px dashed var(--border-color);
        border-radius: 4px;
        margin-bottom: 8px;
    }
    
    .emoji-grid {
        display: grid;
        grid-template-columns: repeat(10, 1fr);
        gap: 8px;
    }
    
    .emoji-button {
        width: 32px;
        height: 32px;
        display: flex;
        justify-content: center;
        align-items: center;
        background-color: var(--hover-overlay-color);
        border: none;
        border-radius: 4px;
        cursor: pointer;
        padding: 0;
        font-size: 20px;
        transition: background-color 0.2s;
    }
    
    .emoji-button:hover {
        background-color: var(--border-color);
    }
    
    .emoji-button.selected {
        background-color: rgba(var(--primary-accent-color-rgb), 0.2);
        box-shadow: 0 0 0 2px rgba(var(--primary-accent-color-rgb), 0.5);
    }
    
    .usage-stats {
        display: flex;
        gap: 16px;
        margin-top: 16px;
        margin-bottom: 16px;
        padding: 12px;
        background-color: var(--hover-overlay-color);
        border-radius: 4px;
    }
    
    .stat-item {
        display: flex;
        flex-direction: column;
        gap: 4px;
    }
    
    .stat-label {
        font-size: 12px;
        color: var(--secondary-text-color);
    }
    
    .stat-value {
        font-weight: 600;
    }
    
    .modal-footer {
        display: flex;
        justify-content: flex-end;
        gap: 12px;
        margin-top: 16px;
    }
    
    .cancel-button, .submit-button {
        padding: 10px 16px;
        border-radius: 4px;
        font-weight: 600;
        cursor: pointer;
    }
    
    .cancel-button {
        background-color: transparent;
        border: 1px solid var(--border-color);
        color: var(--text-color);
    }
    
    .submit-button {
        background-color: var(--primary-accent-color);
        color: white;
        border: none;
    }
    
    .submit-button:hover {
        background-color: var(--primary-accent-hover-color);
    }
    
    .submit-button:disabled {
        opacity: 0.7;
        cursor: not-allowed;
    }
    
    @media (max-width: 768px) {
        .emoji-grid {
            grid-template-columns: repeat(6, 1fr);
        }
        
        .actions-cell {
            flex-direction: column;
        }
    }
</style>