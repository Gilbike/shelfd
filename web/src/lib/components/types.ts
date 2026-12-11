import type { Snippet } from 'svelte';

export type SnippetProps = { props: Record<string, unknown> };
export type SnippetWithProps = Snippet<[SnippetProps]>;
