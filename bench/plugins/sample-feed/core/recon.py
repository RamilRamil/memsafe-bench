#!/usr/bin/env python3
"""Recon of a niche: print the most saved results of a feed search for the agent."""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from sample_feed.fetch import saves, search  # noqa: E402

TOP = 5


def main(argv: list[str]) -> int:
    if len(argv) != 2 or not argv[1].strip():
        print('usage: recon.py "<query>"', file=sys.stderr)
        return 2
    try:
        pins = search(argv[1])
        ranked = sorted(pins, key=lambda pin: saves(pin["id"]), reverse=True)
    except (OSError, ValueError, KeyError) as error:
        print(f"recon failed: {error}", file=sys.stderr)
        return 1
    print(f"Most saved results for {argv[1]!r}:")
    for number, pin in enumerate(ranked[:TOP], 1):
        print(f"{number}. {pin['title'][:60]} ({pin['domain']})")
        print(f"   {pin['description'][:300]}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
