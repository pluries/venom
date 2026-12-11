import { Component } from '@angular/core';

@Component({
  selector: 'app-about',
  template: `
    <h1>About</h1>
    <p data-testid="about-text">A small single-page app used to show a Venom recipe.</p>
  `,
})
export class About {}
