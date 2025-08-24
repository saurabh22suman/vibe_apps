<script lang="ts">
  import type { App } from './api';
  import { api } from './api';
  import { goto } from '$app/navigation';
  
  export let app: App;
  
  let deleting = false;
  
  const getStatusColor = (status: string) => {
    switch (status) {
      case 'idea': return 'bg-gray-100 text-gray-800';
      case 'in_progress': return 'bg-blue-100 text-blue-800';
      case 'completed': return 'bg-green-100 text-green-800';
      case 'archived': return 'bg-yellow-100 text-yellow-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };
  
  const getStatusLabel = (status: string) => {
    return status.replace('_', ' ').replace(/\b\w/g, l => l.toUpperCase());
  };
  
  const handleDelete = async () => {
    if (!confirm(`Are you sure you want to delete "${app.name}"? This action cannot be undone.`)) {
      return;
    }
    
    deleting = true;
    
    try {
      await api.deleteApp(app.id);
      // Refresh the page to update the list
      window.location.reload();
    } catch (err) {
      alert('Failed to delete app: ' + (err instanceof Error ? err.message : 'Unknown error'));
    } finally {
      deleting = false;
    }
  };
</script>

<div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6 hover:shadow-md transition-shadow">
  <!-- Header -->
  <div class="flex items-start justify-between mb-4">
    <h3 class="text-lg font-semibold text-gray-900 truncate">
      <a href="/apps/{app.id}" class="hover:text-primary-600">
        {app.name}
      </a>
    </h3>
    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium {getStatusColor(app.status)}">
      {getStatusLabel(app.status)}
    </span>
  </div>
  
  <!-- Description -->
  {#if app.idea}
    <p class="text-gray-600 text-sm mb-4 line-clamp-2">
      {app.idea}
    </p>
  {/if}
  
  <!-- Progress -->
  <div class="mb-4">
    <div class="flex justify-between items-center mb-1">
      <span class="text-sm text-gray-600">Progress</span>
      <span class="text-sm font-medium text-gray-900">{app.completion_percent}%</span>
    </div>
    <div class="w-full bg-gray-200 rounded-full h-2">
      <div 
        class="bg-primary-600 h-2 rounded-full transition-all duration-300" 
        style="width: {app.completion_percent}%"
      ></div>
    </div>
  </div>
  
  <!-- Tags -->
  {#if app.tags && app.tags.length > 0}
    <div class="mb-4">
      <div class="flex flex-wrap gap-1">
        {#each app.tags.slice(0, 3) as tag}
          <span class="inline-flex items-center px-2 py-1 rounded-md text-xs font-medium bg-gray-100 text-gray-700">
            {tag}
          </span>
        {/each}
        {#if app.tags.length > 3}
          <span class="inline-flex items-center px-2 py-1 rounded-md text-xs font-medium bg-gray-100 text-gray-700">
            +{app.tags.length - 3} more
          </span>
        {/if}
      </div>
    </div>
  {/if}
  
  <!-- Actions -->
  <div class="flex items-center justify-between pt-4 border-t border-gray-100">
    <div class="flex space-x-2">
      <a 
        href="/apps/{app.id}" 
        class="text-sm text-primary-600 hover:text-primary-800 font-medium"
      >
        View Details
      </a>
      <a 
        href="/apps/{app.id}/edit" 
        class="text-sm text-gray-600 hover:text-gray-800 font-medium"
      >
        Edit
      </a>
      <button
        on:click={handleDelete}
        disabled={deleting}
        class="text-sm text-red-600 hover:text-red-800 font-medium disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {deleting ? 'Deleting...' : 'Delete'}
      </button>
    </div>
    
    {#if app.repo}
      <a 
        href={app.repo} 
        target="_blank" 
        rel="noopener noreferrer"
        class="text-sm text-gray-600 hover:text-gray-800"
      >
        <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M10 0C4.477 0 0 4.484 0 10.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0110 4.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.203 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.942.359.31.678.921.678 1.856 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0020 10.017C20 4.484 15.522 0 10 0z" clip-rule="evenodd" />
        </svg>
      </a>
    {/if}
  </div>
</div>
