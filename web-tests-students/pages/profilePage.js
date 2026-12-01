import { BasePage } from './basePage.js';

export class ProfilePage extends BasePage {
  constructor(page) {
    super(page);
    this.email = page
      .locator('span.text-gray-600', { hasText: 'Email:' })
      .locator('xpath=following-sibling::span');
  }
}
