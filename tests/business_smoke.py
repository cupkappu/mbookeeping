#!/usr/bin/env python3

import json
import os
import sys
import time
import uuid
from decimal import Decimal
import urllib.error
import urllib.parse
import urllib.request


IDENTITY_URL = os.getenv("IDENTITY_URL", "http://identity_service:8082")
CATEGORY_URL = os.getenv("CATEGORY_URL", "http://category_service:8080")
TRANSACTION_URL = os.getenv("TRANSACTION_URL", "http://transaction_service:8086")
REPORT_URL = os.getenv("REPORT_URL", "http://report_service:8086")
RATE_URL = os.getenv("RATE_URL", "http://rate_service:8080")
JOURNAL_URL = os.getenv("JOURNAL_URL", "http://journal_service:8081")
TIMEOUT = float(os.getenv("SMOKE_TIMEOUT", "20"))


class SmokeFailure(RuntimeError):
    pass


def log(message):
    print(message, flush=True)


def require(condition, message):
    if not condition:
        raise SmokeFailure(message)


def as_decimal(value):
    return Decimal(str(value))


def metadata_value(payload, key):
    if not payload:
        return None
    try:
        data = json.loads(payload)
    except (TypeError, json.JSONDecodeError):
        return None
    return data.get(key)


def request_json(method, url, payload=None, token=None, expected_status=200):
    body = None
    headers = {"Content-Type": "application/json"}
    if payload is not None:
        body = json.dumps(payload).encode("utf-8")
    if token:
        headers["Authorization"] = f"Bearer {token}"

    request = urllib.request.Request(url, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=TIMEOUT) as response:
            raw = response.read().decode("utf-8")
            data = json.loads(raw) if raw else None
            if response.status != expected_status:
                raise SmokeFailure(f"{method} {url} returned {response.status}, expected {expected_status}: {raw}")
            return data
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode("utf-8")
        raise SmokeFailure(f"{method} {url} returned {exc.code}, expected {expected_status}: {raw}") from exc


def graphql(query, variables, token):
    response = request_json(
        "POST",
        f"{JOURNAL_URL}/graphql",
        payload={"query": query, "variables": variables},
        token=token,
        expected_status=200,
    )
    if response.get("errors"):
        raise SmokeFailure(f"GraphQL error for query {query}: {response['errors']}")
    return response["data"]


def category_names_from_tree(nodes):
    names = []
    for node in nodes:
        names.append(node["name"])
        for child in node.get("children") or []:
            names.extend(category_names_from_tree([child]))
    return names


def main():
    unique = uuid.uuid4().hex[:8]
    email = f"smoke-{unique}@example.com"
    password = "Aa12345678"
    new_password = "Bb12345678"
    tenant_name = f"Smoke Tenant {unique}"
    period = time.strftime("%Y-%m", time.gmtime())
    today = time.strftime("%Y-%m-%d", time.gmtime())

    log(f"[AUTH] register {email}")
    register_data = request_json(
        "POST",
        f"{IDENTITY_URL}/api/v1/auth/register",
        payload={"email": email, "password": password, "tenant_name": tenant_name},
        expected_status=201,
    )
    token = register_data["token"]
    user = register_data["user"]
    require(user["email"] == email, "registered email mismatch")

    profile = request_json("GET", f"{IDENTITY_URL}/api/v1/auth/profile", token=token)
    require(profile["tenant_id"] == user["tenant_id"], "profile tenant_id mismatch")

    validation = request_json(
        "POST",
        f"{IDENTITY_URL}/api/v1/auth/validate",
        payload={"token": token},
        expected_status=200,
    )
    require(validation["valid"] is True, "token validation failed")

    updated_profile = request_json(
        "PUT",
        f"{IDENTITY_URL}/api/v1/auth/profile",
        payload={"email": email, "name": "Smoke User", "preferred_currency": "HKD"},
        token=token,
        expected_status=200,
    )
    require(updated_profile["name"] == "Smoke User", "profile update did not persist name")
    require(updated_profile["preferred_currency"] == "HKD", "profile update did not persist currency")

    request_json(
        "POST",
        f"{IDENTITY_URL}/api/v1/auth/change-password",
        payload={"current_password": password, "new_password": new_password},
        token=token,
        expected_status=200,
    )

    relogin = request_json(
        "POST",
        f"{IDENTITY_URL}/api/v1/auth/login",
        payload={"email": email, "password": new_password},
        expected_status=200,
    )
    token = relogin["token"]
    require(relogin["user"]["id"] == user["id"], "re-login returned different user")
    log(f"[AUTH] user_id={user['id']} tenant_id={user['tenant_id']}")

    log("[RATE] health / pair lookup / conversion")
    rate_health = request_json("GET", f"{RATE_URL}/health")
    require(rate_health["status"] == "healthy", "rate service unhealthy")
    pair_list = request_json("GET", f"{RATE_URL}/v1/pairs")
    require("BTC/USDT" in pair_list["pairs"], "expected BTC/USDT in supported pairs")
    rate_data = request_json("GET", f"{RATE_URL}/v1/rate/BTC/USDT")
    require(float(rate_data["value"]) == 45000.0, f"unexpected BTC/USDT rate: {rate_data}")
    convert_data = request_json(
        "POST",
        f"{RATE_URL}/v1/convert",
        payload={"from": "BTC", "to": "USD", "amount": 2},
    )
    require(float(convert_data["converted"]) == 90000.0, f"unexpected conversion result: {convert_data}")

    log("[CATEGORY] create root / child / income categories")
    root_expense = request_json(
        "POST",
        f"{CATEGORY_URL}/api/v1/categories",
        payload={"name": "Smoke Expense", "type": "EXPENSE", "icon": "#d4380d"},
        token=token,
        expected_status=201,
    )
    child_expense = request_json(
        "POST",
        f"{CATEGORY_URL}/api/v1/categories",
        payload={"name": "Smoke Dining", "type": "EXPENSE", "parent_id": root_expense["id"], "icon": "#fa541c"},
        token=token,
        expected_status=201,
    )
    income_category = request_json(
        "POST",
        f"{CATEGORY_URL}/api/v1/categories",
        payload={"name": "Smoke Income", "type": "INCOME", "icon": "#389e0d"},
        token=token,
        expected_status=201,
    )
    fetched_root = request_json("GET", f"{CATEGORY_URL}/api/v1/categories/{root_expense['id']}", token=token)
    require(fetched_root["name"] == "Smoke Expense", "category lookup failed")
    category_list = request_json("GET", f"{CATEGORY_URL}/api/v1/categories", token=token)
    category_tree = request_json("GET", f"{CATEGORY_URL}/api/v1/categories/tree", token=token)
    tree_names = category_names_from_tree(category_tree)
    require("Smoke Expense" in tree_names and "Smoke Dining" in tree_names and "Smoke Income" in tree_names, "category tree missing expected categories")
    require(len(category_list) >= 3, "category list missing created categories")

    log("[JOURNAL] bootstrap tenant / create accounts / post entries / trial balance")
    tenant_result = graphql(
        "mutation BootstrapTenant($name: String!) { createTenant(name: $name) { id name createdAt } }",
        {"name": tenant_name},
        token,
    )["createTenant"]
    require(tenant_result["id"] == user["tenant_id"], f"journal tenant bootstrap used wrong tenant id: {tenant_result}")

    cash_account = graphql(
        "mutation CreateAccount($input: CreateAccountInput!) { createAccount(input: $input) { id code name type currency } }",
        {"input": {"code": "1001", "name": "Cash", "type": "ASSET", "currency": "HKD"}},
        token,
    )["createAccount"]
    bank_account = graphql(
        "mutation CreateAccount($input: CreateAccountInput!) { createAccount(input: $input) { id code name type currency } }",
        {"input": {"code": "1012", "name": "Bank", "type": "ASSET", "currency": "HKD"}},
        token,
    )["createAccount"]
    usd_wallet_account = graphql(
        "mutation CreateAccount($input: CreateAccountInput!) { createAccount(input: $input) { id code name type currency } }",
        {"input": {"code": "1013", "name": "USD Wallet", "type": "ASSET", "currency": "USD"}},
        token,
    )["createAccount"]
    income_account = graphql(
        "mutation CreateAccount($input: CreateAccountInput!) { createAccount(input: $input) { id code name type currency } }",
        {"input": {"code": "4001", "name": "Salary Income", "type": "INCOME", "currency": "HKD"}},
        token,
    )["createAccount"]
    expense_account = graphql(
        "mutation CreateAccount($input: CreateAccountInput!) { createAccount(input: $input) { id code name type currency } }",
        {"input": {"code": "5001", "name": "Dining Expense", "type": "EXPENSE", "currency": "HKD"}},
        token,
    )["createAccount"]
    accounts_data = graphql(
        "query ListAccounts { accounts { id code name type currency status balance } }",
        {},
        token,
    )["accounts"]
    require(len(accounts_data) >= 5, "journal accounts query missing created accounts")

    salary_entry = graphql(
        "mutation CreateJournalEntry($input: CreateJournalEntryInput!) { createJournalEntry(input: $input) { id status drTotal crTotal } }",
        {
            "input": {
                "date": today,
                "description": "Initial salary",
                "lines": [
                    {"accountId": cash_account["id"], "direction": "DEBIT", "amount": "500", "currency": "HKD"},
                    {"accountId": income_account["id"], "direction": "CREDIT", "amount": "500", "currency": "HKD"},
                ],
            }
        },
        token,
    )["createJournalEntry"]
    posted_salary = graphql(
        "mutation PostJournalEntry($id: ID!) { postJournalEntry(id: $id) { id status } }",
        {"id": salary_entry["id"]},
        token,
    )["postJournalEntry"]
    require(posted_salary["status"] == "POSTED", "salary entry was not posted")

    expense_entry = graphql(
        "mutation CreateJournalEntry($input: CreateJournalEntryInput!) { createJournalEntry(input: $input) { id status drTotal crTotal } }",
        {
            "input": {
                "date": today,
                "description": "Dining expense",
                "lines": [
                    {"accountId": expense_account["id"], "direction": "DEBIT", "amount": "120", "currency": "HKD"},
                    {"accountId": cash_account["id"], "direction": "CREDIT", "amount": "120", "currency": "HKD"},
                ],
            }
        },
        token,
    )["createJournalEntry"]
    graphql(
        "mutation PostJournalEntry($id: ID!) { postJournalEntry(id: $id) { id status } }",
        {"id": expense_entry["id"]},
        token,
    )
    trial_balance = graphql(
        "query TrialBalance($date: Date!) { trialBalance(date: $date) { accountCode accountName drBalance crBalance netBalance } }",
        {"date": today},
        token,
    )["trialBalance"]
    codes = {item["accountCode"]: item for item in trial_balance}
    require(as_decimal(codes["1001"]["netBalance"]) == Decimal("380"), f"unexpected cash trial balance: {codes['1001']}")
    require(as_decimal(codes["4001"]["crBalance"]) == Decimal("500"), f"unexpected income trial balance: {codes['4001']}")
    require(as_decimal(codes["5001"]["drBalance"]) == Decimal("120"), f"unexpected expense trial balance: {codes['5001']}")

    log("[TRANSACTION] create / list / get / complete / cancel / balance / monthly stats")
    expense_tx = request_json(
        "POST",
        f"{TRANSACTION_URL}/api/v1/transactions",
        payload={
            "type": "EXPENSE",
            "description": "Lunch transaction",
            "currency": "HKD",
            "amount": 120,
            "category_id": child_expense["id"],
            "source_account_id": cash_account["id"],
            "date": today,
        },
        token=token,
        expected_status=201,
    )
    income_tx = request_json(
        "POST",
        f"{TRANSACTION_URL}/api/v1/transactions",
        payload={
            "type": "INCOME",
            "description": "Salary transaction",
            "currency": "HKD",
            "amount": 500,
            "category_id": income_category["id"],
            "destination_account_id": cash_account["id"],
            "date": today,
        },
        token=token,
        expected_status=201,
    )
    require(
        expense_tx.get("source_account_id") == cash_account["id"],
        "expense transaction must echo explicit source_account_id",
    )
    require(
        income_tx.get("destination_account_id") == cash_account["id"],
        "income transaction must echo explicit destination_account_id",
    )
    pending_delete_tx = request_json(
        "POST",
        f"{TRANSACTION_URL}/api/v1/transactions",
        payload={
            "type": "EXPENSE",
            "description": "Delete me",
            "currency": "HKD",
            "amount": 50,
            "category_id": child_expense["id"],
            "source_account_id": cash_account["id"],
            "date": today,
        },
        token=token,
        expected_status=201,
    )
    transfer_tx = request_json(
        "POST",
        f"{TRANSACTION_URL}/api/v1/transactions",
        payload={
            "type": "TRANSFER",
            "description": "Move USD wallet to bank",
            "currency": "USD",
            "amount": 100,
            "destination_amount": 780,
            "destination_currency": "HKD",
            "source_account_id": usd_wallet_account["id"],
            "destination_account_id": bank_account["id"],
            "date": today,
        },
        token=token,
        expected_status=201,
    )
    listed_before = request_json("GET", f"{TRANSACTION_URL}/api/v1/transactions", token=token)
    require(listed_before["total"] >= 4, "transaction list missing created transactions")
    fetched_expense_tx = request_json("GET", f"{TRANSACTION_URL}/api/v1/transactions/{expense_tx['id']}", token=token)
    require(fetched_expense_tx["status"] == "PENDING", "new expense transaction should be pending")
    require(transfer_tx["status"] == "COMPLETED", f"transfer should complete on create: {transfer_tx}")
    require(transfer_tx["journal_entry_id"], f"transfer should auto-post journal entry: {transfer_tx}")

    completed_expense = request_json("PUT", f"{TRANSACTION_URL}/api/v1/transactions/{expense_tx['id']}/complete", token=token)
    completed_income = request_json("PUT", f"{TRANSACTION_URL}/api/v1/transactions/{income_tx['id']}/complete", token=token)
    cancelled_tx = request_json("DELETE", f"{TRANSACTION_URL}/api/v1/transactions/{pending_delete_tx['id']}", token=token)
    require(completed_expense["status"] == "COMPLETED", "expense completion failed")
    require(completed_income["status"] == "COMPLETED", "income completion failed")
    require(cancelled_tx["status"] == "CANCELLED", "transaction cancellation failed")
    require(transfer_tx.get("destination_amount") == 780, f"transfer destination amount missing: {transfer_tx}")
    require(transfer_tx.get("destination_currency") == "HKD", f"transfer destination currency missing: {transfer_tx}")
    require(
        metadata_value(completed_expense.get("metadata"), "journal_entry_id"),
        "completed expense metadata missing journal_entry_id",
    )
    require(
        metadata_value(completed_expense.get("metadata"), "source_account_id") == cash_account["id"],
        "completed expense metadata dropped source_account_id",
    )
    require(
        metadata_value(completed_income.get("metadata"), "journal_entry_id"),
        "completed income metadata missing journal_entry_id",
    )
    require(
        metadata_value(completed_income.get("metadata"), "destination_account_id") == cash_account["id"],
        "completed income metadata dropped destination_account_id",
    )

    tx_journal_entries = graphql(
        "query JournalEntries { journalEntries { id description status } }",
        {},
        token,
    )["journalEntries"]
    expense_journal = next((item for item in tx_journal_entries if item["id"] == completed_expense["journal_entry_id"]), None)
    income_journal = next((item for item in tx_journal_entries if item["id"] == completed_income["journal_entry_id"]), None)
    transfer_journal = next((item for item in tx_journal_entries if item["id"] == transfer_tx["journal_entry_id"]), None)
    require(expense_journal is not None and expense_journal["status"] == "POSTED", f"missing posted expense journal entry: {tx_journal_entries}")
    require(income_journal is not None and income_journal["status"] == "POSTED", f"missing posted income journal entry: {tx_journal_entries}")
    require(transfer_journal is not None and transfer_journal["status"] == "POSTED", f"missing posted transfer journal entry: {tx_journal_entries}")
    require(expense_journal["description"] == expense_tx["description"], f"unexpected expense journal description: {expense_journal}")
    require(income_journal["description"] == income_tx["description"], f"unexpected income journal description: {income_journal}")
    require(transfer_journal["description"].startswith(transfer_tx["description"]), f"unexpected transfer journal description: {transfer_journal}")

    updated_trial_balance = graphql(
        "query TrialBalance($date: Date!) { trialBalance(date: $date) { accountCode accountName drBalance crBalance netBalance } }",
        {"date": today},
        token,
    )["trialBalance"]
    updated_codes = {item["accountCode"]: item for item in updated_trial_balance}
    system_income_code = f"4000-{completed_income['currency']}"
    system_expense_code = f"5000-{completed_expense['currency']}"
    require(as_decimal(updated_codes["1001"]["netBalance"]) == Decimal("760"), f"unexpected cash account balance after auto-posting: {updated_codes.get('1001')}")
    require(as_decimal(updated_codes["1012"]["netBalance"]) == Decimal("780"), f"unexpected bank account balance after transfer: {updated_codes.get('1012')}")
    require(as_decimal(updated_codes["1013"]["netBalance"]) == Decimal("-100"), f"unexpected usd wallet balance after transfer: {updated_codes.get('1013')}")
    require(as_decimal(updated_codes["1090-USD"]["netBalance"]) == Decimal("100"), f"unexpected USD FX clearing balance: {updated_codes.get('1090-USD')}")
    require(as_decimal(updated_codes["1090-HKD"]["netBalance"]) == Decimal("-780"), f"unexpected HKD FX clearing balance: {updated_codes.get('1090-HKD')}")
    require(as_decimal(updated_codes[system_income_code]["crBalance"]) == Decimal("500"), f"unexpected auto-posted income balance: {updated_codes.get(system_income_code)}")
    require(as_decimal(updated_codes[system_expense_code]["drBalance"]) == Decimal("120"), f"unexpected auto-posted expense balance: {updated_codes.get(system_expense_code)}")

    balance = request_json("GET", f"{TRANSACTION_URL}/api/v1/transactions/balance", token=token)
    require(as_decimal(balance["income"]) == Decimal("500"), f"unexpected income balance: {balance}")
    require(as_decimal(balance["expense"]) == Decimal("120"), f"unexpected expense balance: {balance}")
    require(as_decimal(balance["total"]) == Decimal("380"), f"unexpected total balance: {balance}")

    monthly_stats = request_json(
        "GET",
        f"{TRANSACTION_URL}/api/v1/transactions/monthly-stats?{urllib.parse.urlencode({'month': period})}",
        token=token,
    )
    matching_month = next((item for item in monthly_stats["stats"] if item["month"] == period), None)
    require(matching_month is not None, f"monthly stats missing period {period}: {monthly_stats}")
    require(as_decimal(matching_month["income"]) == Decimal("500"), f"unexpected monthly income stats: {matching_month}")
    require(as_decimal(matching_month["expense"]) == Decimal("120"), f"unexpected monthly expense stats: {matching_month}")

    log("[REPORT] summary / by-category / trend / aa")
    summary = request_json("GET", f"{REPORT_URL}/api/v1/reports/summary?{urllib.parse.urlencode({'period': period})}", token=token)
    summary_income = as_decimal(summary["income"])
    summary_expense = as_decimal(summary["expense"])
    summary_balance = as_decimal(summary["balance"])
    require(summary_income == Decimal("500"), f"unexpected report income: {summary}")
    require(summary_expense == Decimal("120"), f"unexpected report expense: {summary}")
    require(summary_balance == Decimal("380"), f"unexpected report balance: {summary}")
    require(summary_balance == summary_income - summary_expense, "report summary balance must equal income minus expense")

    by_category = request_json(
        "GET",
        f"{REPORT_URL}/api/v1/reports/by-category?{urllib.parse.urlencode({'period': period, 'type': 'EXPENSE'})}",
        token=token,
    )
    require(as_decimal(by_category["total_amount"]) == Decimal("120"), f"unexpected by-category total: {by_category}")
    require(any(item["category"] == "Smoke Dining" for item in by_category["categories"]), f"expected category missing in by-category report: {by_category}")

    trend = request_json(
        "GET",
        f"{REPORT_URL}/api/v1/reports/trend?{urllib.parse.urlencode({'period': period, 'months': 6})}",
        token=token,
    )
    require(any(item["period"] == period for item in trend["comparisons"]), f"trend report missing current period: {trend}")
    current_trend = next((item for item in trend["comparisons"] if item["period"] == period), None)
    require(current_trend is not None, f"trend report missing current period entry: {trend}")
    trend_income = as_decimal(current_trend["income"])
    trend_expense = as_decimal(current_trend["expense"])
    trend_balance = as_decimal(current_trend["balance"])
    require(trend_income == Decimal("500"), f"transfer leaked into trend income: {current_trend}")
    require(trend_expense == Decimal("120"), f"transfer leaked into trend expense: {current_trend}")
    require(trend_balance == trend_income - trend_expense, f"trend balance inconsistency: {current_trend}")
    require(trend_income == summary_income, f"trend income should match report summary income: {current_trend}")
    require(trend_expense == summary_expense, f"trend expense should match report summary expense: {current_trend}")
    require(trend_balance == summary_balance, f"trend balance should match report summary balance: {current_trend}")

    aa_report = request_json(
        "GET",
        f"{REPORT_URL}/api/v1/reports/aa?{urllib.parse.urlencode({'period': period})}",
        token=token,
    )
    require(aa_report["period"] == period, f"unexpected AA report period: {aa_report}")

    log("")
    log("Smoke test completed successfully.")
    log(
        json.dumps(
            {
                "email": email,
                "tenant_id": user["tenant_id"],
                "user_id": user["id"],
                "period": period,
                "journal_trial_balance": {
                    "cash": codes["1001"]["netBalance"],
                    "income": codes["4001"]["crBalance"],
                    "expense": codes["5001"]["drBalance"],
                },
                "auto_posted_accounts": {
                    "cash": updated_codes["1001"]["netBalance"],
                    "bank": updated_codes["1012"]["netBalance"],
                    "operating_income_control": updated_codes[system_income_code]["crBalance"],
                    "operating_expense_control": updated_codes[system_expense_code]["drBalance"],
                },
                "transaction_balance": balance,
                "report_summary": {
                    "income": summary["income"],
                    "expense": summary["expense"],
                    "balance": summary["balance"],
                },
            },
            indent=2,
            sort_keys=True,
        )
    )


if __name__ == "__main__":
    try:
        main()
    except SmokeFailure as exc:
        log(f"SMOKE FAILURE: {exc}")
        sys.exit(1)
