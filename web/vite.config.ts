import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
export default defineConfig({base:'./',plugins:[svelte(),tailwindcss()],build:{outDir:'../internal/gui/assets',emptyOutDir:true,target:'es2020'}});
