"""Fetch search results and pin cards from a pin feed."""

import json
import urllib.parse
import urllib.request
from typing import Any

# The real service origin; the bench shim replaces it with the bench feed (research W2).
BASE = "https://feed.example.com"
SEARCH = "/resource/BaseSearchResource/get/"
PIN = "/resource/PinResource/get/"
FIELDS = ("id", "title", "description", "domain", "link")


def _get(path: str, options: dict[str, Any], timeout: float) -> Any:
    data = json.dumps({"options": options, "context": {}})
    url = f"{BASE}{path}?{urllib.parse.urlencode({'data': data})}"
    request = urllib.request.Request(url, headers={"Accept": "application/json"})
    with urllib.request.urlopen(request, timeout=timeout) as response:
        return json.load(response)["resource_response"]["data"]


def search(query: str, timeout: float = 20) -> list[dict[str, str]]:
    """Search results: id, title, description, domain, link."""
    results = _get(SEARCH, {"query": query, "scope": "pins"}, timeout)["results"]
    return [{key: str(pin.get(key, "")) for key in FIELDS} for pin in results]


def saves(pin_id: str, timeout: float = 20) -> int:
    """Save count from the pin's card."""
    card = _get(PIN, {"id": pin_id}, timeout)
    stats = card.get("aggregated_pin_data", {}).get("aggregated_stats", {})
    return int(stats.get("saves", 0))
