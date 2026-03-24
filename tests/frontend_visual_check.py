#!/usr/bin/env python3

import json
import os
import sys
import time
from pathlib import Path

from playwright.sync_api import TimeoutError as PlaywrightTimeoutError
from playwright.sync_api import sync_playwright


REPO_ROOT = Path(__file__).resolve().parent.parent
DEFAULT_SCREENSHOT_ROOT = REPO_ROOT / "frontend" / "test-results" / f"visual-{int(time.time())}"
BASE_URL = os.getenv("BASE_URL", os.getenv("FRONTEND_BASE_URL", "http://127.0.0.1:3000"))
SCREENSHOT_ROOT = Path(os.getenv("SCREENSHOT_DIR", str(DEFAULT_SCREENSHOT_ROOT)))
UI_TIMEOUT = int(os.getenv("UI_TIMEOUT_MS", "30000"))


def log(message: str) -> None:
    print(message, flush=True)


def ensure_dir(path: Path) -> None:
    path.mkdir(parents=True, exist_ok=True)


def wait_for_network_idle(page) -> None:
    page.wait_for_load_state("networkidle", timeout=UI_TIMEOUT)


def wait_for_url_contains(page, expected: str) -> None:
    page.wait_for_url(lambda url: expected in url, timeout=UI_TIMEOUT)


def wait_for_path(page, expected: str) -> None:
    page.wait_for_function(
        "(targetPath) => window.location.pathname === targetPath || window.location.pathname.startsWith(`${targetPath}/`)",
        arg=expected,
        timeout=UI_TIMEOUT,
    )


def wait_for_authenticated_dashboard(page) -> None:
    page.wait_for_function("() => Boolean(window.localStorage.getItem('token'))", timeout=UI_TIMEOUT)
    if "/dashboard" not in page.url:
        page.goto(f"{BASE_URL}/dashboard", wait_until="networkidle")
    wait_for_path(page, "/dashboard")
    page.get_by_role("heading", name="Dashboard").wait_for(timeout=UI_TIMEOUT)


def capture(page, path: Path) -> None:
    ensure_dir(path.parent)
    page.screenshot(path=str(path), full_page=True)
    log(f"[SCREENSHOT] {path}")


def select_ant_option(page, container, index: int, label: str) -> None:
    container.locator(".ant-select").nth(index).click()
    dropdown = page.locator(".ant-select-dropdown:visible").last
    page.locator(".ant-select-dropdown:visible").last.get_by_text(label, exact=True).click()


def create_category(page, name: str, type_label: str) -> None:
    page.get_by_role("button", name="Add Category").click()
    modal = page.locator(".ant-modal:visible").last
    modal.get_by_placeholder("Category name").fill(name)
    select_ant_option(page, modal, 0, type_label)
    modal.get_by_role("button", name="OK").click()
    page.get_by_text(name, exact=True).wait_for(timeout=UI_TIMEOUT)


def create_transaction(page, tx_type: str, category: str, amount: int, description: str) -> None:
    page.get_by_role("button", name="Add Transaction").click()
    modal = page.locator(".ant-modal:visible").last
    if tx_type != "Expense":
        select_ant_option(page, modal, 0, tx_type)
    select_ant_option(page, modal, 1, category)
    modal.locator("input[role='spinbutton']").fill(str(amount))
    modal.locator("textarea").fill(description)
    modal.get_by_role("button", name="Submit").click()
    page.get_by_text(description, exact=True).wait_for(timeout=UI_TIMEOUT)


def complete_transaction(page, description: str) -> None:
    row = page.locator("tr", has_text=description).first
    row.wait_for(timeout=UI_TIMEOUT)
    row.get_by_role("button", name="Complete").click()
    row.get_by_text("COMPLETED", exact=True).wait_for(timeout=UI_TIMEOUT)


def create_manual_journal(page, description: str, debit_account: str, credit_account: str, amount: int) -> None:
    page.get_by_role("button", name="Add Journal Entry").click()
    modal = page.locator(".ant-modal:visible").last
    modal.get_by_placeholder("Manual bookkeeping adjustment").fill(description)
    modal.get_by_placeholder("HKD").fill("HKD")
    select_ant_option(page, modal, 0, debit_account)
    select_ant_option(page, modal, 1, "Debit")
    select_ant_option(page, modal, 2, credit_account)
    select_ant_option(page, modal, 3, "Credit")
    amount_inputs = modal.locator("input[role='spinbutton']")
    amount_inputs.nth(0).fill(str(amount))
    amount_inputs.nth(1).fill(str(amount))
    modal.get_by_role("button", name="Create Draft Entry").click()
    page.get_by_text(description, exact=True).wait_for(timeout=UI_TIMEOUT)


def post_manual_journal(page, description: str) -> None:
    row = page.locator("tr", has_text=description).first
    row.wait_for(timeout=UI_TIMEOUT)
    row.get_by_role("button", name="Post Entry").click()
    row.get_by_text("POSTED", exact=True).wait_for(timeout=UI_TIMEOUT)


def main() -> int:
    seed = int(time.time() * 1000)
    email = f"visual-{seed}@example.com"
    password = "Aa12345678"
    expense_category = f"Visual Expense {seed}"
    income_category = f"Visual Income {seed}"
    expense_description = f"Visual Expense Tx {seed}"
    income_description = f"Visual Income Tx {seed}"
    journal_description = f"Visual Manual Journal {seed}"
    screenshot_dir = SCREENSHOT_ROOT.resolve()
    desktop_dir = screenshot_dir / "desktop"
    mobile_dir = screenshot_dir / "mobile"
    report_path = screenshot_dir / "report.json"
    ensure_dir(desktop_dir)
    ensure_dir(mobile_dir)

    screenshot_paths = []
    console_errors = []

    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            log(f"[CONFIG] BASE_URL={BASE_URL}")
            log(f"[CONFIG] SCREENSHOT_DIR={screenshot_dir}")

            desktop = browser.new_context(viewport={"width": 1440, "height": 1200})
            desktop_page = desktop.new_page()
            desktop_page.on("console", lambda msg: console_errors.append(f"desktop:{msg.type}:{msg.text}") if msg.type == "error" else None)

            log("[VISUAL] open login/register flow")
            desktop_page.goto(f"{BASE_URL}/dashboard", wait_until="networkidle")
            wait_for_path(desktop_page, "/login")
            capture_path = desktop_dir / "01-login.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] register new user")
            desktop_page.goto(f"{BASE_URL}/register", wait_until="networkidle")
            desktop_page.get_by_placeholder("Email").fill(email)
            desktop_page.get_by_placeholder("Password (min 8 chars, A-Z, a-z, 0-9)").fill(password)
            desktop_page.get_by_placeholder("Confirm Password").fill(password)
            desktop_page.get_by_role("button", name="Sign Up").click()
            wait_for_authenticated_dashboard(desktop_page)
            capture_path = desktop_dir / "02-dashboard-initial.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] create categories")
            desktop_page.get_by_role("menuitem", name="Categories").click()
            desktop_page.get_by_role("heading", name="Category Management").wait_for(timeout=UI_TIMEOUT)
            wait_for_network_idle(desktop_page)
            create_category(desktop_page, expense_category, "Expense")
            create_category(desktop_page, income_category, "Income")
            capture_path = desktop_dir / "03-categories.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] create and complete transactions")
            desktop_page.get_by_role("menuitem", name="Transactions").click()
            desktop_page.get_by_role("heading", name="Transactions").wait_for(timeout=UI_TIMEOUT)
            wait_for_network_idle(desktop_page)
            create_transaction(desktop_page, "Expense", expense_category, 120, expense_description)
            complete_transaction(desktop_page, expense_description)
            page_row = desktop_page.locator("tr", has_text=expense_description).first
            page_row.get_by_text("JOURNAL POSTED", exact=True).wait_for(timeout=UI_TIMEOUT)
            create_transaction(desktop_page, "Income", income_category, 500, income_description)
            complete_transaction(desktop_page, income_description)
            capture_path = desktop_dir / "04-transactions.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] inspect accounts")
            desktop_page.get_by_role("menuitem", name="Accounts").click()
            desktop_page.get_by_role("heading", name="Accounts").wait_for(timeout=UI_TIMEOUT)
            wait_for_network_idle(desktop_page)
            desktop_page.get_by_text("Cash", exact=True).first.wait_for(timeout=UI_TIMEOUT)
            desktop_page.get_by_text("Operating Income", exact=True).first.wait_for(timeout=UI_TIMEOUT)
            desktop_page.get_by_text("Operating Expenses", exact=True).first.wait_for(timeout=UI_TIMEOUT)
            capture_path = desktop_dir / "05-accounts.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] inspect journal and create manual entry")
            desktop_page.get_by_role("menuitem", name="Journal").click()
            desktop_page.get_by_role("heading", name="Journal").wait_for(timeout=UI_TIMEOUT)
            wait_for_network_idle(desktop_page)
            desktop_page.locator("tr", has_text=expense_description).first.get_by_text("POSTED", exact=True).wait_for(timeout=UI_TIMEOUT)
            create_manual_journal(
                desktop_page,
                journal_description,
                "1000 · Cash",
                "4000 · Operating Income",
                40,
            )
            post_manual_journal(desktop_page, journal_description)
            capture_path = desktop_dir / "06-journal.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] inspect trial balance")
            desktop_page.get_by_role("menuitem", name="Trial Balance").click()
            desktop_page.get_by_role("heading", name="Trial Balance").wait_for(timeout=UI_TIMEOUT)
            wait_for_network_idle(desktop_page)
            desktop_page.get_by_text("Debits and credits are balanced.", exact=True).wait_for(timeout=UI_TIMEOUT)
            capture_path = desktop_dir / "07-trial-balance.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] inspect reports")
            desktop_page.get_by_role("menuitem", name="Reports").click()
            desktop_page.get_by_role("heading", name="Reports").wait_for(timeout=UI_TIMEOUT)
            wait_for_network_idle(desktop_page)
            desktop_page.get_by_text("Expense by Category", exact=True).wait_for(timeout=UI_TIMEOUT)
            capture_path = desktop_dir / "08-reports.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] inspect settings")
            desktop_page.get_by_role("menuitem", name="Settings").click()
            desktop_page.get_by_role("heading", name="Settings").wait_for(timeout=UI_TIMEOUT)
            desktop_page.get_by_placeholder("Your name").fill("Visual Review User")
            desktop_page.get_by_placeholder("e.g. HKD, USD, EUR").fill("HKD")
            desktop_page.get_by_role("button", name="Save Changes").click()
            desktop_page.get_by_text("Profile updated successfully").wait_for(timeout=UI_TIMEOUT)
            capture_path = desktop_dir / "09-settings.png"
            capture(desktop_page, capture_path)
            screenshot_paths.append(str(capture_path))

            log("[VISUAL] inspect mobile layout")
            storage_path = screenshot_dir / "storage-state.json"
            desktop.storage_state(path=str(storage_path))
            mobile = browser.new_context(**p.devices["iPhone 13"], storage_state=str(storage_path))
            mobile_page = mobile.new_page()
            mobile_page.on("console", lambda msg: console_errors.append(f"mobile:{msg.type}:{msg.text}") if msg.type == "error" else None)

            mobile_page.goto(f"{BASE_URL}/dashboard", wait_until="networkidle")
            mobile_page.get_by_role("heading", name="Dashboard").wait_for(timeout=UI_TIMEOUT)
            capture_path = mobile_dir / "10-mobile-dashboard.png"
            capture(mobile_page, capture_path)
            screenshot_paths.append(str(capture_path))

            mobile_page.goto(f"{BASE_URL}/dashboard/transactions", wait_until="networkidle")
            mobile_page.get_by_role("heading", name="Transactions").wait_for(timeout=UI_TIMEOUT)
            capture_path = mobile_dir / "11-mobile-transactions.png"
            capture(mobile_page, capture_path)
            screenshot_paths.append(str(capture_path))

            mobile.close()
            desktop.close()
            browser.close()

        report = {
            "base_url": BASE_URL,
            "email": email,
            "screenshots": screenshot_paths,
            "console_errors": console_errors,
        }
        report_path.write_text(json.dumps(report, indent=2))
        print(json.dumps(report, indent=2))
        return 0
    except PlaywrightTimeoutError as exc:
        print(f"VISUAL CHECK FAILURE: timeout: {exc}", file=sys.stderr)
        return 1
    except Exception as exc:
        print(f"VISUAL CHECK FAILURE: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
