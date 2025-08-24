import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ cookies, fetch }) => {
  try {
    // Get the auth token from cookies
    const authToken = cookies.get('auth-token');
    
    if (!authToken) {
      return {
        apps: []
      };
    }

    // Use SvelteKit's fetch which automatically handles cookies and relative URLs
    const apiUrl = 'http://backend:8080/api/apps';
    const response = await fetch(apiUrl, {
      headers: {
        'Cookie': `auth-token=${authToken}`
      }
    });

    if (!response.ok) {
      console.error('Failed to fetch apps:', response.status, response.statusText);
      return {
        apps: []
      };
    }

    const apps = await response.json();
    
    // Transform the data to handle SQL nullable types
    const transformedApps = apps.map((app: any) => ({
      ...app,
      idea: app.idea?.String || '',
      repo: app.repo?.String || '', 
      status: app.status?.String || 'idea',
      completion_percent: app.completion_percent?.Int32 || 0,
      notes: app.notes?.String || '',
      created_at: app.created_at?.Time || '',
      updated_at: app.updated_at?.Time || ''
    }));
    
    return {
      apps: transformedApps
    };
  } catch (error) {
    console.error('Failed to load apps:', error);
    return {
      apps: []
    };
  }
};
