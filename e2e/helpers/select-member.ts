import { expect, type Page } from '@playwright/test';

export const selectMember = async (page: Page, label: string, name: string) => {
  const field = page.getByRole('combobox', { name: label, exact: true });
  await field.fill(name);
  await page.getByRole('option').filter({ has: page.getByText(name, { exact: true }) }).click();
  await field.press('Escape');
  await expect(field).toHaveAttribute('aria-expanded', 'false');
};
