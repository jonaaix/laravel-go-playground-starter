import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';
import tailwindcss from "@tailwindcss/vite";
import vue from '@vitejs/plugin-vue';
import { fileURLToPath, URL } from 'node:url';
import watchBuild from './resources/js/vite/watch-build.js';

export default defineConfig(() => {
    return {
        plugins: [
            laravel({
                input: ['resources/css/app.css', 'resources/js/app.js', 'resources/js/panel.js'],
                refresh: ['resources/views/**'],
            }),
            tailwindcss(),
            vue(),
            watchBuild({
                stylesheets: ['resources/css/app.css'],
                sourceDirectories: ['resources/views', 'resources/js/shell', 'resources/js/shared', 'resources/js/pages'],
            }),
        ],
        optimizeDeps: {
            exclude: ['@cape-ui/cape-ui'],
        },
        build: {
            rolldownOptions: {
                experimental: {
                    incrementalBuild: true,
                },
            },
        },
        resolve: {
            alias: {
                '@shell': fileURLToPath(
                    new URL('./resources/js/shell', import.meta.url),
                ),
                '@shared': fileURLToPath(
                    new URL('./resources/js/shared', import.meta.url),
                ),
            },
        },
        server: {
            host: '0.0.0.0',
            port: 5179,
            origin: 'http://localhost:5179',
            cors: {
                origin: /^http:\/\/(localhost|127\.0\.0\.1)(:\d+)?$/,
            },
            hmr: {
                host: 'localhost',
            },
            watch: {
                ignored: ['**/storage/**'],
            },
        },
    };
});
