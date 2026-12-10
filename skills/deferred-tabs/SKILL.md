---
name: deferred-tabs
description: "Refactors a detail page that loads all tab data upfront into a lazy pattern: header on initial load, one auto-deferred group, and on-demand optional tabs. Stack: Go + gonertia v2 + Inertia.js v2 React."
trigger: /deferred-tabs
---

# /deferred-tabs

Refactor a detail page (`/resource/{id}`) to lazy-load tab data using Inertia v2 deferred + optional props.

**Before:** one request loads everything (~10–20 DB queries).  
**After:** initial load carries only the header (~3–5 queries); summary group auto-fetches; other tabs fetch on first visit.

---

## Usage

```
/deferred-tabs                        # analyze current page and propose plan
/deferred-tabs <HandlerFile>          # analyze specific show_handler.go
/deferred-tabs apply                  # apply the full refactor after reviewing the plan
/deferred-tabs check                  # verify all tabs load and show data (not skeleton)
```

---

## Step 0 — Gather context

Before writing any code, read:
1. The backend handler file (e.g. `show_handler.go`) — find the `buildShowProps` function.
2. The frontend types file (e.g. `resource-show-types.ts`) — note which props are required vs optional.
3. The tab component (e.g. `ResourceDetailTabs.tsx`) — understand how tabs are rendered.

Then classify every prop in `buildShowProps` into one of four tiers:

| Tier | What | Inertia mechanism |
|------|------|-------------------|
| **Header** | Data needed before first paint: detail, labels, permissions, tab counts | Regular prop (always sent) |
| **Summary** | Data for the default/summary tab: activity, status strip, field values | `gonertia.Defer(value, "summary")` |
| **On-demand tabs** | Work, Subjects, Quotes, Finance etc. | `gonertia.Optional(func() (any,error))` |
| **Always** | Validation errors, flash | `gonertia.Always(value)` |

---

## Step 1 — Backend: restructure `buildShowProps`

### 1a. Imports to add

```go
import (
    "sync"
    gonertia "github.com/romsar/gonertia/v2"
)
```

### 1b. Call expensive cross-cutting dependencies once

```go
// Resolve enabled modules once — reused by perms gate AND card builder.
var enabledMods []string
if h.modules != nil && sc.OrgID != "" {
    enabledMods, _ = h.modules.EnabledModulesForOrg(r.Context(), sc.OrgID)
}
perms := PermissionsForRole(h.viewerRole(r))
applyModuleGates(enabledMods, &perms)   // pass slice, don't call DB again
```

If `buildPortalCard` (or equivalent) was calling `EnabledModulesForOrg` internally, refactor its
signature to accept `[]string` and remove the duplicate DB call.

### 1c. Header props — always sent

```go
props := gonertia.Props{
    "resource":    dto,
    "labels":      labels,
    "permissions": toPermissionsDTO(perms),
    "tabCounts":   TabCountsDTO{...},
    // cheap always-needed fields
}
```

### 1d. Deferred "summary" group

Detect the deferred fetch by checking the partial-data header; only compute
summary data when it's actually requested:

```go
partialData  := r.Header.Get("X-Inertia-Partial-Data")
isSummaryReq := strings.Contains(partialData, "statusStrip") // or any key unique to this group

var strip    StatusStripDTO
var activity []ActivityItemDTO
// … other summary vars …

if isSummaryReq {
    // run expensive queries
    strip    = buildStatusStrip(...)
    activity = buildActivity(...)
}

props["statusStrip"] = gonertia.Defer(strip,    "summary")
props["activity"]    = gonertia.Defer(activity, "summary")
```

> **Why the guard?** On the initial full-page load `partialData` is empty, so gonertia
> excludes DeferProp from the response but still emits the `deferredProps` metadata the
> browser needs to trigger the auto-fetch. Without the guard you'd compute summary data
> on EVERY request (initial + every tab partial-reload), wasting queries.

### 1e. Optional props — one closure per tab

> ⚠️ **Critical:** gonertia resolves props **concurrently** (one goroutine per key,
> see `resolveProps` in gonertia's response.go). Any shared lazy-loader MUST use
> `sync.Once`; a plain bool flag causes a data race.

**Pattern for a tab whose service returns multiple props at once:**

```go
if perms.CanViewFoo && h.fooSvc != nil {
    var (
        fooOnce  sync.Once
        fooCache gonertia.Props
        fooErr   error
    )
    getFoo := func() (gonertia.Props, error) {
        fooOnce.Do(func() {
            fooCache, fooErr = h.fooSvc.ShowProps(r, id)
        })
        return fooCache, fooErr
    }
    for _, k := range []string{"fooList", "fooLabels", "fooFilters", "fooOptions"} {
        k := k
        props[k] = gonertia.Optional(func() (any, error) {
            sp, err := getFoo()
            if err != nil {
                return nil, err
            }
            return sp[k], nil
        })
    }
}
```

**Pattern for a tab with a single prop:**

```go
props["barData"] = gonertia.Optional(func() (any, error) {
    fp, err := h.barSvc.ClientProps(r, id)
    if err != nil {
        return nil, err
    }
    return fp["barData"], nil
})
```

**Work tab (filter-aware):**

```go
props["workHistory"] = gonertia.Optional(func() (any, error) {
    f := workFilterFromQuery(r.URL.Query())
    page, err := h.repo.ListWork(r.Context(), sc.OrgID, id, f)
    if err != nil {
        return nil, err
    }
    return toWorkPageDTO(page), nil
})
props["workFilters"] = gonertia.Optional(func() (any, error) {
    return workFiltersToMap(workFilterFromQuery(r.URL.Query())), nil
})
```

---

## Step 2 — Backend: module gates helper

Refactor `applyModuleGates` (or equivalent) to accept `[]string` instead of calling
`EnabledModulesForOrg` internally:

```go
func applyModuleGates(enabled []string, perms *Permissions) {
    if !modules.ModuleEnabled(enabled, modules.ModuleQuotes) {
        perms.CanViewQuotes = false
    }
    if !modules.ModuleEnabled(enabled, modules.ModuleFinance) {
        perms.CanViewFinance = false
    }
}
```

---

## Step 3 — Frontend: types file

Make deferred + optional props `?:` optional:

```ts
export type ResourceShowProps = {
  // --- always ---
  resource: ResourceDetailDTO
  labels: ResourceLabels
  permissions: ResourcePermissions
  tabCounts: ResourceTabCounts

  // --- deferred "summary" group ---
  statusStrip?: StatusStrip
  activity?: ActivityItem[]
  customFields?: CustomFieldValue[]

  // --- optional work tab ---
  workHistory?: WorkHistoryList
  workFilters?: Record<string, string>

  // --- optional foo tab ---
  fooList?: FooListPage
  fooLabels?: FooLabels
  fooFilters?: Record<string, string>
  fooOptions?: FooFilterOptions
}
```

---

## Step 4 — Frontend: tab component

### 4a. TAB_ONLY map

List every prop key each tab needs; this list drives the `router.reload` `only` option.

```tsx
const TAB_ONLY: Partial<Record<ResourceDetailTab, string[]>> = {
  work:     ['workHistory', 'workFilters'],
  foo:      ['fooList', 'fooLabels', 'fooFilters', 'fooOptions'],
  bar:      ['barData'],
}
```

The `subjects` list must match exactly the keys returned by `h.subjects.ClientShowSubjectProps`
(or equivalent). Verify against the Go code — a mismatch causes the prop to be `null`
on the frontend, which keeps the tab in the skeleton state.

### 4b. State + requestTabData

```tsx
const [loadedTabs, setLoadedTabs] = useState<Set<ResourceDetailTab>>(
  () => new Set<ResourceDetailTab>(['summary']),
)

const requestTabData = (tab: ResourceDetailTab) => {
  const only = TAB_ONLY[tab]
  if (!only || loadedTabs.has(tab)) return
  setLoadedTabs((prev) => new Set([...prev, tab]))
  router.reload({ only })
}

// Load data if the page opens directly on a non-summary tab (e.g. ?tab=foo)
useEffect(() => {
  requestTabData(activeTab)
  // eslint-disable-next-line react-hooks/exhaustive-deps
}, [])
```

### 4c. changeTab

```tsx
const changeTab = (tab: ResourceDetailTab, extra?: Record<string, string>) => {
  if (tab === activeTab && !extra) return
  if (extra) {
    // Filter-driven reload inside a tab (e.g. work filters)
    router.get(`/resources/${resourceId}`, { tab, ...extra }, {
      only: TAB_ONLY[tab] ?? [],
      preserveState: true,
      preserveScroll: true,
    })
    return
  }
  setActiveTab(tab)
  // update URL without triggering a navigation
  const url = new URL(window.location.href)
  tab === 'summary' ? url.searchParams.delete('tab') : url.searchParams.set('tab', tab)
  window.history.replaceState(window.history.state, '', url.toString())
  requestTabData(tab)
}
```

> `router.reload` does NOT accept `preserveState` / `preserveScroll` — they are omitted
> from `ReloadOptions` (`type ReloadOptions = Omit<VisitOptions, 'preserveScroll'|'preserveState'>`).
> Only `router.get`/`router.visit` accept those.

### 4d. Summary tab — Deferred wrapper

```tsx
<TabsContent value="summary" className="mt-4">
  <Deferred
    data={['statusStrip', 'activity', 'customFields']}
    fallback={<SummarySkeleton />}
  >
    <ResourceSummaryTab
      statusStrip={props.statusStrip}
      activity={props.activity ?? []}
      customFields={props.customFields ?? []}
      {...otherAlwaysProps}
    />
  </Deferred>
</TabsContent>
```

Make `statusStrip` optional in `ResourceSummaryTab`'s Props type and guard its
render with `{statusStrip && <StatusStrip strip={statusStrip} />}`.

### 4e. On-demand tabs — skeleton until loaded

```tsx
<TabsContent value="foo" className="mt-4">
  {props.fooList && props.fooLabels && props.fooOptions ? (
    <FooTab list={props.fooList} labels={props.fooLabels} filters={props.fooFilters ?? {}} options={props.fooOptions} />
  ) : (
    <TabSkeleton />
  )}
</TabsContent>
```

> If the tab should render even when the list is empty (0 items), the check above is still
> correct: `{ items: [], total: 0, ... }` is **truthy** in JavaScript, so the tab renders
> with an empty table rather than staying in the skeleton.

### 4f. Filter reloads inside a tab (work pattern)

```tsx
const applyFilter = (next: Record<string, string>) => {
  router.get(
    `/resources/${resourceId}`,
    { tab: 'work', ...filters, ...next, page: undefined },
    { only: ['workHistory', 'workFilters'], preserveState: true, preserveScroll: true },
  )
}
```

---

## Step 5 — Skeleton components

Two skeletons are enough for most pages:

```tsx
function SummarySkeleton() {
  return (
    <div className="space-y-4 py-4">
      <div className="flex gap-4">
        <Skeleton className="h-20 flex-1" />
        <Skeleton className="h-20 flex-1" />
        <Skeleton className="h-20 flex-1" />
      </div>
      <Skeleton className="h-40 w-full" />
      <Skeleton className="h-32 w-full" />
    </div>
  )
}

function TabSkeleton() {
  return (
    <div className="space-y-3 py-4">
      <Skeleton className="h-8 w-full max-w-sm" />
      <Skeleton className="h-40 w-full" />
      <Skeleton className="h-8 w-2/3" />
    </div>
  )
}
```

---

## Verification checklist

After applying:

- [ ] Initial page load: header + tab badges appear immediately, no blank screen
- [ ] Summary tab: `<SummarySkeleton>` visible for ~100–300 ms, then full content
- [ ] Click a non-summary tab → DevTools Network shows a request with `X-Inertia-Partial-Data: fooList,fooLabels,...`
- [ ] Tab shows correct content (table or empty state), **not** skeleton, after the request completes
- [ ] Navigating directly to `?tab=foo` also triggers the data request on mount
- [ ] Filter change inside work tab → only `workHistory,workFilters` in partial-data header
- [ ] No `go test -race ./...` data-race warnings (sync.Once protects shared lazy loaders)
- [ ] Build passes: `go build ./...` and `tsc --noEmit`

---

## Common pitfalls

| Symptom | Root cause | Fix |
|---------|-----------|-----|
| Tab stays in skeleton after clicking | `sync.Once` missing — concurrent goroutines race on shared cache; some return nil | Wrap each shared lazy-loader in `sync.Once` |
| Tab stays in skeleton after clicking | Shared outer `err` variable captured by closure — concurrent writes corrupt value | Use a local `var fooErr error` per loader |
| Tab stays in skeleton after clicking | Key in `TAB_ONLY` doesn't match key in Go props map | Align key names exactly |
| Summary flickers on every tab switch | `isSummaryReq` guard missing — summary computed on every partial-reload | Add `isSummaryReq` check before computing |
| `router.reload` type error about `preserveState` | `ReloadOptions` omits `preserveState`/`preserveScroll` | Remove those options; they're implicit on reload |
| DeferProp not showing even after auto-fetch | Forgot `<Deferred data={[...]} fallback={...}>` wrapper | Add `<Deferred>` around the summary tab content |
| `clientQuotes` returns `null` even though quotes exist | Module gate (`perms.CanViewQuotes`) evaluated with empty `enabledMods` because of swallowed error | Check `EnabledModulesForOrg` is actually returning data |

---

## Reference implementation

No hay una implementación de referencia viva en este repositorio: el ejemplo de
clientes se retiró. Usa el patrón de este skill junto con
`web/hooks/use-lazy-props.ts` cuando agregues pestañas diferidas a una ficha.
