import { Routes } from '@angular/router';
import { Tasks } from './tasks';
import { About } from './about';

export const routes: Routes = [
  { path: '', pathMatch: 'full', redirectTo: 'tasks' },
  { path: 'tasks', component: Tasks, title: 'Tasks' },
  { path: 'about', component: About, title: 'About' },
];
