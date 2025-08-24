<script lang="ts">
  import '../app.css';
  import { authStore, auth } from '../lib/stores/auth';
  import { goto } from '$app/navigation';
  import { onMount } from 'svelte';
  import { page } from '$app/stores';

  onMount(async () => {
    // Check authentication status once when the app loads
    await auth.checkAuth();
    
    // Subscribe to auth changes for redirects
    const unsubscribe = authStore.subscribe((state) => {
      if (!state.loading && !state.isAuthenticated && $page.url.pathname !== '/login') {
        goto('/login');
      }
    });

    return unsubscribe;
  });

  async function handleLogout() {
    await auth.logout();
    goto('/login');
  }
</script>

<div class="min-h-screen bg-gray-50">
  {#if $authStore.loading}
    <div class="flex items-center justify-center min-h-screen">
      <div class="flex flex-col items-center space-y-4">
        <svg class="animate-spin h-8 w-8 text-blue-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
        <p class="text-gray-600">Loading...</p>
      </div>
    </div>
  {:else if $authStore.isAuthenticated || $page.url.pathname === '/login'}
    {#if $authStore.isAuthenticated}
      <nav class="bg-white shadow-sm border-b">
        <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div class="flex justify-between h-16">
            <div class="flex items-center">
              <h1 class="text-xl font-bold text-gray-900">
                <a href="/" class="hover:text-primary-600">🚀 Vibe Apps</a>
              </h1>
            </div>
            <div class="flex items-center space-x-4">
              <a href="/" class="text-gray-600 hover:text-gray-900 px-3 py-2 rounded-md text-sm font-medium">
                Dashboard
              </a>
              <a href="/apps/new" class="bg-primary-600 text-white px-4 py-2 rounded-md text-sm font-medium hover:bg-primary-700">
                Add App
              </a>
              <div class="flex items-center space-x-2">
                <span class="text-sm text-gray-600">Welcome, {$authStore.user?.username}</span>
                <button
                  on:click={handleLogout}
                  class="text-gray-600 hover:text-gray-900 px-3 py-2 rounded-md text-sm font-medium"
                >
                  Logout
                </button>
              </div>
            </div>
          </div>
        </div>
      </nav>
      
      <main class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
        <slot />
      </main>
    {:else}
      <slot />
    {/if}
  {/if}
</div>
