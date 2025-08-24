<script lang="ts">
  import { goto } from '$app/navigation';
  import { api } from '../../../../lib/api.js';
  import type { PageData } from './$types';
  
  export let data: PageData;
  
  let form = {
    name: data.app.name,
    idea: data.app.idea || '',
    repo: data.app.repo || '',
    status: data.app.status,
    completion_percent: data.app.completion_percent,
    tags: data.app.tags ? data.app.tags.join(', ') : '',
    notes: data.app.notes || ''
  };
  
  let loading = false;
  let error = '';
  
  const handleSubmit = async () => {
    if (!form.name.trim()) {
      error = 'App name is required';
      return;
    }
    
    loading = true;
    error = '';
    
    try {
      const tagsArray = form.tags
        .split(',')
        .map(tag => tag.trim())
        .filter(tag => tag.length > 0);
      
      await api.updateApp(data.app.id, {
        name: form.name,
        idea: form.idea || undefined,
        repo: form.repo || undefined,
        status: form.status,
        completion_percent: form.completion_percent,
        tags: tagsArray,
        notes: form.notes || undefined
      });
      
      goto(`/apps/${data.app.id}`);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to update app';
    } finally {
      loading = false;
    }
  };
</script>

<svelte:head>
  <title>Edit {data.app.name} - Vibe Apps</title>
</svelte:head>

<div class="max-w-2xl mx-auto px-4 sm:px-0">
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
            <a href="/apps/{data.app.id}" class="ml-4 text-sm font-medium text-gray-500 hover:text-gray-700">
              {data.app.name}
            </a>
          </div>
        </li>
        <li>
          <div class="flex items-center">
            <svg class="flex-shrink-0 h-4 w-4 text-gray-400" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clip-rule="evenodd" />
            </svg>
            <span class="ml-4 text-sm font-medium text-gray-500">Edit</span>
          </div>
        </li>
      </ol>
    </nav>
    
    <h1 class="text-2xl font-bold text-gray-900">Edit App</h1>
    <p class="mt-1 text-sm text-gray-600">
      Update your project details
    </p>
  </div>

  <form on:submit|preventDefault={handleSubmit} class="space-y-6">
    <!-- Name -->
    <div>
      <label for="name" class="block text-sm font-medium text-gray-700 mb-1">
        App Name *
      </label>
      <input
        type="text"
        id="name"
        bind:value={form.name}
        required
        class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
        placeholder="Enter app name"
      />
    </div>

    <!-- Idea -->
    <div>
      <label for="idea" class="block text-sm font-medium text-gray-700 mb-1">
        Business Idea
      </label>
      <textarea
        id="idea"
        bind:value={form.idea}
        rows="3"
        class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
        placeholder="Describe your app idea..."
      ></textarea>
    </div>

    <!-- Repo -->
    <div>
      <label for="repo" class="block text-sm font-medium text-gray-700 mb-1">
        GitHub Repository
      </label>
      <input
        type="url"
        id="repo"
        bind:value={form.repo}
        class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
        placeholder="https://github.com/username/repo"
      />
    </div>

    <!-- Status and Completion -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div>
        <label for="status" class="block text-sm font-medium text-gray-700 mb-1">
          Status
        </label>
        <select
          id="status"
          bind:value={form.status}
          class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
        >
          <option value="idea">Idea</option>
          <option value="in_progress">In Progress</option>
          <option value="completed">Completed</option>
          <option value="archived">Archived</option>
        </select>
      </div>

      <div>
        <label for="completion" class="block text-sm font-medium text-gray-700 mb-1">
          Completion ({form.completion_percent}%)
        </label>
        <input
          type="range"
          id="completion"
          bind:value={form.completion_percent}
          min="0"
          max="100"
          step="5"
          class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer"
        />
      </div>
    </div>

    <!-- Tags -->
    <div>
      <label for="tags" class="block text-sm font-medium text-gray-700 mb-1">
        Tags
      </label>
      <input
        type="text"
        id="tags"
        bind:value={form.tags}
        class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
        placeholder="web, mobile, ai, productivity (comma-separated)"
      />
      <p class="mt-1 text-sm text-gray-500">
        Enter tags separated by commas
      </p>
    </div>

    <!-- Notes -->
    <div>
      <label for="notes" class="block text-sm font-medium text-gray-700 mb-1">
        Notes
      </label>
      <textarea
        id="notes"
        bind:value={form.notes}
        rows="4"
        class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500"
        placeholder="Additional notes about the project..."
      ></textarea>
    </div>

    <!-- Error Message -->
    {#if error}
      <div class="rounded-md bg-red-50 p-4">
        <div class="text-sm text-red-700">
          {error}
        </div>
      </div>
    {/if}

    <!-- Actions -->
    <div class="flex justify-end space-x-3 pt-6 border-t border-gray-200">
      <a
        href="/apps/{data.app.id}"
        class="px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
      >
        Cancel
      </a>
      <button
        type="submit"
        disabled={loading}
        class="px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {loading ? 'Updating...' : 'Update App'}
      </button>
    </div>
  </form>
</div>
