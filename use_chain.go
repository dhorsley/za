package main

import (
    "strings"
    "sync"
    "sync/atomic"
)

// symbolGeneration is bumped whenever name resolution can change: USE chain
// mutations, function definitions/deletions, module/C-library loads, and
// enum/struct/constant/signature registration.
var symbolGeneration uint64

func bumpSymbolGeneration() {
    atomic.AddUint64(&symbolGeneration, 1)
}

// Immutable USE-chain snapshot. Readers load the pointer lock-free; mutators
// publish a new snapshot under chainlock.
type useSnapshot struct {
    chain []string
    stack [][]string
}

var chainlock sync.Mutex
var useSnap atomic.Pointer[useSnapshot]

func currentUseSnapshot() *useSnapshot {
    if s := useSnap.Load(); s != nil {
        return s
    }
    return &useSnapshot{}
}

func publishUseSnapshot(chain []string, stack [][]string) {
    useSnap.Store(&useSnapshot{chain: chain, stack: stack})
    bumpSymbolGeneration()
}

// currentUseChain returns the immutable current use-chain slice.
func currentUseChain() []string {
    return currentUseSnapshot().chain
}

func uc_add(s string) bool {
    chainlock.Lock()
    defer chainlock.Unlock()
    snap := currentUseSnapshot()
    for _, v := range snap.chain {
        if v == s {
            return false
        }
    }
    nc := make([]string, len(snap.chain)+1)
    copy(nc, snap.chain)
    nc[len(snap.chain)] = s
    publishUseSnapshot(nc, snap.stack)
    return true
}

func uc_remove(s string) bool {
    chainlock.Lock()
    defer chainlock.Unlock()
    snap := currentUseSnapshot()
    pos := -1
    for i, v := range snap.chain {
        if v == s {
            pos = i
            break
        }
    }
    if pos < 0 {
        return false
    }
    nc := make([]string, 0, len(snap.chain)-1)
    nc = append(nc, snap.chain[:pos]...)
    nc = append(nc, snap.chain[pos+1:]...)
    publishUseSnapshot(nc, snap.stack)
    return true
}

func uc_top(s string) bool {
    chainlock.Lock()
    defer chainlock.Unlock()
    snap := currentUseSnapshot()
    nc := make([]string, 0, len(snap.chain)+1)
    nc = append(nc, s)
    for _, v := range snap.chain {
        if v != s {
            nc = append(nc, v)
        }
    }
    publishUseSnapshot(nc, snap.stack)
    return true
}

func uc_reset() {
    chainlock.Lock()
    defer chainlock.Unlock()
    snap := currentUseSnapshot()
    publishUseSnapshot(make([]string, 0), snap.stack)
}

func ucs_push() bool {
    chainlock.Lock()
    defer chainlock.Unlock()
    snap := currentUseSnapshot()
    ns := make([][]string, 0, len(snap.stack)+1)
    ns = append(ns, snap.chain)
    ns = append(ns, snap.stack...)
    publishUseSnapshot(snap.chain, ns)
    return true
}

func ucs_pop() bool {
    chainlock.Lock()
    defer chainlock.Unlock()
    snap := currentUseSnapshot()
    if len(snap.stack) == 0 {
        return false
    }
    chain := snap.stack[0]
    stack := make([][]string, len(snap.stack)-1)
    copy(stack, snap.stack[1:])
    publishUseSnapshot(chain, stack)
    return true
}

func uc_show() {
    chain := currentUseSnapshot().chain
    pf("USE chain\n")
    if len(chain) == 0 {
        pf("[#2]Empty[#-]\n")
        return
    }
    for p := 0; p < len(chain); p += 1 {
        pf("[%2d] %s\n", p, chain[p])
    }
}

// Cache entries are generation-validated. On any symbol/USE mutation the
// generation changes and old entries are ignored (and replaced on next miss).
type ucCacheEntry struct {
    gen uint64
    ns  string
    val any
    ok  bool
}

var ucFuncCache sync.Map
var ucCFuncCache sync.Map
var ucEnumCache sync.Map
var ucConstCache sync.Map
var ucStructCache sync.Map
var ucTypedefCache sync.Map

func ucCached(cache *sync.Map, key string, resolve func(chain []string) (string, any, bool)) (string, any, bool) {
    gen := atomic.LoadUint64(&symbolGeneration)
    if v, ok := cache.Load(key); ok {
        if e, ok := v.(*ucCacheEntry); ok && e.gen == gen {
            return e.ns, e.val, e.ok
        }
    }
    chain := currentUseSnapshot().chain
    ns, val, found := resolve(chain)
    if atomic.LoadUint64(&symbolGeneration) == gen {
        cache.Store(key, &ucCacheEntry{gen: gen, ns: ns, val: val, ok: found})
    }
    return ns, val, found
}

func matchFuncInChain(chain []string, s string) string {
    for _, alias := range chain {
        if fnlookup.lmexists(alias + "::" + s) {
            return alias
        }
        if lib, exists := loadedCLibraries[alias]; exists {
            if _, symbolExists := lib.Symbols[s]; symbolExists {
                return alias
            }
        }
    }
    return ""
}

func uc_match_func(s string) string {
    if strings.HasPrefix(s, "std::") {
        return ""
    }
    chain := currentUseChain()
    if len(chain) <= 2 {
        return matchFuncInChain(chain, s)
    }
    ns, _, _ := ucCached(&ucFuncCache, s, func(chain []string) (string, any, bool) {
        v := matchFuncInChain(chain, s)
        return v, nil, v != ""
    })
    return ns
}

func matchEnumInChain(chain []string, s string) string {
    globlock.RLock()
    defer globlock.RUnlock()
    for _, alias := range chain {
        if _, found := enum[alias+"::"+s]; found {
            return alias
        }
    }
    return ""
}

func uc_match_enum(s string) string {
    if strings.HasPrefix(s, "std::") {
        return ""
    }
    chain := currentUseChain()
    if len(chain) <= 2 {
        return matchEnumInChain(chain, s)
    }
    ns, _, _ := ucCached(&ucEnumCache, s, func(chain []string) (string, any, bool) {
        v := matchEnumInChain(chain, s)
        return v, nil, v != ""
    })
    return ns
}

func matchConstantInChain(chain []string, s string) (string, any, bool) {
    for _, alias := range chain {
        if constMap, exists := moduleConstants[alias]; exists {
            if val, found := constMap[s]; found {
                return alias, val, true
            }
        }
    }
    return "", nil, false
}

func uc_match_constant(s string) (string, any, bool) {
    if strings.HasPrefix(s, "std::") {
        return "", nil, false
    }
    chain := currentUseChain()
    if len(chain) <= 2 {
        return matchConstantInChain(chain, s)
    }
    return ucCached(&ucConstCache, s, func(chain []string) (string, any, bool) {
        return matchConstantInChain(chain, s)
    })
}

func matchStructInChain(chain []string, s string) string {
    globlock.RLock()
    defer globlock.RUnlock()
    for _, alias := range chain {
        structmapslock.RLock()
        if _, exists := structmaps[alias+"::"+s]; exists {
            structmapslock.RUnlock()
            return alias
        }
        structmapslock.RUnlock()
        ffiStructLock.RLock()
        if _, exists := ffiStructDefinitions[alias+"::"+s]; exists {
            ffiStructLock.RUnlock()
            return alias
        }
        ffiStructLock.RUnlock()
    }
    return ""
}

func uc_match_struct(s string) string {
    if strings.HasPrefix(s, "std::") {
        return ""
    }
    chain := currentUseChain()
    if len(chain) <= 2 {
        return matchStructInChain(chain, s)
    }
    ns, _, _ := ucCached(&ucStructCache, s, func(chain []string) (string, any, bool) {
        v := matchStructInChain(chain, s)
        return v, nil, v != ""
    })
    return ns
}

func matchCFuncInChain(chain []string, s string) string {
    for _, alias := range chain {
        if _, exists := GetDeclaredSignature(alias, s); exists {
            return alias
        }
    }
    return ""
}

func uc_match_c_func(s string) string {
    if strings.HasPrefix(s, "std::") {
        return ""
    }
    chain := currentUseChain()
    if len(chain) <= 2 {
        return matchCFuncInChain(chain, s)
    }
    ns, _, _ := ucCached(&ucCFuncCache, s, func(chain []string) (string, any, bool) {
        v := matchCFuncInChain(chain, s)
        return v, nil, v != ""
    })
    return ns
}

// uc_match_ffi_struct resolves a bare struct name through the use chain
// and returns the fully qualified name (namespace::structName).
// Returns empty string if not found in any namespace.
func uc_match_ffi_struct(s string) string {
    if strings.Contains(s, "::") {
        return s // Already qualified
    }
    if namespace := uc_match_struct(s); namespace != "" {
        return namespace + "::" + s
    }
    return "" // Not found in any namespace
}

// uc_match_typedef searches for a typedef through the use chain
// Returns the library namespace where the typedef is defined, or empty string if not found
func uc_match_typedef(typeName string) string {
    if strings.HasPrefix(typeName, "std::") {
        return ""
    }
    ns, _, _ := ucCached(&ucTypedefCache, typeName, func(chain []string) (string, any, bool) {
        for _, alias := range chain {
            moduleTypedefsLock.RLock()
            if moduleTypedefs[alias] != nil {
                if _, exists := moduleTypedefs[alias][typeName]; exists {
                    moduleTypedefsLock.RUnlock()
                    return alias, nil, true
                }
            }
            moduleTypedefsLock.RUnlock()
        }
        return "", nil, false
    })
    return ns
}
