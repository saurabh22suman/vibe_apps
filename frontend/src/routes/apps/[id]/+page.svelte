<script lang="ts">
  import { goto } from '$app/navigation';
  import { api } from '../../../lib/api.js';
  import type { PageData } from './$types';
  
  export let data: PageData;
  
  let loading = false;
  let error = '';
  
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
    if (!confirm('Are you sure you want to delete this app? This action cannot be undone.')) {
      return;
    }
    
    loading = true;
    error = '';
    
    try {
      await api.deleteApp(data.app.id);
      goto('/');
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to delete app';
    } finally {
      loading = false;
    }
  };
</script>

<svelte:head>
  <title>{data.app.name} - Vibe Apps</title>
</svelte:head>

<div class="max-w-4xl mx-auto px-4 sm:px-0">
  <!-- Header -->
  <div class="mb-8">
    <nav class="flex mb-4" aria-label="Breadcrumb">
      <ol class="flex items-center space-x-4">
        <li>
          <a href="/" class="text-gray-400 hover:text-gray-500">
            Dashboard
          </a>
        </li>
        <li>
          <div class="flex items-center">
            <svg class="flex-shrink-0 h-4 w-4 text-gray-400" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clip-rule="evenodd" />
            </svg>
            <span class="ml-4 text-sm font-medium text-gray-500">{data.app.name}</span>
          </div>
        </li>
      </ol>
    </nav>
    
    <div class="md:flex md:items-center md:justify-between">
      <div class="flex-1 min-w-0">
        <h1 class="text-2xl font-bold leading-7 text-gray-900 sm:text-3xl sm:truncate">
          {data.app.name}
        </h1>
        <div class="mt-2 flex items-center">
          <span class="inline-flex items-center px-3 py-0.5 rounded-full text-sm font-medium {getStatusColor(data.app.status)}">
            {getStatusLabel(data.app.status)}
          </span>
        </div>
      </div>
      <div class="mt-4 md:mt-0 md:ml-4 flex space-x-3">
        <a
          href="/apps/{data.app.id}/edit"
          class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
        >
          Edit
        </a>
        <button
          on:click={handleDelete}
          disabled={loading}
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-red-600 hover:bg-red-700 disabled:opacity-50"
        >
          {loading ? 'Deleting...' : 'Delete'}
        </button>
      </div>
    </div>
  </div>

  <!-- Error Message -->
  {#if error}
    <div class="rounded-md bg-red-50 p-4 mb-6">
      <div class="text-sm text-red-700">
        {error}
      </div>
    </div>
  {/if}

  <!-- Content -->
  <div class="bg-white shadow rounded-lg">
    <div class="px-6 py-5 sm:p-6">
      <!-- Progress -->
      <div class="mb-8">
        <div class="flex justify-between items-center mb-2">
          <h3 class="text-lg leading-6 font-medium text-gray-900">Progress</h3>
          <span class="text-lg font-semibold text-gray-900">{data.app.completion_percent}%</span>
        </div>
        <div class="w-full bg-gray-200 rounded-full h-3">
          <div 
            class="bg-primary-600 h-3 rounded-full transition-all duration-300" 
            style="width: {data.app.completion_percent}%"
          ></div>
        </div>
      </div>

      <!-- Description -->
      {#if data.app.idea}
        <div class="mb-8">
          <h3 class="text-lg leading-6 font-medium text-gray-900 mb-3">Business Idea</h3>
          <p class="text-gray-700 whitespace-pre-wrap">{data.app.idea}</p>
        </div>
      {/if}

      <!-- Repository -->
      {#if data.app.repo}
        <div class="mb-8">
          <h3 class="text-lg leading-6 font-medium text-gray-900 mb-3">Repository</h3>
          <a 
            href={data.app.repo} 
            target="_blank" 
            rel="noopener noreferrer"
            class="inline-flex items-center text-primary-600 hover:text-primary-800"
          >
            <svg class="w-5 h-5 mr-2" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M10 0C4.477 0 0 4.484 0 10.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0110 4.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.203 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.942.359.31.678.921.678 1.856 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0020 10.017C20 4.484 15.522 0 10 0z" clip-rule="evenodd" />
            </svg>
            {data.app.repo}
            <svg class="w-4 h-4 ml-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" />
            </svg>
          </a>
        </div>
      {/if}

      <!-- Tags -->
      {#if data.app.tags && data.app.tags.length > 0}
        <div class="mb-8">
          <h3 class="text-lg leading-6 font-medium text-gray-900 mb-3">Tags</h3>
          <div class="flex flex-wrap gap-2">
            {#each data.app.tags as tag}
              <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-gray-100 text-gray-700">
                {tag}
              </span>
            {/each}
          </div>
        </div>
      {/if}

      <!-- Notes -->
      {#if data.app.notes}
        <div class="mb-8">
          <h3 class="text-lg leading-6 font-medium text-gray-900 mb-3">Notes</h3>
          <p class="text-gray-700 whitespace-pre-wrap">{data.app.notes}</p>
        </div>
      {/if}

      <!-- Metadata -->
      <div class="border-t border-gray-200 pt-6">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm text-gray-500">
          <div>
            <span class="font-medium">Created:</span>
            {new Date(data.app.created_at).toLocaleDateString()}
          </div>
          <div>
            <span class="font-medium">Last Updated:</span>
            {new Date(data.app.updated_at).toLocaleDateString()}
          </div>
        </div>
      </div>
    </div>
  </div>
</div>
