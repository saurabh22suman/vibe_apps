import { api } from '../../../../lib/api.js';
import { error } from '@sveltejs/kit';

export async function load({ params }) {
  try {
    const app = await api.getApp(parseInt(params.id));
    return {
      app
    };
  } catch (err) {
    throw error(404, 'App not found');
  }
}
