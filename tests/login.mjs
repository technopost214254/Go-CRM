import { chromium } from 'playwright-core'
import assert from 'node:assert/strict'

const browser = await chromium.launch({ channel: 'chrome' })
try {
  const page = await browser.newPage({ viewport: { width: 390, height: 844 } })
  page.setDefaultTimeout(5000)
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('http://127.0.0.1:8080/admin/dashboard')
  await page.waitForURL('**/admin/login')
  assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
  await page.getByRole('button', { name: 'Show password' }).click()
  assert.equal(await page.locator('#password').getAttribute('type'), 'text')
  await page.getByRole('button', { name: 'Hide password' }).click()
  assert.equal(await page.locator('#password').getAttribute('type'), 'password')
  await page.getByText('Forgot password?').click()
  await page.getByText('Back to sign in').click()
  await page.setViewportSize({ width: 1200, height: 820 })
  await page.getByRole('button', { name: 'Sign In' }).click()
  assert(await page.locator('#email').evaluate(el => el.validity.valueMissing))
  await page.locator('#email').fill('ui-check@example.invalid')
  await page.locator('#password').fill('synthetic-test-value')
  await page.getByRole('button', { name: 'Sign In' }).click()
  await page.getByRole('alert').waitFor()
  assert.match(await page.getByRole('alert').textContent(), /credentials do not match/)
  assert.equal(await page.locator('#email').inputValue(), 'ui-check@example.invalid')
  assert.equal(await page.locator('#password').inputValue(), '')
  const fallback = await browser.newPage({ javaScriptEnabled: false })
  await fallback.goto('http://127.0.0.1:8080/admin/login')
  assert(await fallback.getByRole('button', { name: 'Sign In' }).isVisible())
  assert(await fallback.locator('input[name="_token"]').inputValue())
  assert.deepEqual(errors, [])
  console.log('Admin guest redirects, responsive layout, password toggle and required fields passed.')
} finally {
  await browser.close()
}
