<script lang="ts">
  import type { TodoItem } from "../../core/types";
  import Icon from "../../core/ui/Icon.svelte";

  let { todos }: { todos: TodoItem[] } = $props();
  const done = $derived(todos.filter((t) => t.status === "completed").length);
</script>

<div class="todos">
  <div class="head faint">To-do · {done}/{todos.length} done</div>
  {#each todos as t, i (i)}
    <div class="item" class:done={t.status === "completed"} class:now={t.status === "in_progress"}>
      <span class="mark"><Icon name={t.status === "completed" ? "todo-done" : t.status === "in_progress" ? "todo-doing" : "todo-open"} size={13} /></span>
      <span class="text">{t.text}</span>
    </div>
  {/each}
</div>

<style>
  .todos { border: 1px solid var(--border); border-radius: var(--radius); padding: 5px 9px; margin: 4px 0; font-size: 13px; }
  .head { font-size: 11px; margin-bottom: 3px; }
  .item { display: flex; gap: 7px; align-items: flex-start; padding: 1px 0; }
  .mark { flex: none; display: flex; padding-top: 2px; color: var(--text-3); }
  .now .mark { color: var(--accent); }
  .now .text { color: var(--text); }
  .done .text { color: var(--text-3); text-decoration: line-through; }
  .done .mark { color: var(--success); }
</style>
