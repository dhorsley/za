package main

import (
	"fmt"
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

// Immutable USE-chain and namespace-alias snapshot. Readers load the pointer
// lock-free; mutators publish a new snapshot under chainlock.
type useSnapshot struct {
	chain []string
	stack [][]string

	// Public namespace aliases. Module canonical identities are the initial
	// module alias strings; category canonical identities are category keys.
	moduleAliases            map[string]string           // public alias -> canonical module identity
	moduleCanonicalAliases   map[string]string           // canonical module identity -> public alias
	categoryAliases          map[string]string           // public alias -> canonical category
	categoryCanonicalAliases map[string]string           // canonical category -> public alias
	categoryInfos            map[string]*stdCategoryInfo // public alias -> category table
}

var chainlock sync.Mutex
var useSnap atomic.Pointer[useSnapshot]

// namespaceRegistrationOpen closes permanently once runtime execution begins
// (user/stdlib/C/category calls, async task launches, or module-state access).
// Namespace alias reassignment is only a registration-time operation.
var namespaceRegistrationOpen int32 = 1

func namespaceRegistrationWindowOpen() bool {
	return atomic.LoadInt32(&namespaceRegistrationOpen) != 0
}

func closeNamespaceRegistrationWindow() {
	atomic.StoreInt32(&namespaceRegistrationOpen, 0)
}

func resetNamespaceRegistrationWindow() {
	atomic.StoreInt32(&namespaceRegistrationOpen, 1)
}

func currentUseSnapshot() *useSnapshot {
	if s := useSnap.Load(); s != nil {
		return s
	}
	return &useSnapshot{}
}

func publishUseSnapshot(chain []string, stack [][]string) {
	prev := currentUseSnapshot()
	useSnap.Store(&useSnapshot{
		chain:                    chain,
		stack:                    stack,
		moduleAliases:            prev.moduleAliases,
		moduleCanonicalAliases:   prev.moduleCanonicalAliases,
		categoryAliases:          prev.categoryAliases,
		categoryCanonicalAliases: prev.categoryCanonicalAliases,
		categoryInfos:            prev.categoryInfos,
	})
	bumpSymbolGeneration()
}

func cloneAliasMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func initializeCategoryNamespaceAliases(categoryNames map[string]*stdCategoryInfo) {
	chainlock.Lock()
	snap := currentUseSnapshot()
	pub := make(map[string]string, len(categoryNames))
	canon := make(map[string]string, len(categoryNames))
	infos := make(map[string]*stdCategoryInfo, len(categoryNames))
	for name, info := range categoryNames {
		pub[name] = name
		canon[name] = name
		infos[name] = info
	}
	useSnap.Store(&useSnapshot{
		chain:                    snap.chain,
		stack:                    snap.stack,
		moduleAliases:            snap.moduleAliases,
		moduleCanonicalAliases:   snap.moduleCanonicalAliases,
		categoryAliases:          pub,
		categoryCanonicalAliases: canon,
		categoryInfos:            infos,
	})
	chainlock.Unlock()
}

func registerModuleNamespaceAlias(canonical string) {
	if canonical == "" {
		return
	}
	chainlock.Lock()
	snap := currentUseSnapshot()
	pub := cloneAliasMap(snap.moduleAliases)
	canon := cloneAliasMap(snap.moduleCanonicalAliases)
	if existing, exists := canon[canonical]; exists {
		pub[existing] = canonical
		chainlock.Unlock()
		return
	}
	pub[canonical] = canonical
	canon[canonical] = canonical
	useSnap.Store(&useSnapshot{
		chain:                    snap.chain,
		stack:                    snap.stack,
		moduleAliases:            pub,
		moduleCanonicalAliases:   canon,
		categoryAliases:          snap.categoryAliases,
		categoryCanonicalAliases: snap.categoryCanonicalAliases,
		categoryInfos:            snap.categoryInfos,
	})
	chainlock.Unlock()
	bumpSymbolGeneration()
}

func moduleAliasCanonical(name string) (string, bool) {
	snap := currentUseSnapshot()
	canonical, ok := snap.moduleAliases[name]
	return canonical, ok
}

func isReleasedModuleCanonical(name string) bool {
	snap := currentUseSnapshot()
	alias, exists := snap.moduleCanonicalAliases[name]
	if !exists {
		return false
	}
	return alias != name
}

func isReleasedNamespaceCanonical(name string) bool {
	snap := currentUseSnapshot()
	// A reused public alias is active, not a released canonical identity.
	if _, exists := snap.moduleAliases[name]; exists {
		return false
	}
	if _, exists := snap.categoryAliases[name]; exists {
		return false
	}
	if alias, exists := snap.moduleCanonicalAliases[name]; exists && alias != name {
		return true
	}
	if alias, exists := snap.categoryCanonicalAliases[name]; exists && alias != name {
		return true
	}
	return false
}

func categoryAliasCanonical(name string) (string, bool) {
	snap := currentUseSnapshot()
	canonical, ok := snap.categoryAliases[name]
	return canonical, ok
}

func isPublicModuleOrLegacyNamespace(name string) bool {
	snap := currentUseSnapshot()
	if _, ok := snap.moduleAliases[name]; ok {
		return true
	}
	if _, managed := snap.moduleCanonicalAliases[name]; managed {
		return false
	}
	if modlist[name] {
		return true
	}
	return false
}

func replaceChainAlias(chain []string, oldAlias, newAlias string) []string {
	changed := false
	for _, entry := range chain {
		if entry == oldAlias {
			changed = true
			break
		}
	}
	if !changed {
		return chain
	}
	out := make([]string, len(chain))
	for i, entry := range chain {
		if entry == oldAlias {
			out[i] = newAlias
		} else {
			out[i] = entry
		}
	}
	return out
}

func replaceStackAlias(stack [][]string, oldAlias, newAlias string) [][]string {
	out := make([][]string, len(stack))
	for i, chain := range stack {
		out[i] = replaceChainAlias(chain, oldAlias, newAlias)
	}
	return out
}

func reassignNamespaceAlias(oldName, newName string) error {
	if newName == "" {
		return fmt.Errorf("namespace alias cannot be empty")
	}
	if newName == "std" || newName == "main" || newName == "global" {
		return fmt.Errorf("namespace alias '%s' is reserved", newName)
	}
	chainlock.Lock()
	snap := currentUseSnapshot()

	kind := ""
	canonical := ""
	oldPublic := oldName
	if c, ok := snap.moduleAliases[oldName]; ok {
		kind = "module"
		canonical = c
		oldPublic = oldName
	} else if c, ok := snap.categoryAliases[oldName]; ok {
		kind = "category"
		canonical = c
		oldPublic = oldName
	} else if alias, ok := snap.moduleCanonicalAliases[oldName]; ok {
		kind = "module"
		canonical = oldName
		oldPublic = alias
	} else if alias, ok := snap.categoryCanonicalAliases[oldName]; ok {
		kind = "category"
		canonical = oldName
		oldPublic = alias
	}
	if kind == "" {
		chainlock.Unlock()
		cModuleAliasMapLock.RLock()
		_, isC := cModuleAliasMap[oldName]
		cModuleAliasMapLock.RUnlock()
		if isC || loadedCLibraries[oldName] != nil {
			return fmt.Errorf("namespace alias reassignment is not supported for C/FFI namespace '%s'", oldName)
		}
		return fmt.Errorf("unknown namespace '%s'", oldName)
	}
	if newName == oldPublic {
		chainlock.Unlock()
		return fmt.Errorf("namespace '%s' already uses alias '%s'", canonical, newName)
	}
	if _, exists := snap.moduleAliases[newName]; exists {
		chainlock.Unlock()
		return fmt.Errorf("namespace alias '%s' is already in use", newName)
	}
	if _, exists := snap.categoryAliases[newName]; exists {
		chainlock.Unlock()
		return fmt.Errorf("namespace alias '%s' is already in use", newName)
	}
	// Module canonical identities remain reserved because module function/static
	// storage is keyed by canonical module identity. Category canonical names
	// are not reserved: once a category's public alias moves, its former name
	// may be assigned to another namespace as a public alias.
	if _, exists := snap.moduleCanonicalAliases[newName]; exists && newName != canonical {
		chainlock.Unlock()
		return fmt.Errorf("namespace alias '%s' is a reserved module canonical identity", newName)
	}
	if modlist[newName] {
		chainlock.Unlock()
		return fmt.Errorf("namespace alias '%s' is already in use", newName)
	}
	cModuleAliasMapLock.RLock()
	_, cExists := cModuleAliasMap[newName]
	cModuleAliasMapLock.RUnlock()
	if cExists || loadedCLibraries[newName] != nil {
		chainlock.Unlock()
		return fmt.Errorf("namespace alias '%s' is already in use", newName)
	}
	if scopeForNamespace(newName) != nil {
		chainlock.Unlock()
		return fmt.Errorf("namespace alias '%s' is already in use", newName)
	}
	var symbolCollision bool
	fnlookup.m.Range(func(key, value any) bool {
		if k, ok := key.(string); ok && strings.HasPrefix(k, newName+"::") {
			symbolCollision = true
			return false
		}
		return true
	})
	if symbolCollision {
		chainlock.Unlock()
		return fmt.Errorf("namespace alias '%s' is already in use", newName)
	}
	if kind == "category" {
		info := stdCategories[canonical]
		if info != nil && len(info.enums) > 0 {
			globlock.Lock()
			for bareName := range info.enums {
				oldKey := oldPublic + "::" + bareName
				newKey := newName + "::" + bareName
				if def, exists := enum[oldKey]; exists {
					delete(enum, oldKey)
					enum[newKey] = def
				} else if def, exists := enum["std::"+bareName]; exists {
					enum[newKey] = def
				}
			}
			globlock.Unlock()
		}
	} else if kind == "module" {
		globlock.Lock()
		prefix := oldPublic + "::"
		newKeys := make(map[string]*enum_s)
		for key, def := range enum {
			if len(key) <= len(prefix) || key[:len(prefix)] != prefix {
				continue
			}
			suffix := key[len(prefix):]
			if oldPublic != canonical {
				delete(enum, key)
			}
			newKeys[newName+"::"+suffix] = def
		}
		for key, def := range newKeys {
			enum[key] = def
		}
		globlock.Unlock()
	}

	var newModPub, newModCanon, newCatPub, newCatCanon map[string]string
	var newCatInfos map[string]*stdCategoryInfo
	if kind == "module" {
		newModPub = cloneAliasMap(snap.moduleAliases)
		newModCanon = cloneAliasMap(snap.moduleCanonicalAliases)
		delete(newModPub, oldPublic)
		newModPub[newName] = canonical
		newModCanon[canonical] = newName
		newCatPub = snap.categoryAliases
		newCatCanon = snap.categoryCanonicalAliases
		newCatInfos = snap.categoryInfos
	} else {
		newModPub = snap.moduleAliases
		newModCanon = snap.moduleCanonicalAliases
		newCatPub = cloneAliasMap(snap.categoryAliases)
		newCatCanon = cloneAliasMap(snap.categoryCanonicalAliases)
		delete(newCatPub, oldPublic)
		newCatPub[newName] = canonical
		newCatCanon[canonical] = newName
		newCatInfos = make(map[string]*stdCategoryInfo, len(snap.categoryInfos))
		for k, v := range snap.categoryInfos {
			if k != oldPublic {
				newCatInfos[k] = v
			}
		}
		if info := snap.categoryInfos[oldPublic]; info != nil {
			newCatInfos[newName] = info
		} else if info := stdCategories[canonical]; info != nil {
			newCatInfos[newName] = info
		}
	}
	chain := replaceChainAlias(snap.chain, oldPublic, newName)
	stack := replaceStackAlias(snap.stack, oldPublic, newName)
	useSnap.Store(&useSnapshot{
		chain:                    chain,
		stack:                    stack,
		moduleAliases:            newModPub,
		moduleCanonicalAliases:   newModCanon,
		categoryAliases:          newCatPub,
		categoryCanonicalAliases: newCatCanon,
		categoryInfos:            newCatInfos,
	})
	chainlock.Unlock()
	bumpSymbolGeneration()
	return nil
}

// currentUseChain returns the immutable current use-chain slice.
func currentUseChain() []string {
	return currentUseSnapshot().chain
}

func uc_add(s string) bool {
	if isReleasedNamespaceCanonical(s) {
		return false
	}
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
	if isReleasedNamespaceCanonical(s) {
		return false
	}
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
		lookupAlias := alias
		if canonical, ok := moduleAliasCanonical(alias); ok {
			lookupAlias = canonical
		} else if isReleasedModuleCanonical(alias) {
			continue
		}
		if fnlookup.lmexists(lookupAlias + "::" + s) {
			return lookupAlias
		}
		if lib, exists := loadedCLibraries[lookupAlias]; exists {
			if _, symbolExists := lib.Symbols[s]; symbolExists {
				return lookupAlias
			}
		}
	}
	return ""
}

type chainFuncKind uint8

const (
	chainFuncNone chainFuncKind = iota
	chainFuncUser
	chainFuncC
	chainFuncCategory
)

type chainFuncMatch struct {
	namespace string
	kind      chainFuncKind
	fn        ExpressionFunction
}

var ucCallableCache sync.Map

func matchCallableInChain(chain []string, s string) *chainFuncMatch {
	if len(chain) == 0 {
		return nil
	}
	snap := currentUseSnapshot()
	for _, alias := range chain {
		lookupAlias := alias
		if canonical, ok := snap.moduleAliases[alias]; ok {
			lookupAlias = canonical
		} else if cat, isCatAlias := snap.categoryInfos[alias]; isCatAlias {
			// A public category alias is checked before released canonical
			// module/category identities. modlist shadows categories loaded as
			// legacy C modules under the same name.
			if len(modlist) == 0 || !modlist[alias] {
				if cat != nil && cat.functions != nil {
					if fn, exists := cat.functions[s]; exists {
						return &chainFuncMatch{namespace: alias, kind: chainFuncCategory, fn: fn}
					}
				}
				// An active category alias without this function shadows
				// legacy lookups for this chain entry.
				continue
			}
		} else if isReleasedModuleCanonical(alias) {
			continue
		} else if pub, managed := snap.categoryCanonicalAliases[alias]; managed && pub != alias {
			continue
		}
		if fnlookup.lmexists(lookupAlias + "::" + s) {
			return &chainFuncMatch{namespace: lookupAlias, kind: chainFuncUser}
		}
		if lib, exists := loadedCLibraries[lookupAlias]; exists {
			if _, symbolExists := lib.Symbols[s]; symbolExists {
				return &chainFuncMatch{namespace: lookupAlias, kind: chainFuncC}
			}
		}
	}
	return nil
}

func uc_match_callable(s string) *chainFuncMatch {
	if strings.HasPrefix(s, "std::") {
		return nil
	}
	chain := currentUseChain()
	if len(chain) == 0 {
		return nil
	}
	if len(chain) <= 2 {
		return matchCallableInChain(chain, s)
	}
	_, val, found := ucCached(&ucCallableCache, s, func(chain []string) (string, any, bool) {
		m := matchCallableInChain(chain, s)
		if m == nil {
			return "", nil, false
		}
		return m.namespace, m, true
	})
	if !found {
		return nil
	}
	if m, ok := val.(*chainFuncMatch); ok {
		return m
	}
	return nil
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
		lookupAlias := alias
		if canonical, ok := moduleAliasCanonical(alias); ok {
			lookupAlias = canonical
		} else if isReleasedModuleCanonical(alias) {
			continue
		} else if _, isCategory := currentUseSnapshot().categoryAliases[alias]; isCategory {
			// Category enum aliases use the canonical category identity in enum keys.
			lookupAlias = alias
		}
		if _, found := enum[lookupAlias+"::"+s]; found {
			return lookupAlias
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
		lookupAlias := alias
		if canonical, ok := moduleAliasCanonical(alias); ok {
			lookupAlias = canonical
		} else if isReleasedModuleCanonical(alias) {
			continue
		}
		structmapslock.RLock()
		if _, exists := structmaps[lookupAlias+"::"+s]; exists {
			structmapslock.RUnlock()
			return lookupAlias
		}
		structmapslock.RUnlock()
		ffiStructLock.RLock()
		if _, exists := ffiStructDefinitions[lookupAlias+"::"+s]; exists {
			ffiStructLock.RUnlock()
			return lookupAlias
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
