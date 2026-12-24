/** The value now. Call it each time you need the value instead of keeping a copy. */
export function get(name: string): string | undefined

/**
 * Calls `fn` at once, then at each change. If `fn` throws or rejects, the change is refused:
 * the previous value comes back and the message is shown in Braise, without the value.
 * Returns a function that stops listening.
 */
export function on(name: string, fn: (value: string | undefined, name: string) => unknown): () => void
