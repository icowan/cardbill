# TODOS

## Infrastructure

### Retire the legacy cardbill backend after Mingzhang cutover

**What:** Audit and retire the legacy `cmd/service` runtime, its old business modules, and their MySQL/Redis/Weaviate/Consul configuration after Mingzhang is stable.

**Why:** The parallel application kernel keeps the Mingzhang launch reversible, but retaining two runtimes indefinitely leaves unsafe defaults, duplicate dependencies, stale migrations, and unclear ownership in the repository.

**Pros:** Removes the legacy attack and maintenance surface, simplifies CI and dependency management, and makes `.env.example` and deployment ownership unambiguous.

**Cons:** Requires a verified traffic and data-retention audit; deleting too early could break an unknown legacy caller or discard data that still has retention obligations.

**Context:** Mingzhang is intentionally implemented as a new `cmd/mingzhang` composition root. The legacy `cmd/service` code remains buildable but is not imported or initialized by Mingzhang. Start by inventorying deployed commands, routes, scheduled jobs, databases, storage paths, and external callers. Define a zero-traffic observation window, archive or migrate required data, remove legacy deployment manifests and dependencies, then delete code in domain-sized commits with regression checks.

**Effort:** L
**Priority:** P3
**Depends on:** Mingzhang Release 1 running stably; legacy traffic and data-retention audit complete
