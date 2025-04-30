export type ToastType = 'success' | 'error' | 'info';

export interface Toast {
  id: number;
  title: string;
  body?: string;
  type: ToastType;
  duration?: number;
}

let id = 0;

export const $state = {
  toasts: [] as Toast[],
  show(title: string, body: string = '', type: ToastType = 'info', duration = 3000) {
    const toast: Toast = { id: ++id, title, body, type, duration };
    $state.toasts = [...$state.toasts, toast];
    setTimeout(() => {
      $state.dismiss(toast.id);
    }, duration);
  },
  dismiss(id: number) {
    $state.toasts = $state.toasts.filter((t) => t.id !== id);
  }
};