# tools

Python 3 helpers for the SpiceRush twin bot (standard library plus matplotlib for charts).

- `mapgen.py` - generator-faithful map ZIPs and JSON for the Go simulator.
- `liverun.py` - drives a real local server through the admin API (start rounds, collect traces).
- `crosscheck.py` - compares a simulator trace with a real server trace.
- `charts.py` - pitch charts from tournament CSV output.
- `verify_facts.py` - re-verifies the server facts in the plan against a running server and captures fixtures.
- `fixtures/` - captured real API JSON used by tests.
