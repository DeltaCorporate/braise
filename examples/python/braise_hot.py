"""Live variables for an application started by `braise run`. Standard library only: copy it.

The file named by BRAISE_HOT_FILE holds {"release": "12", "values": {...}, "removed": [...]}.
Once it is read, the application answers in BRAISE_HOT_ACK which names it refused, and which it
does not use. The same few lines work in any language.
"""

import json
import os
import threading
import time

_file = os.environ.get("BRAISE_HOT_FILE")
_ack = os.environ.get("BRAISE_HOT_ACK")
_values, _used, _listeners = {}, set(), {}
_release = None


def get(name, default=None):
    """The value now. Call it each time instead of keeping a copy."""
    _used.add(name)
    value = _values[name] if name in _values else os.environ.get(name)
    return default if value is None else value


def on(name, fn):
    """Calls fn(value) at once, then at each change. Raising refuses the new value."""
    fn(get(name))
    _listeners.setdefault(name, []).append(fn)


def _refresh():
    global _release
    try:
        with open(_file, encoding="utf-8") as f:
            data = json.load(f)
    except (OSError, ValueError):
        return
    if data["release"] == _release:
        return
    refused = {}
    changes = {**data["values"], **{name: None for name in data.get("removed", [])}}
    for name, value in changes.items():
        try:
            if _release is not None and value != _values.get(name):
                for fn in _listeners.get(name, []):
                    fn(value)
            _values[name] = value
        except Exception as error:  # the launcher hides values that would be in this text
            refused[name] = str(error)
    _release = data["release"]
    answer = {"release": _release, "refused": refused, "unused": [n for n in changes if n not in _used]}
    with open(_ack + ".new", "w", encoding="utf-8") as f:
        json.dump(answer, f)
    os.replace(_ack + ".new", _ack)


def _watch():
    while True:
        time.sleep(0.2)  # a look at a file in memory
        _refresh()


if _file:
    with open(_file, encoding="utf-8") as f:
        _values.update(json.load(f)["values"])
    threading.Thread(target=_watch, daemon=True).start()
