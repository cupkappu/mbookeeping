const path = require('path');

function loadPlaywright() {
  try {
    return require('playwright');
  } catch (error) {
    return require(path.resolve(__dirname, '../frontend/node_modules/playwright'));
  }
}

const { chromium } = loadPlaywright();

const BASE_URL = process.env.BASE_URL || process.env.FRONTEND_BASE_URL || 'http://127.0.0.1:3000';
const UI_TIMEOUT = 30000;

function log(message) {
  process.stdout.write(`${message}\n`);
}

function normalizeSelectLabel(value) {
  return String(value || '').trim().toLowerCase();
}

function escapeRegExp(value) {
  return String(value).replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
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

async function selectAntOption(page, container, index, label) {
  const select = container.locator('.ant-select').nth(index);
  const selectedText = await select.locator('.ant-select-selection-item').first().textContent().catch(() => '');
  const expectedLabel = normalizeSelectLabel(label);
  const normalizedSelected = normalizeSelectLabel(selectedText);
  if (normalizedSelected === expectedLabel || normalizedSelected.startsWith(`${expectedLabel} (`)) {
    return;
  }

  await select.click();
  const dropdown = page.locator('.ant-select-dropdown:visible').last();
  const options = dropdown.locator('.ant-select-item-option-content');
  let option = options.filter({
    hasText: new RegExp(`^${escapeRegExp(label)}$`, 'i'),
  }).first();
  if ((await option.count()) === 0) {
    option = options.filter({
      hasText: new RegExp(`^${escapeRegExp(label)}(?:\\s|\\(|$)`, 'i'),
    }).first();
  }
  await option.click();
  await waitForSelectedLabel(select, expectedLabel);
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

async function selectTransactionFilter(page, index, label) {
  const filterCard = page.locator('.ant-card').first();
  await filterCard.locator('.ant-select').nth(index).click();
  const dropdown = page.locator('.ant-select-dropdown:visible').last();
  const option = dropdown.locator('.ant-select-item-option-content').filter({
    hasText: new RegExp(`^${escapeRegExp(label)}$`, 'i'),
  }).first();
  await option.evaluate((element) => element.click());
}

async function createCategory(page, name, typeLabel) {
  await page.getByRole('button', { name: 'Add Category' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('Category name').fill(name);
  await selectAntOption(page, modal, 0, typeLabel);
  await modal.getByRole('button', { name: 'OK' }).click();
  await page.locator('.ant-tree').getByText(name, { exact: false }).first().waitFor({ timeout: UI_TIMEOUT });
}

async function createTransactionViaUI(page, opts) {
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

async function completeTransactionViaUI(page, description) {
  const row = page.locator('tr', { hasText: description }).first();
  await row.waitFor({ timeout: UI_TIMEOUT });
  await row.getByRole('button', { name: 'Complete' }).click();
  await row.getByText('COMPLETED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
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

async function createAccountExpectError(page, opts, expectedError) {
  await page.getByRole('button', { name: 'Add Account' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('1001').fill(opts.code);
  await modal.getByPlaceholder('Cash').fill(opts.name);
  await selectAntOption(page, modal, 0, opts.type);
  await selectAntOption(page, modal, 1, opts.currency || 'HKD');
  await modal.getByRole('button', { name: 'Create Account' }).click();
  await page.getByText(expectedError, { exact: true }).waitFor({ timeout: UI_TIMEOUT });
  await modal.getByRole('button', { name: 'Cancel' }).click();
}

async function editAccount(page, currentName, opts) {
  const row = page.locator('tr', { hasText: currentName }).first();
  await row.waitFor({ timeout: UI_TIMEOUT });
  await row.getByRole('button', { name: 'Edit' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await modal.getByPlaceholder('Cash').fill(opts.name);
  await selectAntOption(page, modal, 0, opts.status);
  await modal.getByRole('button', { name: 'Save Changes' }).click();
  await page.getByText(opts.name, { exact: true }).waitFor({ timeout: UI_TIMEOUT });
}

async function createJournalEntry(page, opts) {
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

async function assertJournalSameAccountValidation(page, accountLabel) {
  await page.getByRole('button', { name: 'Add Journal Entry' }).click();
  const modal = page.locator('.ant-modal:visible').last();
  await selectFormItemOption(page, modal, 'Currency', 'HKD');
  await selectFormItemOption(page, modal, 'Account', accountLabel);
  await selectFormItemOption(page, modal, 'Direction', 'Debit');
  await selectAntOption(page, modal, 3, accountLabel);
  await selectAntOption(page, modal, 4, 'Credit');
  const amountInputs = modal.locator('input[role="spinbutton"]');
  await amountInputs.nth(0).fill('88');
  await amountInputs.nth(1).fill('88');
  await modal.getByText('Select at least two distinct accounts.', { exact: false }).waitFor({ timeout: UI_TIMEOUT });

  const submitButton = modal.getByRole('button', { name: 'Create Draft Entry' });
  if (await submitButton.isEnabled()) {
    throw new Error('journal prevalidation did not disable submit for same-account entry');
  }

  await modal.getByRole('button', { name: 'Cancel' }).click();
}

async function main() {
  const seed = Date.now();
  const email = `ui-smoke-${seed}@example.com`;
  const password = 'Aa12345678';
  const newPassword = 'Bb12345678';
  const uiExpenseCategory = `UI Expense ${seed}`;
  const uiIncomeCategory = `UI Income ${seed}`;
  const uiExpenseDescription = `UI Expense Tx ${seed}`;
  const uiIncomeDescription = `UI Income Tx ${seed}`;
  const uiTransferDescription = `UI Transfer Tx ${seed}`;
  const deleteDescription = `Delete Me ${seed}`;
  const cashAccountName = `Cash ${seed}`;
  const incomeAccountName = `Service Revenue ${seed}`;
  const expenseAccountName = `Office Expense ${seed}`;
  const renamedExpenseAccountName = `Office Expense ${seed} Updated`;
  const journalDescription = `Manual Journal ${seed}`;
  const bootstrapAccountName = `Bootstrap Cash ${seed}`;
  const fxSourceAccountName = `USD Wallet ${seed}`;
  const bankAccountName = `Transfer Bank ${seed}`;
  const cashAccountCode = `1${String(seed).slice(-5)}`;
  const bootstrapAccountCode = `2${String(seed).slice(-5)}`;
  const fxSourceAccountCode = `6${String(seed).slice(-5)}`;
  const bankAccountCode = `3${String(seed).slice(-5)}`;
  const incomeAccountCode = `4${String(seed).slice(-5)}`;
  const expenseAccountCode = `5${String(seed).slice(-5)}`;
  const bootstrapAccountLabel = `${bootstrapAccountCode} · ${bootstrapAccountName}`;
  const fxSourceAccountLabel = `${fxSourceAccountCode} · ${fxSourceAccountName}`;
  const bankAccountLabel = `${bankAccountCode} · ${bankAccountName}`;
  const systemCurrency = 'HKD';
  const systemExpenseCode = `5000-${systemCurrency}`;

  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();

  try {
    log(`[CONFIG] BASE_URL=${BASE_URL}`);
    log('[AUTH-01] unauthenticated dashboard redirects to login');
    await page.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
    await waitForPath(page, '/login');

    log('[AUTH-02] register via UI and land on dashboard');
    await page.goto(`${BASE_URL}/register`, { waitUntil: 'networkidle' });
    await page.getByPlaceholder('Email').fill(email);
    await page.getByPlaceholder('Password (min 8 chars, A-Z, a-z, 0-9)').fill(password);
    await page.getByPlaceholder('Confirm Password').fill(password);
    await page.getByRole('button', { name: 'Sign Up' }).click();
    await waitForAuthenticatedDashboard(page);

    const token = await page.evaluate(() => localStorage.getItem('token'));
    if (!token) {
      throw new Error('missing auth token after registration');
    }

    log('[DASH-01] dashboard CTA opens create modal on transactions page');
    await page.getByRole('button', { name: 'Add Transaction' }).click();
    await waitForPath(page, '/dashboard/transactions');
    await page.locator('.ant-modal-title', { hasText: 'Add Transaction' }).last().waitFor({ timeout: UI_TIMEOUT });
    await page.getByRole('button', { name: 'Cancel' }).click();

    log('[ACC-00] accounts page bootstraps journal tenant and exposes account validation errors');
    await page.getByRole('menuitem', { name: 'Accounts' }).click();
    await page.getByRole('heading', { name: 'Accounts' }).waitFor({ timeout: UI_TIMEOUT });
    await createAccount(page, { code: bootstrapAccountCode, name: bootstrapAccountName, type: 'Asset', currency: 'HKD' });
    await createAccount(page, { code: fxSourceAccountCode, name: fxSourceAccountName, type: 'Asset', currency: 'USD' });
    await createAccount(page, { code: bankAccountCode, name: bankAccountName, type: 'Asset', currency: 'HKD' });
    await createAccountExpectError(
      page,
      { code: bootstrapAccountCode, name: `${bootstrapAccountName} Invalid`, type: 'Liability', currency: 'HKD' },
      'code: account code already exists with a different type'
    );

    log('[CAT-01] create expense and income categories via UI');
    await page.getByRole('menuitem', { name: 'Categories' }).click();
    await page.getByRole('heading', { name: 'Category Management' }).waitFor({ timeout: UI_TIMEOUT });
    await createCategory(page, uiExpenseCategory, 'Expense');
    await createCategory(page, uiIncomeCategory, 'Income');

    log('[TXN-01/03] create expense/income, create-and-complete transfer, and delete pending transaction via UI');
    await page.getByRole('menuitem', { name: 'Transactions' }).click();
    await page.getByRole('heading', { name: 'Transactions' }).waitFor({ timeout: UI_TIMEOUT });
    await createTransactionViaUI(page, {
      category: uiExpenseCategory,
      fromAccount: bootstrapAccountLabel,
      amount: 120,
      description: uiExpenseDescription,
    });
    await completeTransactionViaUI(page, uiExpenseDescription);
    const completedExpenseRow = page.locator('tr', { hasText: uiExpenseDescription }).first();
    await completedExpenseRow.getByText('JOURNAL POSTED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await completedExpenseRow.getByText('EXPENSE', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await completedExpenseRow.getByText('120.00 HKD', { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    await completedExpenseRow.getByText(bootstrapAccountLabel, { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    if ((await completedExpenseRow.getByRole('button', { name: 'Delete' }).count()) > 0) {
      throw new Error('completed transaction still exposes delete action');
    }

    await createTransactionViaUI(page, {
      type: 'Income',
      category: uiIncomeCategory,
      toAccount: bootstrapAccountLabel,
      amount: 80,
      description: uiIncomeDescription,
    });
    await completeTransactionViaUI(page, uiIncomeDescription);
    const completedIncomeRow = page.locator('tr', { hasText: uiIncomeDescription }).first();
    await completedIncomeRow.getByText('JOURNAL POSTED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await completedIncomeRow.getByText('INCOME', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await completedIncomeRow.getByText(bootstrapAccountLabel, { exact: false }).waitFor({ timeout: UI_TIMEOUT });

    await createTransactionViaUI(page, {
      type: 'Transfer',
      fromAccount: fxSourceAccountLabel,
      toAccount: bankAccountLabel,
      amount: 100,
      destinationAmount: 780,
      description: uiTransferDescription,
    });
    await page.getByText('Transfer entries are created and completed in one step', { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    const completedTransferRow = page.locator('tr', { hasText: uiTransferDescription }).first();
    await completedTransferRow.getByText('TRANSFER', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await completedTransferRow.getByText('COMPLETED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await completedTransferRow.getByText(fxSourceAccountLabel, { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    await completedTransferRow.getByText(bankAccountLabel, { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    await completedTransferRow.getByText('100.00 USD', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await Promise.race([
      completedTransferRow.getByText('To 780.00 HKD', { exact: true }).waitFor({ timeout: UI_TIMEOUT }),
      completedTransferRow.getByText('780.00 HKD', { exact: false }).waitFor({ timeout: UI_TIMEOUT }),
    ]);
    await completedTransferRow.getByText('Completed on create with transfer auto-post semantics', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    if ((await completedTransferRow.getByRole('button', { name: 'Complete' }).count()) > 0) {
      throw new Error('transfer created from modal should already be completed');
    }

    await selectTransactionFilter(page, 0, 'Income');
    await selectTransactionFilter(page, 1, uiIncomeCategory);
    await selectTransactionFilter(page, 2, 'HKD');
    await selectTransactionFilter(page, 3, 'Completed');
    await page.locator('tr', { hasText: uiIncomeDescription }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: uiExpenseDescription }).first().waitFor({ state: 'detached', timeout: UI_TIMEOUT });
    await page.getByRole('button', { name: 'Clear Filters' }).click();
    await page.locator('tr', { hasText: uiExpenseDescription }).first().waitFor({ timeout: UI_TIMEOUT });

    await createTransactionViaUI(page, {
      category: uiExpenseCategory,
      fromAccount: bootstrapAccountLabel,
      amount: 50,
      description: deleteDescription,
    });
    const deleteRow = page.locator('tr', { hasText: deleteDescription }).first();
    await deleteRow.waitFor({ timeout: UI_TIMEOUT });
    await deleteRow.locator('button').last().click();
    const popconfirm = page.locator('.ant-popconfirm:visible').last();
    await popconfirm.getByRole('button', { name: 'Delete' }).click();
    await page.getByText(deleteDescription, { exact: true }).waitFor({ state: 'detached', timeout: UI_TIMEOUT });

    log('[DASH-02] dashboard surfaces bookkeeping quick actions and recent transactions');
    await page.getByRole('menuitem', { name: 'Dashboard' }).click();
    await page.getByText('Recent Transactions', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByText(uiExpenseDescription, { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByText('Completing supported transactions now updates both reports and the ledger.', { exact: true }).waitFor({ timeout: UI_TIMEOUT });

    log('[RPT-01] reports page renders completed transaction data');
    await page.getByRole('menuitem', { name: 'Reports' }).click();
    await page.getByRole('heading', { name: 'Reports' }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByText('Expense by Category', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByText(uiExpenseCategory, { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await page.locator('.ant-segmented-item').filter({ hasText: 'Income' }).click();
    await page.getByText('Income by Category', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByText(uiIncomeCategory, { exact: true }).waitFor({ timeout: UI_TIMEOUT });

    log('[ACC-01/03] auto-created accounts are visible, then manual accounts remain editable');
    await page.getByRole('menuitem', { name: 'Accounts' }).click();
    await page.getByRole('heading', { name: 'Accounts' }).waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: bootstrapAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: bankAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: systemExpenseCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await createAccount(page, { code: cashAccountCode, name: cashAccountName, type: 'Asset', currency: 'HKD' });
    await createAccount(page, { code: incomeAccountCode, name: incomeAccountName, type: 'Income', currency: 'HKD' });
    await createAccount(page, { code: expenseAccountCode, name: expenseAccountName, type: 'Expense', currency: 'HKD' });
    await editAccount(page, expenseAccountName, { name: renamedExpenseAccountName, status: 'Inactive' });

    log('[JRN-01/03] auto-posted transaction entry is visible, then manual draft/post still works');
    await page.getByRole('menuitem', { name: 'Journal' }).click();
    await page.getByRole('heading', { name: 'Journal' }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByText('Supported completed transactions (including transfers) auto-post journal entries.', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    const syncedRow = page.locator('tr', { hasText: uiExpenseDescription }).first();
    await syncedRow.getByText('POSTED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await syncedRow.locator('.ant-table-row-expand-icon').click();
    await page.locator('.ant-table-expanded-row').getByText(bootstrapAccountLabel, { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    await page.locator('.ant-table-expanded-row').getByText(systemExpenseCode, { exact: false }).waitFor({ timeout: UI_TIMEOUT });
    await assertJournalSameAccountValidation(page, `${cashAccountCode} · ${cashAccountName}`);
    await createJournalEntry(page, {
      description: journalDescription,
      debitAccount: `${cashAccountCode} · ${cashAccountName}`,
      creditAccount: `${incomeAccountCode} · ${incomeAccountName}`,
      amount: 500,
      currency: 'HKD',
    });
    const journalRow = page.locator('tr', { hasText: journalDescription }).first();
    await journalRow.getByRole('button', { name: 'Post Entry' }).click();
    await journalRow.getByText('POSTED', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await journalRow.locator('.ant-table-row-expand-icon').click();
    await page.locator('.ant-table-expanded-row').getByText(incomeAccountCode, { exact: false }).waitFor({ timeout: UI_TIMEOUT });

    log('[TB-01] trial balance shows both auto-posted and manual journal balances');
    await page.getByRole('menuitem', { name: 'Trial Balance' }).click();
    await page.getByRole('heading', { name: 'Trial Balance' }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByText('Debits and credits are balanced.', { exact: true }).waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: bootstrapAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: bankAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: systemExpenseCode }).first().waitFor({ timeout: UI_TIMEOUT });
    await page.locator('tr', { hasText: incomeAccountCode }).first().waitFor({ timeout: UI_TIMEOUT });

    log('[SET-01/02] update profile and change password via UI');
    await page.getByRole('menuitem', { name: 'Settings' }).click();
    await page.getByRole('heading', { name: 'Settings' }).waitFor({ timeout: UI_TIMEOUT });
    await page.getByPlaceholder('Your name').fill('UI Smoke User');
    await page.getByPlaceholder('e.g. HKD, USD, EUR').fill('HKD');
    await page.getByRole('button', { name: 'Save Changes' }).click();
    await page.getByText('Profile updated successfully').waitFor({ timeout: UI_TIMEOUT });

    await page.getByRole('button', { name: 'Change Password' }).click();
    const passwordModal = page.locator('.ant-modal:visible').last();
    await passwordModal.locator('input#currentPassword').fill(password);
    await passwordModal.locator('input#newPassword').fill(newPassword);
    await passwordModal.locator('input#confirmPassword').fill(newPassword);
    await passwordModal.getByRole('button', { name: 'Change Password' }).click();
    await page.getByText('Password changed successfully').waitFor({ timeout: UI_TIMEOUT });

    log('[SET-03] logout, login with new password, and redirect authenticated auth-page access');
    await page.getByRole('tab', { name: 'Danger Zone' }).click();
    await page.getByRole('button', { name: 'Logout' }).click();
    await waitForPath(page, '/login');

    await page.getByPlaceholder('Email').fill(email);
    await page.getByPlaceholder('Password').fill(newPassword);
    await page.getByRole('button', { name: 'Sign In' }).click();
    await waitForAuthenticatedDashboard(page);

    await page.goto(`${BASE_URL}/login`, { waitUntil: 'networkidle' });
    await waitForAuthenticatedDashboard(page);

    log('Frontend E2E completed successfully.');
  } finally {
    await context.close();
    await browser.close();
  }
}

main().catch((error) => {
  console.error(`FRONTEND E2E FAILURE: ${error.stack || error.message}`);
  process.exit(1);
});
