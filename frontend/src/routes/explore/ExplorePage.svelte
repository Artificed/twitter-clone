<script lang="ts">
    import SearchBar from "$lib/components/bookmarks/SearchBar.svelte";
    import { onMount } from "svelte";
    import { navigate } from "svelte-routing";

    onMount(async () => {
        const accessToken = await localStorage.getItem("access_token");
        if (!accessToken) {
            navigate('/login')
        }
    });
</script>

<div>
    <SearchBar />
</div>