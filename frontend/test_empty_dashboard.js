const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch();
  const context = await browser.newContext();
  const page = await context.newPage();
  
  const timestamp = Date.now();
  const email = `test${timestamp}@example.com`;
  const password = 'TestPass123!';
  
  console.log('1. Registering new user:', email);
  
  // Register
  await page.goto('http://localhost:3000/register');
  await page.fill('input[type="email"]', email);
  await page.fill('input[type="password"]', password);
  await page.fill('input[name="confirmPassword"]', password);
  await page.click('button[type="submit"]');
  
  await page.waitForURL('**/login**', { timeout: 10000 });
  console.log('2. Registration successful, redirected to login');
  
  // Login
  await page.fill('input[type="email"]', email);
  await page.fill('input[type="password"]', password);
  await page.click('button[type="submit"]');
  
  await page.waitForURL('**/dashboard**', { timeout: 10000 });
  console.log('3. Login successful, redirected to dashboard');
  
  // Check dashboard content
  await page.waitForTimeout(2000);
  
  // Check for "No transactions yet" text
  const noTransactions = await page.locator('text=No transactions yet').isVisible();
  console.log('4. Dashboard shows "No transactions yet":', noTransactions);
  
  // Check if cards show zero values
  const pageContent = await page.content();
  const hasZeroBalance = pageContent.includes('0.00 HKD') || pageContent.includes('0 HKD');
  console.log('5. Dashboard shows zero balance:', hasZeroBalance);
  
  if (noTransactions && hasZeroBalance) {
    console.log('\n✓ SUCCESS: New user sees empty dashboard (no mock data!)');
  } else {
    console.log('\n✗ FAIL: Dashboard may still show mock data');
  }
  
  await browser.close();
})();
