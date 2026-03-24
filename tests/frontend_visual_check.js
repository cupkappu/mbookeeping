const fs = require('fs');
const path = require('path');

function loadPlaywright() {
  try {
    return require('playwright');
  } catch (error) {
    return require(path.resolve(__dirname, '../frontend/node_modules/playwright'));
  }
}

const { chromium, devices } = loadPlaywright();

const BASE_URL = process.env.BASE_URL || process.env.FRONTEND_BASE_URL || 'http://127.0.0.1:3000';
const UI_TIMEOUT = Number(process.env.UI_TIMEOUT_MS || 30000);
const SCREENSHOT_DIR = process.env.SCREENSHOT_DIR || path.resolve(__dirname, '../frontend/test-results', `visual-${Date.now()}`);

function log(message) {
  process.stdout.write(`${message}\n`);
}

const systemCurrency = 'HKD';
const systemIncomeCode = `4000-${systemCurrency}`;
const systemExpenseCode = `5000-${systemCurrency}`;
const systemIncomeLabel = `${systemIncomeCode} · Operating Income Control (${systemCurrency})`;

function normalizeSelectLabel(value) {
  return String(value || '').trim().toLowerCase();
}

function escapeRegExp(value) {
  return String(value).replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function ensureDir(target) {
  fs.mkdirSync(target, { recursive: true });
}

async function waitForPath(page, expected) {
  await page.waitForFunction(
    (targetPath) => window.location.pathname === targetPath || window.location.pathname.startsWith(`${targetPath}/`),
    expected,
    { timeout: UI_TIMEOUT }
  );
}

async function waitForAuthenticatedDashboard(page) {
  await page.waitForFunction(() => Boolean(window.localStorage.getItem('token')), { timeout: UI_TIMEOUT });
  if (!page.url().includes('/dashboard')) {
    await page.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
  }
  await waitForPath(page, '/dashboard');
  await page.getByRole('heading', { name: 'Dashboard' }).waitFor({ timeout: UI_TIMEOUT });
}

async function waitForSelectedLabel(select, expectedLabel) {
  const normalizedExpected = normalizeSelectLabel(expectedLabel);
  for (let attempt = 0; attempt < 40; attempt += 1) {
    const selectedText = await select.locator('.ant-select-selection-item').first().textContent().catch(() => '');
    const normalizedSelected = normalizeSelectLabel(selectedText);
    if (normalizedSelected === normalizedExpected || normalizedSelected.startsWith(`${normalizedExpected} (`)) {
      return;
    }
    await select.page().waitForTimeout(100);
  }

  throw new Error(`timed out waiting for select value "${expectedLabel}"`);
}

async function waitForIdle(page) {
  await page.waitForLoadState('networkidle', { timeout: UI_TIMEOUT });
}

async function capture(page, filePath) {
  ensureDir(path.dirname(filePath));
  await page.screenshot({ path: filePath, fullPage: true });
  log(`[SCREENSHOT] ${filePath}`);
}

async function waitForVisualReady(page, target) {
  if (target.role) {
    await page.getByRole(target.role, { name: target.name, exact: target.exact ?? true }).waitFor({ timeout: UI_TIMEOUT });
  } else if (target.text) {
    await page.getByText(target.text, { exact: target.exact ?? true }).waitFor({ timeout: UI_TIMEOUT });
  }

  if (target.selector) {
    await page.locator(target.selector).first().waitFor({ timeout: UI_TIMEOUT });
  }

  await page.waitForTimeout(target.delayMs || 400);
}

async function selectAntOption(page, container, index, label) {
  const select = container.locator('.ant-select').nth(index);
  const selectedText = await select.locator('.ant-select-selection-item').first().textContent().catch(() => '');
  const expectedLabel = normalizeSelectLabel(label);
  const normalizedSelected = normalizeSelectLabel(selectedText);
  if (normalizedSelected === expectedLabel || normalizedSelected.startsWith(`${expectedLabel} (`)) {
    return;
  }

  await select.click();
  const options = page.locator('.ant-select-dropdown:visible').last().locator('.ant-select-item-option-content');
  let option = options.filter({
    hasText: new RegExp(`^${escapeRegExp(label)}$`, 'i'),
  }).first();
  if ((await option.count()) === 0) {
    option = options.filter({
      hasText: new RegExp(`^${escapeRegExp(label)}(?:\\s|\\(|$)`, 'i'),
    }).first();
  }
  await option.click();
  await waitForSelectedLabel(select, label);
}

async function selectFormItemOption(page, container, labelText, optionText) {
  const label = container.locator('label').filter({
    hasText: new RegExp(`^${escapeRegExp(labelText)}$`, 'i'),
  }).first();
  await label.waitFor({ timeout: UI_TIMEOUT });

  const formItem = label.locator('xpath=ancestor::*[contains(@class, "ant-form-item")]').first();

  const select = formItem.locator('.ant-select').first();
  const selectedText = await select.locator('.ant-select-selection-item').first().textContent().catch(() => '');
  const expectedLabel = normalizeSelectLabel(optionText);
  const normalizedSelected = normalizeSelectLabel(selectedText);
  if (normalizedSelected === expectedLabel || normalizedSelected.startsWith(`${expectedLabel} (`)) {
    return;
  }

  await select.click();
  const dropdown = page.locator('.ant-select-dropdown:visible').last();
  let option = dropdown.locator('.ant-select-item-option-content').filter({
    hasText: new RegExp(`^${escapeRegExp(optionText)}$`, 'i'),
  }).first();
  if ((await option.count()) === 0) {
    option = dropdown.locator('.ant-select-item-option-content').filter({
      hasText: new RegExp(`^${escapeRegExp(optionText)}(?:\\s|\\(|$)`, 'i'),
    }).first();
  }
  await option.click();
  await waitForSelectedLabel(select, optionText);
}

async function createCategory(page, name, typeLabel) {
  await page.getByRole('button', { name: 'Add Category' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('Category name').fill(name);
  await selectAntOption(page, modal, 0, typeLabel);
  await modal.getByRole('button', { name: 'OK' }).click();
  await page.locator('.ant-tree').getByText(name, { exact: false }).first().waitFor({ timeout: UI_TIMEOUT });
}

async function createAccount(page, opts) {
  await page.getByRole('button', { name: 'Add Account' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('1001').fill(opts.code);
  await modal.getByPlaceholder('Cash').fill(opts.name);
  await selectAntOption(page, modal, 0, opts.type);
  await selectAntOption(page, modal, 1, opts.currency || 'HKD');
  await modal.getByRole('button', { name: 'Create Account' }).click();
  await page.getByText(opts.name, { exact: true }).waitFor({ timeout: UI_TIMEOUT });
}

async function createTransaction(page, opts) {
  await page.getByRole('button', { name: 'Add Transaction' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  if (opts.type && opts.type !== 'Expense') {
    await selectAntOption(page, modal, 0, opts.type);
  }
  if (opts.type === 'Transfer') {
    await modal.getByText('From Account', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await selectFormItemOption(page, modal, 'From Account', opts.fromAccount);
    await selectFormItemOption(page, modal, 'To Account', opts.toAccount);
  } else if (opts.type === 'Income') {
    await selectFormItemOption(page, modal, 'Category', opts.category);
    await selectFormItemOption(page, modal, 'Deposit To Account', opts.toAccount);
    if (opts.currency) {
      await selectFormItemOption(page, modal, 'Transaction Currency', opts.currency);
    }
  } else {
    await selectFormItemOption(page, modal, 'Category', opts.category);
    await selectFormItemOption(page, modal, 'Spend From Account', opts.fromAccount);
    if (opts.currency) {
      await selectFormItemOption(page, modal, 'Transaction Currency', opts.currency);
    }
  }
  const amountInputs = modal.locator('input[role="spinbutton"]');
  await amountInputs.nth(0).fill(String(opts.amount));
  if (opts.destinationAmount !== undefined && (await amountInputs.count()) > 1) {
    await amountInputs.nth(1).fill(String(opts.destinationAmount));
  } else if (opts.settlementAmount !== undefined && (await amountInputs.count()) > 1) {
    await amountInputs.nth(1).fill(String(opts.settlementAmount));
  }
  await modal.locator('textarea').fill(opts.description);
  await modal.getByRole('button', { name: 'Submit' }).click();
  await page.getByText(opts.description, { exact: true }).waitFor({ timeout: UI_TIMEOUT });
}

async function completeTransaction(page, description) {
  const row = page.locator('tr', { hasText: description }).first();
  await row.waitFor({ timeout: UI_TIMEOUT });
  await row.getByRole('button', { name: 'Complete' }).click();
  await row.getByText('COMPLETED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
}

async function createManualJournal(page, opts) {
  await page.getByRole('button', { name: 'Add Journal Entry' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('Manual bookkeeping adjustment').fill(opts.description);
  await selectFormItemOption(page, modal, 'Currency', opts.currency || 'HKD');
  await selectFormItemOption(page, modal, 'Account', opts.debitAccount);
  await selectFormItemOption(page, modal, 'Direction', 'Debit');
  await selectAntOption(page, modal, 3, opts.creditAccount);
  await selectAntOption(page, modal, 4, 'Credit');
  const amountInputs = modal.locator('input[role="spinbutton"]');
  await amountInputs.nth(0).fill(String(opts.amount));
  await amountInputs.nth(1).fill(String(opts.amount));
  await modal.getByRole('button', { name: 'Create Draft Entry' }).click();
  await page.getByText(opts.description, { exact: true }).waitFor({ timeout: UI_TIMEOUT });
}

async function postManualJournal(page, description) {
  const row = page.locator('tr', { hasText: description }).first();
  await row.waitFor({ timeout: UI_TIMEOUT });
  await row.getByRole('button', { name: 'Post Entry' }).click();
  await row.getByText('POSTED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
}

async function main() {
  const seed = Date.now();
  const email = `visual-${seed}@example.com`;
  const password = 'Aa12345678';
  const bootstrapAccountName = `Visual Cash ${seed}`;
  const fxSourceAccountName = `Visual USD Wallet ${seed}`;
  const bootstrapAccountCode = `2${String(seed).slice(-5)}`;
  const fxSourceAccountCode = `6${String(seed).slice(-5)}`;
  const bootstrapAccountLabel = `${bootstrapAccountCode} · ${bootstrapAccountName}`;
  const fxSourceAccountLabel = `${fxSourceAccountCode} · ${fxSourceAccountName}`;
  const bankAccountName = `Visual Bank ${seed}`;
  const bankAccountCode = `3${String(seed).slice(-5)}`;
  const bankAccountLabel = `${bankAccountCode} · ${bankAccountName}`;
  const expenseCategory = `Visual Expense ${seed}`;
  const incomeCategory = `Visual Income ${seed}`;
  const expenseDescription = `Visual Expense Tx ${seed}`;
  const incomeDescription = `Visual Income Tx ${seed}`;
  const transferDescription = `Visual Transfer Tx ${seed}`;
  const manualJournalDescription = `Visual Manual Journal ${seed}`;
  const desktopDir = path.join(SCREENSHOT_DIR, 'desktop');
  const mobileDir = path.join(SCREENSHOT_DIR, 'mobile');
  const reportPath = path.join(SCREENSHOT_DIR, 'report.json');
  const screenshots = [];
  const consoleErrors = [];

  ensureDir(desktopDir);
  ensureDir(mobileDir);

  const browser = await chromium.launch({ headless: true });

  try {
    log(`[CONFIG] BASE_URL=${BASE_URL}`);
    log(`[CONFIG] SCREENSHOT_DIR=${SCREENSHOT_DIR}`);
    const desktop = await browser.newContext({ viewport: { width: 1440, height: 1200 } });
    const page = await desktop.newPage();
    page.on('console', (msg) => {
      if (msg.type() === 'error') {
        consoleErrors.push(`desktop:${msg.type()}:${msg.text()}`);
      }
    });

    log('[VISUAL] login page');
    await page.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
    await waitForPath(page, '/login');
    let screenshotPath = path.join(desktopDir, '01-login.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] register and land on dashboard');
    await page.goto(`${BASE_URL}/register`, { waitUntil: 'networkidle' });
    await page.getByPlaceholder('Email').fill(email);
    await page.getByPlaceholder('Password (min 8 chars, A-Z, a-z, 0-9)').fill(password);
    await page.getByPlaceholder('Confirm Password').fill(password);
    await page.getByRole('button', { name: 'Sign Up' }).click();
    await waitForAuthenticatedDashboard(page);
    await waitForVisualReady(page, { text: 'Total Balance' });
    screenshotPath = path.join(desktopDir, '02-dashboard-initial.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] accounts bootstrap');
    await page.getByRole('menuitem', { name: 'Accounts' }).click();
    await page.getByRole('heading', { name: 'Accounts' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForIdle(page);
    await createAccount(page, { code: bootstrapAccountCode, name: bootstrapAccountName, type: 'Asset', currency: 'HKD' });
    await createAccount(page, { code: fxSourceAccountCode, name: fxSourceAccountName, type: 'Asset', currency: 'USD' });
    await createAccount(page, { code: bankAccountCode, name: bankAccountName, type: 'Asset', currency: 'HKD' });
    screenshotPath = path.join(desktopDir, '03-accounts-bootstrap.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] category management');
    await page.getByRole('menuitem', { name: 'Categories' }).click();
    await page.getByRole('heading', { name: 'Category Management' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForIdle(page);
    await createCategory(page, expenseCategory, 'Expense');
    await createCategory(page, incomeCategory, 'Income');
    screenshotPath = path.join(desktopDir, '04-categories.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] transaction flow with expense/income auto-posting and transfer create-complete semantics');
    await page.getByRole('menuitem', { name: 'Transactions' }).click();
    await page.getByRole('heading', { name: 'Transactions' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForIdle(page);
    await createTransaction(page, {
      type: 'Expense',
      category: expenseCategory,
      fromAccount: bootstrapAccountLabel,
      amount: 120,
      description: expenseDescription,
    });
    await completeTransaction(page, expenseDescription);
    await page.locator('tr', { hasText: expenseDescription }).first().getByText('JOURNAL POSTED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await createTransaction(page, {
      type: 'Income',
      category: incomeCategory,
      toAccount: bootstrapAccountLabel,
      amount: 500,
      description: incomeDescription,
    });
    await completeTransaction(page, incomeDescription);
    await page.locator('tr', { hasText: incomeDescription }).first().getByText('JOURNAL POSTED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await createTransaction(page, {
      type: 'Transfer',
      fromAccount: fxSourceAccountLabel,
      toAccount: bankAccountLabel,
      amount: 100,
      destinationAmount: 780,
      description: transferDescription,
    });
    await page.getByText('Transfer entries are created and completed in one step', { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    const transferRow = page.locator('tr', { hasText: transferDescription }).first();
    await transferRow.getByText('TRANSFER', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await transferRow.getByText('COMPLETED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await transferRow.getByText(fxSourceAccountLabel, { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    await transferRow.getByText(bankAccountLabel, { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    await transferRow.getByText('100.00 USD', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await Promise.race([
      transferRow.getByText('To 780.00 HKD', { exact: true }).waitFor({ timeout: UI_TIMEOUT }),
      transferRow.getByText('780.00 HKD', { exact: false }).waitFor({ timeout: UI_TIMEOUT }),
    ]);
    await transferRow.getByText('Completed on create with transfer auto-post semantics', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    screenshotPath = path.join(desktopDir, '05-transactions.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] accounts page');
    await page.getByRole('menuitem', { name: 'Accounts' }).click();
    await page.getByRole('heading', { name: 'Accounts' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForIdle(page);
    await page.locator('tr', { hasText: bootstrapAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: bankAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: systemIncomeCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: systemExpenseCode }).first().waitFor({ timeout: UI_TIMEOUT });
    screenshotPath = path.join(desktopDir, '06-accounts.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] journal page and manual entry');
    await page.getByRole('menuitem', { name: 'Journal' }).click();
    await page.getByRole('heading', { name: 'Journal' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForIdle(page);
    await page.locator('tr', { hasText: expenseDescription }).first().getByText('POSTED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await createManualJournal(page, {
      description: manualJournalDescription,
      debitAccount: bootstrapAccountLabel,
      creditAccount: systemIncomeLabel,
      amount: 40,
      currency: 'HKD',
    });
    await postManualJournal(page, manualJournalDescription);
    screenshotPath = path.join(desktopDir, '07-journal.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] trial balance page');
    await page.getByRole('menuitem', { name: 'Trial Balance' }).click();
    await page.getByRole('heading', { name: 'Trial Balance' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForIdle(page);
    await page.getByText('Debits and credits are balanced.', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: bootstrapAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: bankAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });
    screenshotPath = path.join(desktopDir, '08-trial-balance.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] reports page');
    await page.getByRole('menuitem', { name: 'Reports' }).click();
    await page.getByRole('heading', { name: 'Reports' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForIdle(page);
    await page.getByText('Expense by Category', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await waitForVisualReady(page, { text: expenseCategory });
    screenshotPath = path.join(desktopDir, '09-reports.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] settings page');
    await page.getByRole('menuitem', { name: 'Settings' }).click();
    await page.getByRole('heading', { name: 'Settings' }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByPlaceholder('Your name').fill('Visual Review User');
    await page.getByPlaceholder('e.g. HKD, USD, EUR').fill('HKD');
    await page.getByRole('button', { name: 'Save Changes' }).click();
    await page.getByText('Profile updated successfully').waitFor({ timeout: UI_TIMEOUT });
    screenshotPath = path.join(desktopDir, '10-settings.png');
    await capture(page, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] mobile dashboard');
    const storageState = await desktop.storageState();
    const mobile = await browser.newContext({
      ...devices['iPhone 13'],
      storageState,
    });
    const mobilePage = await mobile.newPage();
    mobilePage.on('console', (msg) => {
      if (msg.type() === 'error') {
        consoleErrors.push(`mobile:${msg.type()}:${msg.text()}`);
      }
    });

    await mobilePage.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
    await mobilePage.getByRole('heading', { name: 'Dashboard' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForVisualReady(mobilePage, { text: 'Total Balance' });
    screenshotPath = path.join(mobileDir, '11-mobile-dashboard.png');
    await capture(mobilePage, screenshotPath);
    screenshots.push(screenshotPath);

    log('[VISUAL] mobile transactions');
    await mobilePage.goto(`${BASE_URL}/dashboard/transactions`, { waitUntil: 'networkidle' });
    await mobilePage.getByRole('heading', { name: 'Transactions' }).waitFor({ timeout: UI_TIMEOUT });
    await waitForVisualReady(mobilePage, { text: expenseDescription });
    screenshotPath = path.join(mobileDir, '12-mobile-transactions.png');
    await capture(mobilePage, screenshotPath);
    screenshots.push(screenshotPath);

    await mobile.close();
    await desktop.close();

    const report = {
      base_url: BASE_URL,
      email,
      screenshots,
      console_errors: consoleErrors,
    };
    fs.writeFileSync(reportPath, JSON.stringify(report, null, 2));
    process.stdout.write(`${JSON.stringify(report, null, 2)}\n`);
  } finally {
    await browser.close();
  }
}

main().catch((error) => {
  console.error(`VISUAL CHECK FAILURE: ${error.stack || error.message}`);
  process.exit(1);
});
