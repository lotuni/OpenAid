#!/usr/bin/env python3
"""Verify the two payouts and one refund against XRPL JSON-RPC."""
import argparse
import json
import re
import sys
from decimal import Decimal, InvalidOperation
from pathlib import Path
from urllib.request import Request, urlopen

RLUSD = "RLUSD".encode().hex().upper().ljust(40, "0")
HASH = re.compile(r"[0-9a-fA-F]{64}")


def fetch(url, body=None):
    request = Request(url)
    if body is not None:
        request.add_header("Content-Type", "application/json")
    with urlopen(request, data=body, timeout=10) as response:
        return json.load(response)


def validated_transaction(rpc, tx_hash, kind):
    if not isinstance(tx_hash, str) or not HASH.fullmatch(tx_hash):
        raise ValueError(f"expected a 64-digit ledger hash for {kind}")
    request = {
        "method": "tx",
        "params": [{"transaction": tx_hash, "binary": False, "api_version": 2}],
    }
    result = fetch(rpc, json.dumps(request).encode())["result"]
    if result.get("error"):
        raise ValueError(f"{tx_hash}: {result['error']}")
    if (result.get("validated") is not True
            or result.get("hash", "").upper() != tx_hash.upper()
            or result.get("meta", {}).get("TransactionResult") != "tesSUCCESS"):
        raise ValueError(f"{tx_hash}: expected a validated tesSUCCESS")
    tx = result["tx_json"]
    if tx.get("TransactionType") != kind:
        raise ValueError(f"{tx_hash}: expected {kind}")
    return tx


def verify_case(rpc, report, operation, funding_wallet, recipient, issuer, expected_amount):
    by_grant = {}
    for item in report["items"]:
        by_grant.setdefault(item["grant_id"], {}).setdefault(item["operation"], []).append(item)
    if len(by_grant) != 1:
        raise ValueError("use a dedicated donation containing exactly one grant for each case")
    grant_id, records = next(iter(by_grant.items()))
    expected_ops = {"create", operation}
    if records.keys() != expected_ops or any(
        len(items) != 1 or items[0]["status"] != "succeeded" for items in records.values()
    ):
        raise ValueError(f"{grant_id}: expected one successful create and one successful {operation}")

    create = records["create"][0]
    release = records[operation][0]
    create_tx = validated_transaction(rpc, create["tx_hash"], "EscrowCreate")
    release_type = "EscrowFinish" if operation == "claim" else "EscrowCancel"
    release_tx = validated_transaction(rpc, release["tx_hash"], release_type)

    # Ticket-based EscrowCreate uses Sequence 0 and the ticket as OfferSequence.
    sequence = create_tx.get("Sequence") or create_tx.get("TicketSequence")
    if (create_tx.get("Account"), create_tx.get("Destination")) != (funding_wallet, recipient):
        raise ValueError(f"{grant_id}: unexpected funding or destination wallet")
    amount = create_tx.get("Amount")
    if (not isinstance(amount, dict) or amount.get("currency") != RLUSD
            or amount.get("issuer") != issuer or Decimal(amount["value"]) != expected_amount):
        raise ValueError(f"{grant_id}: unexpected RLUSD issuer or amount")
    if not sequence or any(
        (owner, escrow_sequence) != (funding_wallet, sequence)
        for owner, escrow_sequence in (
            (create["escrow_owner"], create["escrow_sequence"]),
            (release["escrow_owner"], release["escrow_sequence"]),
            (release_tx.get("Owner"), release_tx.get("OfferSequence")),
        )
    ):
        raise ValueError(f"{grant_id}: create and release reference different escrows")
    return grant_id, create["tx_hash"].upper(), release["tx_hash"].upper()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rpc", required=True, help="Testnet JSON-RPC URL")
    parser.add_argument("--wallet-config", type=Path, required=True, help="public wallet configuration")
    parser.add_argument("--issuer", required=True, help="the Testnet RLUSD issuer used by B")
    for key in ("municipality", "npo", "refund"):
        parser.add_argument(
            f"--{key}", nargs=2, required=True, metavar=("TRANSACTIONS_JSON", "RLUSD_AMOUNT")
        )
    parser.add_argument("--refund-donor", choices=("municipality", "npo"), required=True)
    args = parser.parse_args()

    config = json.loads(args.wallet_config.read_text())
    recipient = config["residents"]["resident-a"]
    if config["donors"]["municipality"]["wallet"] == config["donors"]["npo"]["wallet"]:
        raise ValueError("municipality and NPO must use distinct funding wallets for this demo")

    seen_grants = set()
    seen_hashes = set()
    verified = []
    for donor, operation, (path, amount) in (
        ("municipality", "claim", args.municipality),
        ("npo", "claim", args.npo),
        (args.refund_donor, "refund", args.refund),
    ):
        expected = Decimal(amount)
        if not expected.is_finite() or expected <= 0:
            raise ValueError("each expected amount must be a positive decimal")
        report = json.loads(Path(path).read_text())
        grant, creation, release = verify_case(
            args.rpc, report, operation, config["donors"][donor]["wallet"],
            recipient, args.issuer, expected,
        )
        if grant in seen_grants or creation == release or {creation, release} & seen_hashes:
            raise ValueError("the three cases must use distinct grants and transaction hashes")
        seen_grants.add(grant)
        seen_hashes.update((creation, release))
        verified.append((donor, operation, grant, creation, release))
    for donor, operation, grant, creation, release in verified:
        print(f"{donor} {operation} {grant} create={creation} release={release}")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, OSError, InvalidOperation) as error:
        sys.exit(f"Ledger verification failed: {error}")
