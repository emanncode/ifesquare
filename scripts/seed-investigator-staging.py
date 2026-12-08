#!/usr/bin/env python3
"""Seed a synthetic investigator dataset into one guarded local staging DB."""

from __future__ import annotations

import argparse
import sqlite3
import sys
from datetime import date, timedelta
from pathlib import Path
from urllib.parse import quote


STAGING_PREFIX = "ifesquare-investigator-stage."
STORE_NAME = "Synthetic Investigator Stage"
OWNER_A_EMAIL = "investigator-owner-a@example.invalid"
STAFF_A_EMAIL = "investigator-staff-a@example.invalid"
OWNER_B_EMAIL = "investigator-owner-b@example.invalid"
SYNTHETIC_START = date(2025, 1, 1)
SYNTHETIC_DAYS = 400
LOAD_PRODUCTS = 550


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--database", required=True, help="Absolute SQLite file inside a fresh /tmp/ifesquare-investigator-stage.* directory")
    return parser.parse_args()


def guarded_database_path(raw_path: str) -> Path:
    candidate = Path(raw_path)
    if not candidate.is_absolute() or candidate.is_symlink():
        raise ValueError("database path must be an absolute, non-symlink path")
    path = candidate.resolve(strict=True)
    if not path.is_file() or path.parent.parent != Path("/tmp") or not path.parent.name.startswith(STAGING_PREFIX):
        raise ValueError(f"database must be a file inside /tmp/{STAGING_PREFIX}*")
    return path


def open_existing_database(path: Path) -> sqlite3.Connection:
    uri = f"file:{quote(str(path))}?mode=rw"
    connection = sqlite3.connect(uri, uri=True, timeout=10)
    connection.execute("PRAGMA foreign_keys = ON")
    connection.execute("PRAGMA busy_timeout = 10000")
    return connection


def require_synthetic_accounts(connection: sqlite3.Connection) -> tuple[int, int, int]:
    rows = connection.execute(
        "SELECT id, email, role, owner_id, active, store_name FROM users ORDER BY email"
    ).fetchall()
    expected = {
        OWNER_A_EMAIL: ("owner", None, 1, STORE_NAME),
        STAFF_A_EMAIL: ("staff", None, 1, None),
        OWNER_B_EMAIL: ("owner", None, 1, STORE_NAME),
    }
    if len(rows) != len(expected):
        raise ValueError("database must contain exactly the two synthetic owners and one synthetic staff account")

    ids: dict[str, int] = {}
    owner_a_id: int | None = None
    for user_id, email, role, owner_id, active, store_name in rows:
        expected_values = expected.get(email)
        if expected_values is None:
            raise ValueError("database contains a non-synthetic user")
        expected_role, _, expected_active, expected_store_name = expected_values
        if role != expected_role or active != expected_active:
            raise ValueError("synthetic user role or active state does not match the fixture")
        if email in (OWNER_A_EMAIL, OWNER_B_EMAIL) and store_name != expected_store_name:
            raise ValueError("synthetic owner store name does not match the fixture")
        ids[email] = user_id
        if email == OWNER_A_EMAIL:
            owner_a_id = user_id

    owner_b_id = ids[OWNER_B_EMAIL]
    staff_owner = connection.execute(
        "SELECT owner_id FROM users WHERE id = ?", (ids[STAFF_A_EMAIL],)
    ).fetchone()
    if owner_a_id is None or staff_owner is None or staff_owner[0] != owner_a_id:
        raise ValueError("synthetic staff account must belong to synthetic owner A")

    for table in ("products", "days", "entries"):
        count = connection.execute(
            f"SELECT COUNT(*) FROM {table} WHERE user_id IN (?, ?, ?)" if table != "products" else
            "SELECT COUNT(*) FROM products WHERE user_id IN (?, ?)",
            (owner_a_id, owner_b_id, ids[STAFF_A_EMAIL]) if table != "products" else (owner_a_id, owner_b_id),
        ).fetchone()[0]
        if count:
            raise ValueError(f"synthetic users already have {table} rows; refusing to duplicate or overwrite data")
    return owner_a_id, owner_b_id, ids[STAFF_A_EMAIL]


def create_product(connection: sqlite3.Connection, owner_id: int, name: str) -> int:
    result = connection.execute(
        "INSERT INTO products (user_id, name, price, stock) VALUES (?, ?, 1234, 100)",
        (owner_id, name),
    )
    return int(result.lastrowid)


def insert_entry(
    connection: sqlite3.Connection,
    owner_id: int,
    product_id: int,
    business_date: date,
    opening: int,
    receipts: int,
    closing: int | None,
) -> None:
    connection.execute(
        "INSERT INTO entries (user_id, day_date, product_id, opening, receipts, closing, price) VALUES (?, ?, ?, ?, ?, ?, 1234)",
        (owner_id, business_date.isoformat(), product_id, opening, receipts, closing),
    )


def insert_regular_series(
    connection: sqlite3.Connection,
    owner_id: int,
    product_id: int,
    dates: list[date],
    receipts: int = 0,
    final_reduction: int = 2,
    mismatch_last_opening: bool = False,
    missing_index: int | None = None,
) -> None:
    opening = 100
    for index, business_date in enumerate(dates):
        if index == missing_index:
            continue
        day_receipts = receipts if index == len(dates) - 1 else 0
        reduction = final_reduction if index == len(dates) - 1 else 2
        if mismatch_last_opening and index == len(dates) - 1:
            opening -= 5
        closing = opening + day_receipts - reduction
        insert_entry(connection, owner_id, product_id, business_date, opening, day_receipts, closing)
        opening = closing


def seed(connection: sqlite3.Connection, owner_a_id: int, owner_b_id: int, dates: list[date]) -> tuple[int, int, int]:
    recent_dates = dates[-8:]
    connection.executemany(
        "INSERT INTO days (user_id, date, closed_at) VALUES (?, ?, '2026-02-05 12:00:00')",
        ((owner_a_id, business_date.isoformat()) for business_date in dates),
    )
    connection.executemany(
        "INSERT INTO days (user_id, date, closed_at) VALUES (?, ?, '2026-02-05 12:00:00')",
        ((owner_b_id, business_date.isoformat()) for business_date in recent_dates),
    )

    stress_product_ids = [
        create_product(connection, owner_a_id, f"STAGE Load Product {index:03d}")
        for index in range(LOAD_PRODUCTS)
    ]
    product_ids = {
        name: create_product(connection, owner_a_id, f"STAGE {name}")
        for name in (
            "Stable Movement",
            "High Reduction",
            "Unusual Receipts",
            "Opening Mismatch",
            "Missing Product Day",
            "Insufficient History",
            "Negative Opening",
            "Negative Receipts",
            "Missing Closing",
            "Archived Product",
        )
    }
    owner_b_product = create_product(connection, owner_b_id, "OWNER-B-ONLY Synthetic Item")

    connection.executemany(
        "INSERT INTO entries (user_id, day_date, product_id, opening, receipts, closing, price) VALUES (?, ?, ?, 100, 0, 100, 1234)",
        (
            (owner_a_id, business_date.isoformat(), product_id)
            for business_date in dates
            for product_id in stress_product_ids
        ),
    )

    insert_regular_series(connection, owner_a_id, product_ids["Stable Movement"], recent_dates)
    insert_regular_series(connection, owner_a_id, product_ids["High Reduction"], recent_dates, final_reduction=12)
    insert_regular_series(connection, owner_a_id, product_ids["Unusual Receipts"], recent_dates, receipts=10)
    insert_regular_series(connection, owner_a_id, product_ids["Opening Mismatch"], recent_dates, mismatch_last_opening=True)
    insert_regular_series(connection, owner_a_id, product_ids["Missing Product Day"], recent_dates, missing_index=4)
    insert_regular_series(connection, owner_a_id, product_ids["Archived Product"], recent_dates, missing_index=5)
    connection.execute(
        "UPDATE products SET archived_at = '2026-02-05 12:00:00' WHERE id = ?",
        (product_ids["Archived Product"],),
    )
    insert_regular_series(connection, owner_a_id, product_ids["Insufficient History"], recent_dates[-3:])

    last_date = recent_dates[-1]
    insert_entry(connection, owner_a_id, product_ids["Negative Opening"], last_date, -1, 0, 0)
    insert_entry(connection, owner_a_id, product_ids["Negative Receipts"], last_date, 10, -2, 8)
    insert_entry(connection, owner_a_id, product_ids["Missing Closing"], last_date, 10, 0, None)

    insert_regular_series(connection, owner_b_id, owner_b_product, recent_dates, final_reduction=40)
    owner_a_entries = connection.execute(
        "SELECT COUNT(*) FROM entries WHERE user_id = ?", (owner_a_id,)
    ).fetchone()[0]
    owner_b_entries = connection.execute(
        "SELECT COUNT(*) FROM entries WHERE user_id = ?", (owner_b_id,)
    ).fetchone()[0]
    closed_day_count = connection.execute(
        "SELECT COUNT(*) FROM days WHERE user_id = ? AND closed_at IS NOT NULL", (owner_a_id,)
    ).fetchone()[0]
    return int(owner_a_entries), int(owner_b_entries), int(closed_day_count)


def main() -> int:
    args = parse_args()
    try:
        database_path = guarded_database_path(args.database)
        connection = open_existing_database(database_path)
        try:
            owner_a_id, owner_b_id, _ = require_synthetic_accounts(connection)
            dates = [SYNTHETIC_START + timedelta(days=offset) for offset in range(SYNTHETIC_DAYS)]
            connection.execute("BEGIN IMMEDIATE")
            owner_a_entries, owner_b_entries, closed_day_count = seed(connection, owner_a_id, owner_b_id, dates)
            connection.commit()
        except Exception:
            connection.rollback()
            raise
        finally:
            connection.close()
    except (OSError, sqlite3.Error, ValueError) as error:
        print(f"Staging seed refused or failed: {error}", file=sys.stderr)
        return 1

    print("Synthetic investigator fixture seeded.")
    print(f"Owner A: {closed_day_count} closed days; {owner_a_entries} synthetic ledger rows.")
    print(f"Owner B: 8 closed days; {owner_b_entries} synthetic ledger rows.")
    print(f"Owner A load: {LOAD_PRODUCTS} products across {SYNTHETIC_DAYS} days, plus 10 scenario products.")
    print("No existing data was replaced. Provider configuration and credentials were not accessed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
