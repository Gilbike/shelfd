import { api, apiRoute } from '$lib/api';
import { handleApiError, isApiError } from '$lib/api/error';
import type { Collection } from '$lib/api/types';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, depends }) => {
	depends('data:collection');

	const collection = await api<Collection>(apiRoute('collections.get', { id: params.cid }));
	if (isApiError(collection)) {
		handleApiError(collection);
		return { metadata: {} as Collection };
	}

	return { metadata: collection };
};
