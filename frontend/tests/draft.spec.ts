import { test, expect } from '@playwright/test'

test('draft editor loads', async ({ page }) => {
  await page.goto('http://localhost:3000/draft')
  await expect(page.locator('text=Draft Editor')).toBeVisible()
})