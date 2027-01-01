/** Joins classes, ignoring those that do not apply. */
export const cx = (...c: (string | false | undefined)[]) => c.filter(Boolean).join(' ');
