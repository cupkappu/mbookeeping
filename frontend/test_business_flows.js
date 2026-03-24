const fs = require('fs');
const path = require('path');
const { chromium } = require('playwright');

const BASE_URL = process.env.FRONTEND_BASE_URL || process.env.BASE_URL || 'http://127.0.0.1:3000';
const OUTPUT_DIR = path.join(__dirname, 'test-results');
const OUTPUT_FILE = path.join(OUTPUT_DIR, 'business-flow-results.json');
const UI_TIMEOUT = 30000;
const ROUTE_TIMEOUT = 40000;

const seed = Date.now();
const email = `playwright.${seed}@example.com`;
const initialPassword = 'TestPass123!';
const updatedPassword = 'UpdatedPass123!';
const categoryName = `PW Expense ${seed}`;
const incomeCategoryName = `PW Income ${seed}`;
const expenseDescription = `PW expense ${seed}`;
const incomeDescription = `PW income ${seed}`;
const pendingDeleteDescription = `PW delete ${seed}`;
const displayName = `PW User ${seed}`;
const bootstrapAccountName = `PW Bootstrap Cash ${seed}`;
const fxSourceAccountName = `PW USD Wallet ${seed}`;
const bankAccountName = `PW Transfer Bank ${seed}`;
const cashAccountName = `PW Cash ${seed}`;
const incomeAccountName = `PW Income ${seed}`;
const expenseAccountName = `PW Expense Account ${seed}`;
const renamedExpenseAccountName = `PW Expense Account ${seed} Updated`;
const journalDescription = `PW journal ${seed}`;
const transferDescription = `PW transfer ${seed}`;
const bootstrapAccountCode = `2${String(seed).slice(-5)}`;
const fxSourceAccountCode = `6${String(seed).slice(-5)}`;
const bankAccountCode = `3${String(seed).slice(-5)}`;
const cashAccountCode = `1${String(seed).slice(-5)}`;
const incomeAccountCode = `4${String(seed).slice(-5)}`;
const expenseAccountCode = `5${String(seed).slice(-5)}`;
const bootstrapAccountLabel = `${bootstrapAccountCode} · ${bootstrapAccountName}`;
const fxSourceAccountLabel = `${fxSourceAccountCode} · ${fxSourceAccountName}`;
const bankAccountLabel = `${bankAccountCode} · ${bankAccountName}`;
const systemCurrency = 'HKD';
const systemIncomeCode = `4000-${systemCurrency}`;
const systemExpenseCode = `5000-${systemCurrency}`;

const results = [];

function record(name, status, details) {
  results.push({ name, status, details });
  const marker = status === 'passed' ? 'PASS' : status === 'failed' ? 'FAIL' : 'SKIP';
  console.log(`[${marker}] ${name}: ${details}`);
}

function normalizeSelectLabel(value) {
  return String(value || '').trim().toLowerCase();
}

function escapeRegExp(value) {
  return String(value).replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

async function saveResults() {
  fs.mkdirSync(OUTPUT_DIR, { recursive: true });
  fs.writeFileSync(OUTPUT_FILE, JSON.stringify(results, null, 2));
}

async function waitForToast(page, text) {
  const matcher = new RegExp(escapeRegExp(text), 'i');
  const deadline = Date.now() + UI_TIMEOUT;

  while (Date.now() < deadline) {
    const notice = page.locator('.ant-message-notice-content:visible').filter({
      hasText: matcher,
    }).first();

    if ((await notice.count()) > 0) {
      await notice.waitFor({ state: 'visible', timeout: 1000 });
      return;
    }

    await page.waitForTimeout(100);
  }

  throw new Error(`timed out waiting for toast: ${text}`);
}

async function waitForRoute(page, pathname) {
  await page.waitForFunction(
    (targetPath) => window.location.pathname === targetPath || window.location.pathname.startsWith(`${targetPath}/`),
    pathname,
    { timeout: ROUTE_TIMEOUT }
  );
}

async function waitForAuthenticatedDashboard(page) {
  await page.waitForFunction(() => Boolean(window.localStorage.getItem('token')), { timeout: ROUTE_TIMEOUT });
  if (!page.url().includes('/dashboard')) {
    await page.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
  }
  await waitForRoute(page, '/dashboard');
  await page.getByRole('heading', { name: 'Dashboard' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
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

async function openSettingsDangerZone(page) {
  await page.goto(`${BASE_URL}/dashboard/settings`, { waitUntil: 'networkidle' });
  await page.getByRole('tab', { name: 'Danger Zone' }).click();
}

async function fillSelectInFormItem(page, labelText, optionText) {
  const label = page.locator('label').filter({
    hasText: new RegExp(`^${escapeRegExp(labelText)}$`, 'i'),
  }).first();
  await label.waitFor({ timeout: UI_TIMEOUT });

  const formItem = label.locator('xpath=ancestor::*[contains(@class, "ant-form-item")]').first();

  const select = formItem.locator('.ant-select').first();
  const selectedText = await select.locator('.ant-select-selection-item').first().textContent().catch(() => '');
  const normalizedSelected = normalizeSelectLabel(selectedText);
  const normalizedExpected = normalizeSelectLabel(optionText);
  if (normalizedSelected === normalizedExpected || normalizedSelected.startsWith(`${normalizedExpected} (`)) {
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

async function selectAntOption(page, container, index, label) {
  const select = container.locator('.ant-select').nth(index);
  const selectedText = await select.locator('.ant-select-selection-item').first().textContent().catch(() => '');
  const normalizedSelected = normalizeSelectLabel(selectedText);
  const normalizedExpected = normalizeSelectLabel(label);
  if (normalizedSelected === normalizedExpected || normalizedSelected.startsWith(`${normalizedExpected} (`)) {
    return;
  }

  await select.click();
  const dropdown = page.locator('.ant-select-dropdown:visible').last();
  let option = dropdown.locator('.ant-select-item-option-content').filter({
    hasText: new RegExp(`^${escapeRegExp(label)}$`, 'i'),
  }).first();
  if ((await option.count()) === 0) {
    option = dropdown.locator('.ant-select-item-option-content').filter({
      hasText: new RegExp(`^${escapeRegExp(label)}(?:\\s|\\(|$)`, 'i'),
    }).first();
  }
  await option.click();
  await waitForSelectedLabel(select, label);
}

async function confirmVisiblePopconfirm(page, label = 'Delete') {
  const popconfirm = page.locator('.ant-popconfirm:visible').last();
  const button = popconfirm.getByRole('button', { name: label, exact: true });
  await button.evaluate((element) => element.click());
}

async function waitForTableRowWithRefresh(page, text, timeout = 60000) {
  const deadline = Date.now() + timeout;
  let lastError;

  while (Date.now() < deadline) {
    const remaining = Math.max(1000, Math.min(5000, deadline - Date.now()));

    try {
      await page.locator('tr', { hasText: text }).first().waitFor({ state: 'visible', timeout: remaining });
      return;
    } catch (error) {
      lastError = error;
      await page.reload({ waitUntil: 'networkidle' });
    }
  }

  throw lastError || new Error(`timed out waiting for row containing ${text}`);
}

async function createAccount(page, opts) {
  await page.getByRole('button', { name: 'Add Account' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('1001').fill(opts.code);
  await modal.getByPlaceholder('Cash').fill(opts.name);
  await selectAntOption(page, modal, 0, opts.type);
  await selectAntOption(page, modal, 1, opts.currency || 'HKD');
  await modal.getByRole('button', { name: 'Create Account' }).click();
  await waitForToast(page, 'Account created');
  await page.getByText(opts.name, { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
}

async function editAccount(page, currentName, opts) {
  const row = page.locator('tr', { hasText: currentName }).first();
  await row.waitFor({ state: 'visible', timeout: UI_TIMEOUT });
  await row.getByRole('button', { name: 'Edit' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('Cash').fill(opts.name);
  await selectAntOption(page, modal, 0, opts.status);
  await modal.getByRole('button', { name: 'Save Changes' }).click();
  await waitForToast(page, 'Account updated');
  await page.getByText(opts.name, { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
}

async function createJournalEntry(page, opts) {
  await page.getByRole('button', { name: 'Add Journal Entry' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('Manual bookkeeping adjustment').fill(opts.description);
  await fillSelectInFormItem(page, 'Currency', opts.currency || 'HKD');
  await fillSelectInFormItem(page, 'Account', opts.debitAccount);
  await fillSelectInFormItem(page, 'Direction', 'Debit');
  await selectAntOption(page, modal, 3, opts.creditAccount);
  await selectAntOption(page, modal, 4, 'Credit');
  const amountInputs = modal.locator('input[role="spinbutton"]');
  await amountInputs.nth(0).fill(String(opts.amount));
  await amountInputs.nth(1).fill(String(opts.amount));
  await modal.getByRole('button', { name: 'Create Draft Entry' }).click();
  await waitForToast(page, 'Draft journal entry created');
  await page.getByText(opts.description, { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
}

async function runFlow(name, fn) {
  try {
    await fn();
    record(name, 'passed', 'completed');
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    record(name, 'failed', message);
  }
}

async function main() {
  const browser = await chromium.launch({ headless: true });
  let primaryContext;
  let primaryPage;

  try {
    console.log(`[CONFIG] BASE_URL=${BASE_URL}`);
    await runFlow('register', async () => {
      primaryContext = await browser.newContext();
      primaryPage = await primaryContext.newPage();
      await primaryPage.goto(`${BASE_URL}/register`, { waitUntil: 'networkidle' });
      await primaryPage.getByPlaceholder('Email').fill(email);
      await primaryPage.getByPlaceholder('Password (min 8 chars, A-Z, a-z, 0-9)').fill(initialPassword);
      await primaryPage.getByPlaceholder('Confirm Password').fill(initialPassword);
      await primaryPage.getByRole('button', { name: 'Sign Up' }).click();
      await waitForAuthenticatedDashboard(primaryPage);
      const token = await primaryPage.evaluate(() => window.localStorage.getItem('token'));
      if (!token) {
        throw new Error('token not stored after registration');
      }
    });

    await runFlow('login', async () => {
      if (!primaryContext) {
        throw new Error('register flow failed, login not attempted');
      }

      let loginContext;
      try {
        loginContext = await browser.newContext();
        const loginPage = await loginContext.newPage();
        await loginPage.goto(`${BASE_URL}/login`, { waitUntil: 'networkidle' });
        await loginPage.getByPlaceholder('Email').fill(email);
        await loginPage.getByPlaceholder('Password').fill(initialPassword);
        await loginPage.getByRole('button', { name: 'Sign In' }).click();
        await waitForAuthenticatedDashboard(loginPage);
        await primaryContext.close();
        primaryContext = loginContext;
        primaryPage = loginPage;
      } catch (error) {
        if (loginContext) {
          await loginContext.close();
        }
        throw error;
      }
    });

    await runFlow('dashboard', async () => {
      if (!primaryPage) {
        throw new Error('login flow failed, dashboard not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Dashboard' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByText('Completing supported transactions now updates both reports and the ledger.', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
    });

    await runFlow('category_create', async () => {
      if (!primaryPage) {
        throw new Error('login flow failed, category creation not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/categories`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Category Management' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByRole('button', { name: 'Add Category' }).click();
      await primaryPage.getByPlaceholder('Category name').fill(categoryName);
      await fillSelectInFormItem(primaryPage, 'Type', 'Expense');
      await primaryPage.getByRole('button', { name: 'OK' }).click();
      await primaryPage.locator('.ant-tree').getByText(categoryName, { exact: false }).first().waitFor({ state: 'visible', timeout: UI_TIMEOUT });

      await primaryPage.getByRole('button', { name: 'Add Category' }).click();
      await primaryPage.getByPlaceholder('Category name').fill(incomeCategoryName);
      await fillSelectInFormItem(primaryPage, 'Type', 'Income');
      await primaryPage.getByRole('button', { name: 'OK' }).click();
      await primaryPage.locator('.ant-tree').getByText(incomeCategoryName, { exact: false }).first().waitFor({ state: 'visible', timeout: UI_TIMEOUT });
    });

    await runFlow('account_bootstrap', async () => {
      if (!primaryPage) {
        throw new Error('login flow failed, account bootstrap not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/accounts`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Accounts' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await createAccount(primaryPage, { code: bootstrapAccountCode, name: bootstrapAccountName, type: 'Asset', currency: 'HKD' });
      await createAccount(primaryPage, { code: fxSourceAccountCode, name: fxSourceAccountName, type: 'Asset', currency: 'USD' });
      await createAccount(primaryPage, { code: bankAccountCode, name: bankAccountName, type: 'Asset', currency: 'HKD' });
    });

    await runFlow('transaction_create_complete_display', async () => {
      if (!primaryPage) {
        throw new Error('login flow failed, transaction flow not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/transactions`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Transactions' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByRole('button', { name: 'Add Transaction' }).click();
      const expenseModal = primaryPage.locator('.ant-modal:visible').last();
      await fillSelectInFormItem(primaryPage, 'Type', 'Expense');
      await fillSelectInFormItem(primaryPage, 'Category', categoryName);
      await fillSelectInFormItem(primaryPage, 'Spend From Account', bootstrapAccountLabel);
      await expenseModal.locator('input[role="spinbutton"]').first().fill('123.45');
      await expenseModal.locator('textarea').fill(expenseDescription);
      await expenseModal.getByRole('button', { name: 'Submit' }).click();
      await waitForToast(primaryPage, 'Transaction created. Complete it to sync reports and journal posting.');
      const row = primaryPage.locator('tr', { hasText: expenseDescription }).first();
      await row.waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByText('Expense and income entries require an explicit settlement account', { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await row.getByText(bootstrapAccountLabel, { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await row.getByRole('button', { name: 'Complete' }).click();
      await row.getByText('COMPLETED', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await row.getByText('JOURNAL POSTED', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });

      await primaryPage.getByRole('button', { name: 'Add Transaction' }).click();
      const incomeModal = primaryPage.locator('.ant-modal:visible').last();
      await fillSelectInFormItem(primaryPage, 'Type', 'Income');
      await fillSelectInFormItem(primaryPage, 'Category', incomeCategoryName);
      await fillSelectInFormItem(primaryPage, 'Deposit To Account', bootstrapAccountLabel);
      await incomeModal.locator('input[role="spinbutton"]').first().fill('456.78');
      await incomeModal.locator('textarea').fill(incomeDescription);
      await incomeModal.getByRole('button', { name: 'Submit' }).click();
      await waitForToast(primaryPage, 'Transaction created. Complete it to sync reports and journal posting.');
      const incomeRow = primaryPage.locator('tr', { hasText: incomeDescription }).first();
      await incomeRow.waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await incomeRow.getByText(bootstrapAccountLabel, { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await incomeRow.getByRole('button', { name: 'Complete' }).click();
      await incomeRow.getByText('COMPLETED', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await incomeRow.getByText('JOURNAL POSTED', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });

      await primaryPage.getByText('Transfer entries are created and completed in one step', { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByRole('button', { name: 'Add Transaction' }).click();
      await fillSelectInFormItem(primaryPage, 'Type', 'Transfer');
      await fillSelectInFormItem(primaryPage, 'From Account', fxSourceAccountLabel);
      await fillSelectInFormItem(primaryPage, 'To Account', bankAccountLabel);
      const transferAmounts = primaryPage.locator('.ant-modal:visible').last().locator('input[role="spinbutton"]');
      await transferAmounts.nth(0).fill('100');
      await transferAmounts.nth(1).fill('780');
      await primaryPage.locator('textarea').fill(transferDescription);
      const transferRow = primaryPage.locator('tr', { hasText: transferDescription }).first();
      await primaryPage.getByRole('button', { name: 'Submit' }).click();
      await Promise.race([
        waitForToast(primaryPage, 'Transfer created and completed'),
        transferRow.waitFor({ state: 'visible', timeout: UI_TIMEOUT }),
      ]);
      await transferRow.getByText('TRANSFER', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await transferRow.getByText('COMPLETED', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await transferRow.getByText(fxSourceAccountLabel, { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await transferRow.getByText(bankAccountLabel, { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await transferRow.getByText('100.00 USD', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await Promise.race([
        transferRow.getByText('To 780.00 HKD', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT }),
        transferRow.getByText('780.00 HKD', { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT }),
      ]);
      await transferRow.getByText('Completed on create with transfer auto-post semantics', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await transferRow.getByText('JOURNAL POSTED', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });

      await primaryPage.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
      await primaryPage.locator('tr', { hasText: expenseDescription }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
    });

    await runFlow('reports', async () => {
      if (!primaryPage) {
        throw new Error('login flow failed, reports not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/reports`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Reports' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });

      const warning = primaryPage.getByText('Some report sections could not be loaded completely.', { exact: true });
      if (await warning.isVisible().catch(() => false)) {
        throw new Error('report page showed partial-load warning');
      }

      await primaryPage.getByText('Expense by Category', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByText(categoryName, { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
    });

    await runFlow('account_create_edit', async () => {
      if (!primaryPage) {
        throw new Error('login flow failed, accounts flow not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/accounts`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Accounts' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.locator('tr', { hasText: bootstrapAccountCode }).first().waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.locator('tr', { hasText: bankAccountCode }).first().waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.locator('tr', { hasText: systemExpenseCode }).first().waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await createAccount(primaryPage, { code: cashAccountCode, name: cashAccountName, type: 'Asset', currency: 'HKD' });
      await createAccount(primaryPage, { code: incomeAccountCode, name: incomeAccountName, type: 'Income', currency: 'HKD' });
      await createAccount(primaryPage, { code: expenseAccountCode, name: expenseAccountName, type: 'Expense', currency: 'HKD' });
      await editAccount(primaryPage, expenseAccountName, { name: renamedExpenseAccountName, status: 'Inactive' });
    });

    await runFlow('journal_create_post', async () => {
      if (!primaryPage) {
        throw new Error('login flow failed, journal flow not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/journal`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Journal' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByText('Supported completed transactions (including transfers) auto-post journal entries.', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      const syncedRow = primaryPage.locator('tr', { hasText: expenseDescription }).first();
      await syncedRow.getByText('POSTED', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await syncedRow.locator('.ant-table-row-expand-icon').click();
      await primaryPage.locator('.ant-table-expanded-row').getByText(bootstrapAccountLabel, { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.locator('.ant-table-expanded-row').getByText(systemExpenseCode, { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await createJournalEntry(primaryPage, {
        description: journalDescription,
        debitAccount: `${cashAccountCode} · ${cashAccountName}`,
        creditAccount: `${incomeAccountCode} · ${incomeAccountName}`,
        amount: 321.09,
        currency: 'HKD',
      });

      const row = primaryPage.locator('tr', { hasText: journalDescription }).first();
      await row.waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await row.getByRole('button', { name: 'Post Entry' }).click();
      await waitForToast(primaryPage, 'Journal entry posted');
      await row.getByText('POSTED', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await row.locator('.ant-table-row-expand-icon').click();
      await primaryPage.locator('.ant-table-expanded-row').getByText(`${incomeAccountCode} · ${incomeAccountName}`, { exact: false }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
    });

    await runFlow('trial_balance', async () => {
      if (!primaryPage) {
        throw new Error('journal flow failed, trial balance not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/trial-balance`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Trial Balance' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByText('Debits and credits are balanced.', { exact: true }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await waitForTableRowWithRefresh(primaryPage, bootstrapAccountCode);
      await waitForTableRowWithRefresh(primaryPage, bankAccountCode);
      await waitForTableRowWithRefresh(primaryPage, systemExpenseCode);
      await waitForTableRowWithRefresh(primaryPage, incomeAccountCode);
    });

    await runFlow('settings', async () => {
      if (!primaryPage) {
        throw new Error('login flow failed, settings not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/settings`, { waitUntil: 'networkidle' });
      await primaryPage.getByRole('heading', { name: 'Settings' }).waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      await primaryPage.getByPlaceholder('Your name').fill(displayName);
      await primaryPage.getByPlaceholder('e.g. HKD, USD, EUR').fill('USD');
      await primaryPage.getByRole('button', { name: 'Save Changes' }).click();
      await waitForToast(primaryPage, 'Profile updated successfully');

      await primaryPage.getByRole('button', { name: 'Change Password' }).click();
      const modal = primaryPage.locator('.ant-modal-content').first();
      await modal.locator('input[placeholder="Current password"]').fill(initialPassword);
      await modal.locator('input[placeholder="New password"]').fill(updatedPassword);
      await modal.locator('input[placeholder="Confirm new password"]').fill(updatedPassword);
      await modal.getByRole('button', { name: 'Change Password' }).click();
      await waitForToast(primaryPage, 'Password changed successfully');

      await openSettingsDangerZone(primaryPage);
      await primaryPage.getByRole('button', { name: 'Logout' }).click();
      await waitForRoute(primaryPage, '/login');
      await primaryPage.getByPlaceholder('Email').fill(email);
      await primaryPage.getByPlaceholder('Password').fill(updatedPassword);
      await primaryPage.getByRole('button', { name: 'Sign In' }).click();
      await waitForAuthenticatedDashboard(primaryPage);
    });

    await runFlow('transaction_delete', async () => {
      if (!primaryPage) {
        throw new Error('settings/login flow failed, delete not attempted');
      }

      await primaryPage.goto(`${BASE_URL}/dashboard/transactions`, { waitUntil: 'networkidle' });
      const completedRow = primaryPage.locator('tr', { hasText: expenseDescription }).first();
      await completedRow.waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      if ((await completedRow.getByRole('button', { name: 'Delete' }).count()) > 0) {
        throw new Error('completed transaction still exposed delete action');
      }
      const transferRow = primaryPage.locator('tr', { hasText: transferDescription }).first();
      await transferRow.waitFor({ state: 'visible', timeout: UI_TIMEOUT });
      if ((await transferRow.getByRole('button', { name: 'Delete' }).count()) > 0) {
        throw new Error('completed transfer still exposed delete action');
      }
      if ((await transferRow.getByRole('button', { name: 'Complete' }).count()) > 0) {
        throw new Error('completed transfer still exposed complete action');
      }
    });

    await runFlow('logout', async () => {
      if (!primaryPage) {
        throw new Error('settings/login flow failed, logout not attempted');
      }

      await openSettingsDangerZone(primaryPage);
      await primaryPage.getByRole('button', { name: 'Logout' }).click();
      await waitForRoute(primaryPage, '/login');
      await primaryPage.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
      await waitForRoute(primaryPage, '/login');
    });
  } finally {
    await saveResults();
    if (results.some((item) => item.status === 'failed')) {
      process.exitCode = 1;
    }
    await browser.close();
  }
}

main().catch(async (error) => {
  const message = error instanceof Error ? error.stack || error.message : String(error);
  record('runner', 'failed', message);
  await saveResults();
  process.exitCode = 1;
});
