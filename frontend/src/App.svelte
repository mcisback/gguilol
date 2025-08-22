<script>
// @ts-nocheck

  let todos = [];
  let newTodo = "";

  async function loadTodos() {
    todos = (await window.listTodos()) ?? []
  }

  async function addTodo() {
    if (newTodo.trim()) {
      const t = await window.addTodo(newTodo);
      todos = [...todos, t];
      newTodo = "";
    }
  }

  async function toggle(todo) {
    const updated = await window.toggleTodo(todo.id, !todo.done);
    todos = todos.map(t => t.id === updated.id ? updated : t);
  }

  async function remove(todo) {
    await window.deleteTodo(todo.id);
    todos = todos.filter(t => t.id !== todo.id);
  }

  loadTodos();
</script>

<main>
  <h1>📝 Todos</h1>

  <input
    placeholder="What needs to be done?"
    bind:value={newTodo}
    on:keydown={(e) => e.key === "Enter" && addTodo()}
  />
  <button on:click={addTodo}>Add</button>

  {#if todos.length > 0}
    <ul>
      {#each todos as todo (todo.id)}
        <li>
          <input type="checkbox" checked={todo.done} on:change={() => toggle(todo)} />
          <span style="text-decoration: {todo.done ? 'line-through' : 'none'}">
            {todo.text}
          </span>
          <button on:click={() => remove(todo)}>❌</button>
        </li>
      {/each}
    </ul>
  {:else}
    <p>No Todos</p>
  {/if}
</main>
