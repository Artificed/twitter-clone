import { writable } from 'svelte/store';
 
 export type ToastType = 'success' | 'error' | 'info';
 
 export interface Toast {
   id: number;
   title: string;
   body?: string;
   type: ToastType;
   duration?: number;
 }
 
 function createToastStore() {
   const { subscribe, update } = writable<Toast[]>([]);
   let id = 0;
 
   function show(title: string, body: string = '', type: ToastType = 'info', duration = 3000) {
     const toast: Toast = { id: ++id, title, body, type, duration };
     update((toasts) => [...toasts, toast]);
     setTimeout(() => {
       dismiss(toast.id);
     }, duration);
   }
 
   function dismiss(id: number) {
     update((toasts) => toasts.filter((t) => t.id !== id));
   }
 
   return { subscribe, show, dismiss };
 }
 
 export const toastStore = createToastStore();