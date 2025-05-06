import { writable, derived } from 'svelte/store';
import type { NotificationWithSender } from './websocketStore';

export interface NotificationState {
    notifications: NotificationWithSender[];
    isLoading: boolean;
    error: string | null;
    unreadCount: number;
}

const initialState: NotificationState = {
    notifications: [],
    isLoading: true,
    error: null,
    unreadCount: 0,
};

const { subscribe, update, set } = writable<NotificationState>(initialState);

// Helper to sort notifications by date (newest first)
function sortNotifications(notifs: NotificationWithSender[]): NotificationWithSender[] {
    return notifs.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());
}

// Helper to calculate unread count
function calculateUnreadCount(notifs: NotificationWithSender[]): number {
    return notifs.filter(n => !n.is_read).length;
}

// --- Store Actions ---

function setNotifications(newNotifications: NotificationWithSender[]) {
    update(state => {
        const sorted = sortNotifications(newNotifications);
        return {
            ...state,
            notifications: sorted,
            isLoading: false,
            error: null,
            unreadCount: calculateUnreadCount(sorted),
        };
    });
}

function addNotification(notification: NotificationWithSender) {
    update(state => {
        // Avoid duplicates
        if (state.notifications.some(n => n.id === notification.id)) {
            return state;
        }
        const updatedNotifications = sortNotifications([notification, ...state.notifications]);
        return {
            ...state,
            notifications: updatedNotifications,
            unreadCount: calculateUnreadCount(updatedNotifications),
        };
    });
}

function markAsRead(notificationId: string) {
    update(state => {
        let changed = false;
        const updatedNotifications = state.notifications.map(n => {
            if (n.id === notificationId && !n.is_read) {
                changed = true;
                return { ...n, is_read: true };
            }
            return n;
        });

        if (!changed) return state; // No change needed

        return {
            ...state,
            notifications: updatedNotifications,
            unreadCount: calculateUnreadCount(updatedNotifications),
        };
    });
    // TODO: Add API call here to mark as read on the backend
    console.log(`Notification ${notificationId} marked as read locally.`);
}

function markAllAsRead() {
    update(state => {
        let changed = false;
        const updatedNotifications = state.notifications.map(n => {
            if (!n.is_read) {
                changed = true;
                return { ...n, is_read: true };
            }
            return n;
        });

        if (!changed) return state;

        return {
            ...state,
            notifications: updatedNotifications,
            unreadCount: 0,
        };
    });
    // TODO: Add API call here to mark all as read on the backend
    console.log("All notifications marked as read locally.");
}


function setLoading(loading: boolean) {
    update(state => ({ ...state, isLoading: loading }));
}

function setError(errorMessage: string | null) {
    update(state => ({ ...state, error: errorMessage, isLoading: false }));
}

// Export the store and actions
export const notificationStore = {
    subscribe,
    setNotifications,
    addNotification,
    markAsRead,
    markAllAsRead,
    setLoading,
    setError,
};

// Optional derived stores for convenience
export const notifications = derived(notificationStore, $store => $store.notifications);
export const isLoadingNotifications = derived(notificationStore, $store => $store.isLoading);
export const notificationError = derived(notificationStore, $store => $store.error);
export const unreadNotificationCount = derived(notificationStore, $store => $store.unreadCount);
