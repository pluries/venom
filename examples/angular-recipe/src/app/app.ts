import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

@Component({
  selector: 'app-root',
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  template: `
    <nav aria-label="Main">
      <a routerLink="/tasks" routerLinkActive="active">Tasks</a>
      <a routerLink="/about" routerLinkActive="active">About</a>
    </nav>
    <main><router-outlet /></main>
  `,
})
export class App {}
