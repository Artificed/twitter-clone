<script lang="ts">
    import { onMount } from "svelte";
    import { navigate } from "svelte-routing";
    import UserManagement from "$lib/components/admin/UserManagement.svelte";
    import NewsletterManagement from "$lib/components/admin/NewsletterManagement.svelte";
    import CommunityRequests from "$lib/components/admin/CommunityRequests.svelte";
    import PremiumRequests from "$lib/components/admin/PremiumRequests.svelte";
    // import ReportManagement from "$lib/components/admin/ReportManagement.svelte";
    import ThreadCategories from "$lib/components/admin/ThreadCategories.svelte";
    // import CommunityCategories from "$lib/components/admin/CommunityCategories.svelte";
    import authService from "$lib/api/services/auth-service";
    import { toastStore } from "$lib/stores/toastStore";
    import { JwtUtil } from "$lib/utils/jwt";
    import ReportsManagement from "$lib/components/admin/ReportsManagement.svelte";

    type AdminTab = 
        | "users" 
        | "newsletters" 
        | "community-requests" 
        | "premium-requests" 
        | "reports" 
        | "thread-categories" 
        | "community-categories";
        
    let activeTab = $state<AdminTab>("users");
    let isAdmin = $state(true);
    let isLoading = $state(true);

    onMount(async () => {
        const accessToken = await localStorage.getItem("access_token");
        if (!accessToken) {
            navigate('/login');
            isLoading = false; // Set isLoading to false before navigating
            return;
        }

        // isAdmin = JwtUtil.isAdmin(accessToken); // Uncomment and set isAdmin
        // if (!isAdmin) {
        //     // navigate('/login'); // Or navigate to an unauthorized page
        //     // For now, we'll allow access but the UI will show "Access Denied"
        //     // because isAdmin will be false.
        //     // If you want to redirect, uncomment the navigate line above.
        // }
        isLoading = false; // Set isLoading to false after checks
    });

    function changeTab(tab: AdminTab) {
        activeTab = tab;
    }
</script>

<div class="admin-container">
    <div class="admin-header">
        <h1>Admin Dashboard</h1>
    </div>

    {#if isLoading}
        <div class="loading-container">
            <div class="loading-spinner"></div>
            <p>Loading admin panel...</p>
        </div>
    {:else if !isAdmin}
        <div class="access-denied">
            <h2>Access Denied</h2>
            <p>You don't have permission to access this page.</p>
            <button onclick={() => navigate('/home')}>Return to Home</button>
        </div>
    {:else}
        <div class="admin-tabs">
            <button 
                class="tab-button" 
                class:active={activeTab === "users"}
                onclick={() => changeTab("users")}
            >
                User Management
            </button>
            <button 
                class="tab-button" 
                class:active={activeTab === "newsletters"}
                onclick={() => changeTab("newsletters")}
            >
                Newsletters
            </button>
            <button 
                class="tab-button" 
                class:active={activeTab === "community-requests"}
                onclick={() => changeTab("community-requests")}
            >
                Community Requests
            </button>
            <button 
                class="tab-button" 
                class:active={activeTab === "premium-requests"}
                onclick={() => changeTab("premium-requests")}
            >
                Premium Requests
            </button>
            <button 
                class="tab-button" 
                class:active={activeTab === "reports"}
                onclick={() => changeTab("reports")}
            >
                Reports
            </button>
            <button 
                class="tab-button" 
                class:active={activeTab === "thread-categories"}
                onclick={() => changeTab("thread-categories")}
            >
                Thread Categories
            </button>
            <button 
                class="tab-button" 
                class:active={activeTab === "community-categories"}
                onclick={() => changeTab("community-categories")}
            >
                Community Categories
            </button>
        </div>

        <div class="admin-content">
            {#if activeTab === "users"}
                <UserManagement />
            {:else if activeTab === "newsletters"}
                <NewsletterManagement />
            {:else if activeTab === "community-requests"}
                <CommunityRequests />
            {:else if activeTab === "premium-requests"}
                <PremiumRequests />
            {:else if activeTab === "reports"}
                <ReportsManagement />
            {:else if activeTab === "thread-categories"}
                <ThreadCategories />
            <!-- {:else if activeTab === "community-categories"}
                <CommunityCategories /> -->
            {/if}
        </div>
    {/if}
</div>

<style>
    .admin-container {
        max-width: 1200px;
        margin: 0 auto;
        background-color: var(--bg-color);
        color: var(--text-color);
        min-height: 100vh;
        padding-bottom: 32px;
    }

    .admin-header {
        padding: 16px;
        border-bottom: 1px solid var(--border-color);
        margin-bottom: 16px;
    }

    .admin-header h1 {
        font-size: 24px;
        font-weight: 700;
        margin: 0;
    }

    .loading-container {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        padding: 64px 16px;
    }

    .loading-spinner {
        width: 40px;
        height: 40px;
        border: 4px solid rgba(255, 255, 255, 0.3);
        border-top: 4px solid var(--primary-accent-color);
        border-radius: 50%;
        animation: spin 1s linear infinite;
        margin-bottom: 16px;
    }

    @keyframes spin {
        0% { transform: rotate(0deg); }
        100% { transform: rotate(360deg); }
    }

    .access-denied {
        text-align: center;
        padding: 64px 16px;
    }

    .access-denied h2 {
        font-size: 24px;
        margin-bottom: 16px;
    }

    .access-denied p {
        margin-bottom: 24px;
        color: var(--secondary-text-color);
    }

    .access-denied button {
        padding: 8px 16px;
        background-color: var(--primary-accent-color);
        color: white;
        border: none;
        border-radius: 4px;
        cursor: pointer;
        font-weight: 600;
    }

    .admin-tabs {
        display: flex;
        overflow-x: auto;
        border-bottom: 1px solid var(--border-color);
        margin-bottom: 24px;
        scrollbar-width: none;
        -ms-overflow-style: none;
    }

    .admin-tabs::-webkit-scrollbar {
        display: none;
    }

    .tab-button {
        flex: none;
        padding: 12px 16px;
        background: transparent;
        border: none;
        color: var(--secondary-text-color);
        font-size: 14px;
        font-weight: 600;
        position: relative;
        cursor: pointer;
        transition: all 0.2s;
        white-space: nowrap;
    }

    .tab-button:hover {
        color: var(--text-color);
        background-color: var(--hover-overlay-color);
    }

    .tab-button.active {
        color: var(--primary-accent-color);
    }

    .tab-button.active::after {
        content: "";
        position: absolute;
        bottom: -1px;
        left: 0;
        right: 0;
        height: 3px;
        background-color: var(--primary-accent-color);
    }

    .admin-content {
        padding: 0 16px;
    }

    @media (max-width: 768px) {
        .admin-header h1 {
            font-size: 20px;
        }

        .tab-button {
            padding: 10px 12px;
            font-size: 13px;
        }
    }
</style>