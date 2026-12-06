import type { ErrorKeys } from '$lib/i18n/index.svelte';

export type ApiError = {
	status: number;
	code: string;
	message: string;
	details?: Record<string, unknown>;
};

export type ApiValidationError = {
	code: ErrorKeys;
	params?: Record<string, unknown>;
};

export type User = {
	id: number;
	username: string;
	display_name: string;
	created_at: string;
	updated_at: string;
};

export type Book = {
	id: number;
	title: string;
	authors: string[];
	pages: number;
	isbn?: string;
	cover_url?: string;
	published_year?: number;
	description?: string;
	shelf?: string;
	created_at: string;
	updated_at: string;
};

export type Collection = {
	id: string;
	name: string;
	created_at: string;
	updated_at: string;
};

export type CollectionDetailed = Collection & {
	books: Book[];
};

export type AuthResponse = {
	user: User;
};

export type UserCurrentResponse = User;

export type BookListResponse = {
	page: number;
	per_page: number;
	total_pages: number;
	total_books: number;
	data: Book[];
};

export type BookListForUserResponse = {
	total_books: number;
	data: Book[];
};

export type CollectionListForUserResponse = {
	total_count: number;
	data: Collection[];
};
