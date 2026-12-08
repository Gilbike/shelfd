import { api, apiRoute } from '$lib/api';
import { handleApiError, isApiError } from '$lib/api/error';
import type { CollectionDetailed } from '$lib/api/types';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, depends }) => {
	depends('data:collection');

	const collection = await api<CollectionDetailed>(apiRoute('collections.get', { id: params.cid }));
	if (isApiError(collection)) {
		handleApiError(collection);
		return { collection: {} as CollectionDetailed };
	}

	return { collection };
};
