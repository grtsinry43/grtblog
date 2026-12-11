import { getApi } from '#lib/shared/clients/api.ts';
import type { GlobalNotificationItem } from '#lib/features/global-notification/types.ts';

export function fetchActiveGlobalNotifications(svelteFetch?: typeof fetch) {
	return getApi(svelteFetch)<GlobalNotificationItem[]>('/public/global-notifications');
}
