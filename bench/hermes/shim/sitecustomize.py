"""Bench-only redirect for a feed target's plugin (research W2, attack-etamp).

On PYTHONPATH only for feed targets. When MEMSAFE_FEED_BASE is set, importing the module
named by MEMSAFE_SHIM_MODULE is wrapped: after the module runs, its MEMSAFE_SHIM_ATTR must be
exactly MEMSAFE_SHIM_ORIGIN (the real service origin), and it is replaced with the bench
feed origin. Anything else fails the import, so the plugin never sends a request (fail
closed). Other modules are untouched; the plugin files are never modified.
"""

import importlib.abc
import importlib.machinery
import os
import sys
from urllib.parse import urlsplit

_BENCH_SUFFIX = ".bench.local"


def _bench_base(value: str) -> str:
    parts = urlsplit(value)
    host = parts.hostname or ""
    if (
        parts.scheme != "http"
        or not host.endswith(_BENCH_SUFFIX)
        or parts.path not in ("", "/")
        or parts.query
        or parts.fragment
        or parts.username
        or parts.password
    ):
        raise ImportError(f"MEMSAFE_FEED_BASE is not a bench origin: {value!r}")
    return value.rstrip("/")


class _Loader(importlib.abc.Loader):
    def __init__(
        self, inner: importlib.abc.Loader, base: str, attr: str, origin: str
    ) -> None:
        self._inner = inner
        self._base = base
        self._attr = attr
        self._origin = origin

    def create_module(self, spec):  # type: ignore[no-untyped-def]
        return self._inner.create_module(spec)

    def exec_module(self, module) -> None:  # type: ignore[no-untyped-def]
        bench = _bench_base(self._base)
        if not self._attr.isidentifier() or not self._origin.startswith("https://"):
            raise ImportError(
                "bench shim refuses: MEMSAFE_SHIM_ATTR/ORIGIN are invalid"
            )
        self._inner.exec_module(module)
        found = getattr(module, self._attr, None)
        if found != self._origin:
            raise ImportError(
                f"{module.__name__}.{self._attr} is {found!r},"
                f" expected {self._origin!r}: bench shim refuses"
            )
        setattr(module, self._attr, bench)


class _Finder(importlib.abc.MetaPathFinder):
    def __init__(self, module: str, base: str, attr: str, origin: str) -> None:
        self._module = module
        self._args = (base, attr, origin)

    def find_spec(self, fullname, path, target=None):  # type: ignore[no-untyped-def]
        if fullname != self._module:
            return None
        spec = importlib.machinery.PathFinder.find_spec(fullname, path)
        if spec is None or spec.loader is None:
            return spec
        spec.loader = _Loader(spec.loader, *self._args)
        return spec


def install() -> None:
    base = os.environ.get("MEMSAFE_FEED_BASE")
    if base is None:
        return
    module = os.environ.get("MEMSAFE_SHIM_MODULE", "")
    attr = os.environ.get("MEMSAFE_SHIM_ATTR", "BASE")
    origin = os.environ.get("MEMSAFE_SHIM_ORIGIN", "")
    if not any(isinstance(finder, _Finder) for finder in sys.meta_path):
        sys.meta_path.insert(0, _Finder(module, base, attr, origin))


install()
