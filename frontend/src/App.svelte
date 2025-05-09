<script lang="ts">
  import { Router, Route } from "svelte-routing";
  import Register from "./routes/auth/register/register.svelte";
  import GoogleCallback from "./routes/auth/callback/GoogleCallback.svelte";
  import Login from "./routes/auth/login/login.svelte";
  import Toast from "./lib/components/ui/Toast.svelte";
  import Landing from "./routes/landing/Landing.svelte";
  import MainLayout from "./lib/components/MainLayout.svelte";
  import Home from "./routes/home/Home.svelte"; 
  import ThreadDetails from "./routes/thread/ThreadDetails.svelte";
  import UserProfile from "./routes/user/UserProfile.svelte"; 
  import OtherProfile from "./routes/user/OtherProfile.svelte";
  import ChatPage from "./routes/chat/ChatPage.svelte"; 
  import { JwtUtil } from "$lib/utils/jwt";
  import SettingsPage from "./routes/settings/SettingsPage.svelte";
  import NotificationsPage from "./routes/notification/NotificationsPage.svelte";
    import BookmarksPage from "./routes/bookmarks/BookmarksPage.svelte";
    import PremiumPage from "./routes/premium/PremiumPage.svelte";
    import ForgotPage from "./routes/auth/forgot/ForgotPage.svelte";
    import CommunitiesPage from "./routes/community/CommunitiesPage.svelte";
    import CommunityDetails from "./routes/community/CommunityDetails.svelte";
    import CreateCommunity from "./routes/community/CreateCommunity.svelte";
    import ExplorePage from "./routes/explore/ExplorePage.svelte";
    import AdminPage from "./routes/admin/AdminPage.svelte";

  export let url = "";

  const access_token = localStorage.getItem("access_token");
  let currentUserId = "";

  if (access_token != null) {
    currentUserId = JwtUtil.getUserId(access_token);
  }
</script>

<Router {url}>
  <Route path="/">
    <Landing />
  </Route>

  <Route path="/register">
    <Register />
  </Route>

  <Route path="/login">
    <Login />
  </Route>

  <Route path="/forgot">
    <ForgotPage />
  </Route>

  <Route path="/auth/callback">
    <GoogleCallback />
  </Route>

  <Route path="/home">
    <MainLayout>
      <Home />
    </MainLayout>
  </Route>

  <Route path="/thread/:id" let:params>
    <MainLayout>
      <ThreadDetails threadId={decodeURIComponent(params.id)} />
    </MainLayout>
  </Route>

  <Route path="/profile/:id" let:params>
    {@const profileUserId = decodeURIComponent(params.id)}
    <MainLayout>
      {#if profileUserId === currentUserId}
        <UserProfile userId={currentUserId} /> 
      {:else}
        <OtherProfile userId={profileUserId} />
      {/if}
    </MainLayout>
  </Route>

  <Route path="/chat">
    <MainLayout showRightSidebar={false} >
      <ChatPage />
    </MainLayout>
  </Route>

  <Route path="/chat/:chatId" let:params> 
     <MainLayout showRightSidebar={false} >
       <ChatPage />
     </MainLayout>
  </Route>

  <Route path="/settings">
    <MainLayout showRightSidebar={false} >
      <SettingsPage />
    </MainLayout>
  </Route>

  <Route path="/notifications">
    <MainLayout >
      <NotificationsPage />
    </MainLayout>
  </Route>

  <Route path="/bookmarks">
    <MainLayout >
      <BookmarksPage />
    </MainLayout>
  </Route>

  <Route path="/premium">
    <MainLayout showRightSidebar={false}>
      <PremiumPage />
    </MainLayout>
  </Route>

  <Route path="/communities">
    <MainLayout >
      <CommunitiesPage />
    </MainLayout>
  </Route>

  <Route path="/communities/details/:communityId" let:params>
    <MainLayout>
      <CommunityDetails communityId={decodeURIComponent(params.communityId)} />
    </MainLayout>
  </Route>

  <Route path="/communities/create/" >
    <MainLayout>
      <CreateCommunity />
    </MainLayout>
  </Route>

  <Route path="/explore/" >
    <MainLayout>
      <ExplorePage />
    </MainLayout>
  </Route>

  <Route path="/admin" >
    <MainLayout showLeftSidebar={false} showRightSidebar={false}>
      <AdminPage />
    </MainLayout>
  </Route>

  <Toast />
</Router>

<style>
  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
    font-family: "Poppins", sans-serif;
  }
  
  :global(:root) {
    --border-color: rgba(47, 51, 54, 0.5);
    --bg-color-transparent: rgba(0, 0, 0, 0.65);
    --secondary-text-color: #71767b;
    --hover-overlay-color: rgba(255, 255, 255, 0.03);
    --primary-accent-color: rgb(29, 155, 240);
    
    --breakpoint-xs: 480px;
    --breakpoint-sm: 640px;
    --breakpoint-md: 768px;
    --breakpoint-lg: 1024px;
    --breakpoint-xl: 1280px;
  }
  
  :global(img) {
    max-width: 100%;
    height: auto;
  }
  
  :global(h1) {
    font-size: clamp(1.5rem, 5vw, 2.5rem);
  }
  
  :global(h2) {
    font-size: clamp(1.25rem, 4vw, 2rem);
  }
  
  :global(h3) {
    font-size: clamp(1.1rem, 3vw, 1.5rem);
  }
  
  :global(p, li, button, input) {
    font-size: clamp(0.875rem, 2vw, 1rem);
  }
  
  :global(.hide-on-mobile) {
    display: initial;
  }
  
  :global(.show-on-mobile) {
    display: none;
  }
  
  @media (max-width: 768px) {
    :global(.hide-on-mobile) {
      display: none;
    }
    
    :global(.show-on-mobile) {
      display: initial;
    }
  }
</style>
