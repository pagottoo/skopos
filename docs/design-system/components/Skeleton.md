Placeholder blocks shown while a view loads for the first time.

**Consumer provides:** `rows` (default 3).

- Use only for the first load. A refresh keeps the previous content on screen; never swap loaded content for a skeleton.
- Blocks are `row-h` tall on `bg-300`, stacked with `sk-stack`. No shimmer animation.
- Screens do not use it directly: `QueryState` (`web/src/app/QueryState.tsx`) renders it for any query.
