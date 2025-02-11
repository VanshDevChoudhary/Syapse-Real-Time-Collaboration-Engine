/** @type {import('tailwindcss').Config} */
export default {
	content: ['./src/**/*.{html,js,svelte,ts}'],
	darkMode: 'class',
	theme: {
		extend: {
			colors: {
				espresso: {
					950: '#0A0908',
					900: '#12100E',
					800: '#1C1917',
					700: '#2E2A27',
					600: '#44403C',
					500: '#78716C',
					400: '#A8A29E',
					300: '#D6D3D1',
					200: '#E7E5E4',
					100: '#F5F5F4',
				},
				amber: {
					DEFAULT: '#ec9c13',
					hover: '#d48b0f',
					glow: 'rgba(236, 156, 19, 0.15)',
				},
			},
			fontFamily: {
				sans: ['Inter', 'system-ui', 'sans-serif'],
				serif: ['Playfair Display', 'Georgia', 'serif'],
			},
			borderRadius: {
				DEFAULT: '4px',
			},
			animation: {
				'fade-in': 'fadeIn 0.6s ease-out',
				'slide-up': 'slideUp 0.5s ease-out',
				'pulse-slow': 'pulse 3s ease-in-out infinite',
			},
			keyframes: {
				fadeIn: {
					'0%': { opacity: '0' },
					'100%': { opacity: '1' },
				},
				slideUp: {
					'0%': { opacity: '0', transform: 'translateY(20px)' },
					'100%': { opacity: '1', transform: 'translateY(0)' },
				},
			},
		},
	},
	plugins: [],
};
