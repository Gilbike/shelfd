import { api, apiRoute } from '$lib/api';
import { handleApiError, isApiError } from '$lib/api/error';
import type { BookListForUserResponse, CollectionListForUserResponse } from '$lib/api/types';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ depends }) => {
	depends('data:collections');

	const [books, collections] = await Promise.all([
		api<BookListForUserResponse>(apiRoute('user.books')),
		api<CollectionListForUserResponse>(apiRoute('user.collections'))
	]);

	if (isApiError(books)) {
		handleApiError(books);
		return { books: [], collections: [], metadata: { totalCollections: 0, totalBooks: 0 } };
	}

	if (isApiError(collections)) {
		handleApiError(collections);
		return { books: [], collections: [], metadata: { totalCollections: 0, totalBooks: 0 } };
	}

	return {
		books: books.data,
		collections: collections.data,
		metadata: {
			totalCollections: collections.total_count,
			totalBooks: books.total_books
		}
	};
};
