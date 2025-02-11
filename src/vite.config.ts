import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

const apiTarget = process.env.API_URL || 'http://localhost:8080';
const wsTarget = apiTarget.replace(/^http/, 'ws');

export default defineConfig({
	plugins: [sveltekit()],
	server: {
		proxy: {
			'/api': {
				target: apiTarget,
				changeOrigin: true,
			},
			'/ws': {
				target: wsTarget,
				ws: true,
			},
		},
	},
});
