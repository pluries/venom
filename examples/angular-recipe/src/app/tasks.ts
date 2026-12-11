import { Component, computed, signal } from '@angular/core';

@Component({
  selector: 'app-tasks',
  template: `
    <h1>Tasks</h1>
    @if (loading()) {
      <p data-testid="loading">Loading tasks…</p>
    } @else {
      <label>New task <input data-testid="task-input" #box (keyup.enter)="add(box)"></label>
      <button type="button" data-testid="add-button" (click)="add(box)">Add</button>
      <p data-testid="count">{{ count() }}</p>
      <ul data-testid="list">
        @for (t of tasks(); track t) {
          <li data-testid="task">
            <span>{{ t }}</span>
            <button type="button" [attr.aria-label]="'Remove ' + t" (click)="remove(t)">Remove</button>
          </li>
        }
      </ul>
    }
  `,
})
export class Tasks {
  readonly loading = signal(true);
  readonly tasks = signal<string[]>([]);
  readonly count = computed(() => (this.tasks().length === 1 ? '1 task' : `${this.tasks().length} tasks`));

  constructor() {
    // the list arrives after a short delay, as it would from a service
    setTimeout(() => {
      this.tasks.set(['write the spec', 'check it in the browser']);
      this.loading.set(false);
    }, 900);
  }

  add(box: HTMLInputElement): void {
    const value = box.value.trim();
    if (value === '') {
      return;
    }
    this.tasks.update((list) => [...list, value]);
    box.value = '';
  }

  remove(task: string): void {
    this.tasks.update((list) => list.filter((t) => t !== task));
  }
}
