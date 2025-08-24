<script lang="ts">
  import type { PageData } from './$types';
  import AppCard from '../lib/AppCard.svelte';
  
  export let data: PageData;
  
  let selectedStatus = '';
  
  $: filteredApps = selectedStatus 
    ? data.apps.filter(app => app.status === selectedStatus)
    : data.apps;
    
  const statusOptions = [
    { value: '', label: 'All Apps' },
    { value: 'idea', label: 'Ideas' },
    { value: 'in_progress', label: 'In Progress' },
    { value: 'completed', label: 'Completed' },
    { value: 'archived', label: 'Archived' }
  ];
  
  const getStatusCount = (status: string) => {
    if (!status) return data.apps.length;
    return data.apps.filter(app => app.status === status).length;
  };
</script>

<svelte:head>
  <title>Dashboard - Vibe Apps</title>
</svelte:head>

<div class="px-4 sm:px-0">
  <!-- Header -->
  <div class="md:flex md:items-center md:justify-between mb-8">
    <div class="flex-1 min-w-0">
      <h2 class="text-2xl font-bold leading-7 text-gray-900 sm:text-3xl sm:truncate">
        Your Vibe Apps
      </h2>
      <p class="mt-1 text-sm text-gray-500">
        Track your personal projects and their progress
      </p>
    </div>
  </div>

  <!-- Stats -->
  <div class="grid grid-cols-2 md:grid-cols-5 gap-4 mb-8">
    {#each statusOptions as option}
      <div class="bg-white p-4 rounded-lg shadow-sm border">
        <div class="text-2xl font-bold text-gray-900">
          {getStatusCount(option.value)}
        </div>
        <div class="text-sm text-gray-500">
          {option.label}
        </div>
      </div>
    {/each}
  </div>

  <!-- Filter -->
  <div class="mb-6">
    <label for="status-filter" class="block text-sm font-medium text-gray-700 mb-2">
      Filter by status
    </label>
    <select 
      id="status-filter"
      bind:value={selectedStatus}
      class="block w-full max-w-xs px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
    >
      {#each statusOptions as option}
        <option value={option.value}>{option.label}</option>
      {/each}
    </select>
  </div>

  <!-- Apps Grid -->
  {#if filteredApps.length === 0}
    <div class="text-center py-12">
      <div class="text-gray-400 text-lg mb-4">
        {selectedStatus ? `No ${selectedStatus.replace('_', ' ')} apps found` : 'No apps found'}
      </div>
      <a 
        href="/apps/new" 
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
      >
        Add Your First App
      </a>
    </div>
  {:else}
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      {#each filteredApps as app (app.id)}
        <AppCard {app} />
      {/each}
    </div>
  {/if}
</div>
