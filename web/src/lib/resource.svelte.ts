import { onMount } from 'svelte';
import type { Resource } from '#lib/api.ts';

/**
 * Loads a resource when the component mounts, showing its last answer until the new one arrives.
 * `data` is undefined until there is an answer.
 */
export function useResource<T>(resource: Resource<T>) {
	let data = $state.raw(resource.last());
	let error = $state('');

	async function load() {
		try {
			data = await resource.get();
			error = '';
		} catch (e) {
			error = (e as Error).message;
		}
	}

	onMount(() => void load());

	return {
		get data() {
			return data;
		},
		get error() {
			return error;
		},
		load
	};
}
