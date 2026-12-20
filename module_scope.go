package main

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
)

// moduleScope holds variables declared with `static` at module top level.
// Each canonical module file gets one persistent scope; aliases point at the
// same scope.
type moduleScope struct {
	key       string // canonical module file path
	namespace string // primary imported alias/name
	ident      []Variable
	bindings   map[string]uint64
	bindMu     sync.Mutex
	hasStatics bool
	frozen     int32
}

var moduleScopesMu sync.RWMutex
var moduleScopes = make(map[string]*moduleScope)        // canonical key -> scope
var moduleScopesByAlias = make(map[string]*moduleScope) // imported alias -> scope (not locked; mutated under moduleScopesMu)
var moduleRootScopes = make(map[uint32]*moduleScope)    // module load root functionspace -> scope
var hasAnyModuleScopes int32

// staticVarLock serializes reads/writes of persistent static/global bindings.
// staticLockState tracks reentrant write ownership per execution context so
// an assignment expression can hold the write lock while evaluating its RHS.
var staticVarLock sync.RWMutex

type staticLockStateKey struct{}

type staticLockState struct {
	writeDepth int
}

func newStaticContext(ctx context.Context) (context.Context, *staticLockState) {
	if ctx == nil {
		ctx = context.Background()
	}
	if st, ok := ctx.Value(staticLockStateKey{}).(*staticLockState); ok && st != nil {
		return ctx, st
	}
	st := &staticLockState{}
	return context.WithValue(ctx, staticLockStateKey{}, st), st
}

type staticLockHandle struct {
	st     *staticLockState
	locked bool
	write  bool
}

func (h staticLockHandle) release() {
	if !h.locked {
		return
	}
	if h.write {
		if h.st != nil {
			h.st.writeDepth--
			if h.st.writeDepth == 0 {
				staticVarLock.Unlock()
			}
		} else {
			staticVarLock.Unlock()
		}
		return
	}
	staticVarLock.RUnlock()
}

func staticAcquireWrite(st *staticLockState) staticLockHandle {
	if st != nil && st.writeDepth > 0 {
		st.writeDepth++
		return staticLockHandle{st: st, locked: true, write: true}
	}
	staticVarLock.Lock()
	if st != nil {
		st.writeDepth = 1
	}
	return staticLockHandle{st: st, locked: true, write: true}
}

func staticAcquireRead(st *staticLockState) staticLockHandle {
	if st != nil && st.writeDepth > 0 {
		return staticLockHandle{}
	}
	staticVarLock.RLock()
	return staticLockHandle{st: st, locked: true, write: false}
}

func canonicalModuleKey(loc string) string {
	abs, err := filepath.Abs(loc)
	if err != nil {
		return filepath.Clean(loc)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(abs)
}

// registerModuleScope returns the existing scope for key or creates one, and
// associates alias with it.
func registerModuleScope(key, alias string) *moduleScope {
	key = canonicalModuleKey(key)
	moduleScopesMu.Lock()
	defer moduleScopesMu.Unlock()
	sc := moduleScopes[key]
	if sc == nil {
		sc = &moduleScope{
			key:       key,
			namespace: alias,
			ident:     make([]Variable, identInitialSize),
			bindings:  make(map[string]uint64),
		}
		moduleScopes[key] = sc
	}
	if alias != "" {
		moduleScopesByAlias[alias] = sc
	}
	return sc
}

func registerModuleRootFS(fs uint32, sc *moduleScope) {
	moduleScopesMu.Lock()
	moduleRootScopes[fs] = sc
	moduleScopesMu.Unlock()
}

func unregisterModuleRootFS(fs uint32) {
	moduleScopesMu.Lock()
	delete(moduleRootScopes, fs)
	moduleScopesMu.Unlock()
}

func isModuleRootFS(fs uint32) bool {
	moduleScopesMu.RLock()
	_, ok := moduleRootScopes[fs]
	moduleScopesMu.RUnlock()
	return ok
}

func bindModuleAlias(alias string, key string) *moduleScope {
	key = canonicalModuleKey(key)
	moduleScopesMu.Lock()
	defer moduleScopesMu.Unlock()
	sc := moduleScopes[key]
	if sc != nil && alias != "" {
		moduleScopesByAlias[alias] = sc
	}
	return sc
}

func scopeForAlias(alias string) *moduleScope {
	if alias == "" {
		return nil
	}
	moduleScopesMu.RLock()
	sc := moduleScopesByAlias[alias]
	moduleScopesMu.RUnlock()
	return sc
}

// bindName ensures a slot exists for name and returns its index.
func (ms *moduleScope) bindName(name string) uint64 {
	if atomic.LoadInt32(&ms.frozen) != 0 {
		if bin, ok := ms.bindings[name]; ok {
			return bin
		}
	}
	ms.bindMu.Lock()
	defer ms.bindMu.Unlock()
	if bin, ok := ms.bindings[name]; ok {
		return bin
	}
	bin := uint64(len(ms.bindings))
	ms.bindings[name] = bin
	ms.hasStatics = true
	atomic.StoreInt32(&hasAnyModuleScopes, 1)
	if bin >= uint64(len(ms.ident)) {
		newident := make([]Variable, bin+identGrowthSize)
		copy(newident, ms.ident)
		ms.ident = newident
	}
	return bin
}

func (ms *moduleScope) slot(name string) (uint64, bool) {
	if atomic.LoadInt32(&ms.frozen) != 0 {
		bin, ok := ms.bindings[name]
		return bin, ok
	}
	ms.bindMu.Lock()
	bin, ok := ms.bindings[name]
	ms.bindMu.Unlock()
	return bin, ok
}

func (ms *moduleScope) freeze() {
	atomic.StoreInt32(&ms.frozen, 1)
}

func (ms *moduleScope) has(name string) bool {
	_, ok := ms.slot(name)
	return ok
}

// get returns a copy of the variable binding. Binding metadata and values are
// read under the shared static lock so concurrent writes do not race.
func (ms *moduleScope) get(name string, st *staticLockState) (Variable, bool) {
	bin, ok := ms.slot(name)
	if !ok || bin >= uint64(len(ms.ident)) {
		return Variable{}, false
	}
	// Const bindings are immutable after module initialization, so their slot
	// can be read without taking the shared static RWMutex.
	if atomic.LoadInt32(&ms.frozen) != 0 {
		v := ms.ident[bin]
		if v.declared && v.readonly {
			return v, true
		}
	}
	unlock := staticAcquireRead(st)
	defer unlock.release()
	if !ms.ident[bin].declared {
		return Variable{}, false
	}
	return ms.ident[bin], true
}

func (ms *moduleScope) value(name string, st *staticLockState) (any, bool) {
	v, ok := ms.get(name, st)
	if !ok {
		return nil, false
	}
	return v.IValue, true
}

// set writes value to an existing static binding. Const bindings reject writes.
func (ms *moduleScope) set(name string, value any, st *staticLockState) error {
	unlock := staticAcquireWrite(st)
	defer unlock.release()
	return ms.setLocked(name, value)
}

// setLocked assumes the caller holds the static write lock.
func (ms *moduleScope) setLocked(name string, value any) error {
	bin, ok := ms.slot(name)
	if !ok {
		return fmt.Errorf("static variable '%s' is not declared", name)
	}
	if bin >= uint64(len(ms.ident)) || !ms.ident[bin].declared {
		return fmt.Errorf("static variable '%s' used before initialization", name)
	}
	if ms.ident[bin].readonly {
		return fmt.Errorf("cannot assign to const binding '%s'", name)
	}
	vset(&Token{tokType: Identifier, tokText: name, bindpos: bin}, 4, &ms.ident, name, value)
	return nil
}

func (ms *moduleScope) setReadonly(name string) {
	if bin, ok := ms.slot(name); ok && bin < uint64(len(ms.ident)) {
		ms.ident[bin].readonly = true
	}
}

// discoverModuleStatics scans module top-level phrases for `static` and
// `static const` declarations so slots are known before any module function is
// executed or compiled.
func discoverModuleStatics(ms *moduleScope, phrases []Phrase) error {
	if ms == nil {
		return nil
	}
	defer ms.freeze()
	for _, phrase := range phrases {
		if len(phrase.Tokens) == 0 || phrase.Tokens[0].tokType != C_Static {
			continue
		}
		if len(phrase.Tokens) < 2 {
			return fmt.Errorf("STATIC requires a variable name or CONST")
		}
		declStart := 1
		if phrase.Tokens[1].tokType == C_Const {
			declStart = 2
		} else if phrase.Tokens[1].tokType != Identifier {
			return fmt.Errorf("STATIC declarations use `static name` or `static const name`")
		}
		expectingComma := false
		foundName := false
		for i := declStart; i < len(phrase.Tokens); i++ {
			tok := phrase.Tokens[i]
			switch tok.tokType {
			case Identifier:
				if expectingComma {
					return fmt.Errorf("invalid static declaration near '%s'", tok.tokText)
				}
				ms.bindName(tok.tokText)
				foundName = true
				expectingComma = true
			case O_Comma:
				if !expectingComma {
					return fmt.Errorf("unexpected comma in static declaration")
				}
				expectingComma = false
			default:
				goto doneDecl
			}
		}
	doneDecl:
		if !foundName {
			return fmt.Errorf("static declaration requires a variable name")
		}
	}
	return nil
}

// lookupStaticInNamespace returns the value of alias::name if alias maps to a
// moduleScope with a declared static binding.
func lookupStaticInNamespace(alias, name string, st *staticLockState) (Variable, bool) {
	sc := scopeForAlias(alias)
	if sc == nil || !sc.hasStatics {
		return Variable{}, false
	}
	return sc.get(name, st)
}

// lookupStaticCurrentOrUse resolves an unqualified static binding in the
// current module namespace first, then through the USE chain.
func lookupStaticWithScope(primary *moduleScope, namespace, name string, st *staticLockState) (Variable, bool) {
	if atomic.LoadInt32(&hasAnyModuleScopes) == 0 {
		return Variable{}, false
	}
	sc := primary
	if sc == nil {
		sc = scopeForAlias(namespace)
	}
	if sc != nil && sc.hasStatics {
		if v, ok := sc.get(name, st); ok {
			return v, true
		}
	}
	chainlock.RLock()
	chain := append([]string(nil), uchain...)
	chainlock.RUnlock()
	for _, alias := range chain {
		if alias == namespace {
			continue
		}
		if cs := scopeForAlias(alias); cs != nil && cs.hasStatics {
			if v, ok := cs.get(name, st); ok {
				return v, true
			}
		}
	}
	return Variable{}, false
}

func lookupStaticCurrentOrUse(namespace, name string, st *staticLockState) (Variable, bool) {
	return lookupStaticWithScope(nil, namespace, name, st)
}

// staticTargetTokens resolves the root of an assignment LHS to a module static
// binding, respecting local shadowing and explicit namespace qualification.
func (p *leparser) staticTargetTokens(lhs []Token, ident *[]Variable) (*moduleScope, string, uint64, bool) {
	if atomic.LoadInt32(&hasAnyModuleScopes) == 0 || len(lhs) == 0 || lhs[0].tokType != Identifier {
		return nil, "", 0, false
	}
	if len(lhs) >= 2 && lhs[1].tokType == SYM_DoubleColon {
		if len(lhs) < 3 || lhs[2].tokType != Identifier {
			return nil, "", 0, false
		}
		sc := scopeForAlias(lhs[0].tokText)
		if sc == nil {
			return nil, "", 0, false
		}
		name := lhs[2].tokText
		bin, ok := sc.slot(name)
		if !ok {
			return nil, "", 0, false
		}
		return sc, name, bin, true
	}
	// A declared local/parameter shadows a module static.
	if ident != nil && ident != &mident {
		tb := lhs[0].bindpos
		if tb < uint64(len(*ident)) && (*ident)[tb].declared && (*ident)[tb].IName == lhs[0].tokText {
			return nil, "", 0, false
		}
	}
	sc := p.moduleScope
	if sc == nil {
		sc = scopeForAlias(p.namespace)
	}
	if sc == nil {
		return nil, "", 0, false
	}
	name := lhs[0].tokText
	bin, ok := sc.slot(name)
	if !ok {
		return nil, "", 0, false
	}
	return sc, name, bin, true
}

// lockStaticForTokens acquires the static write lock when the token stream is
// an assignment/update targeting a static binding. The returned release func
// must always be called.
func (p *leparser) lockStaticForTokens(tks []Token, lfs uint32) staticLockHandle {
	if atomic.LoadInt32(&hasAnyModuleScopes) == 0 || len(tks) < 2 {
		return staticLockHandle{}
	}
	if lfs == p.mident && !(tks[0].tokType == Identifier && len(tks) > 1 && tks[1].tokType == SYM_DoubleColon) {
		return staticLockHandle{}
	}
	// post-inc/dec: x++ / x--
	if len(tks) == 2 && (tks[1].tokType == SYM_PP || tks[1].tokType == SYM_MM) {
		if _, _, _, ok := p.staticTargetTokens(tks[:1], p.ident); ok {
			return staticAcquireWrite(p.staticState)
		}
		return staticLockHandle{}
	}
	depth := 0
	eq := -1
	for i, t := range tks {
		switch t.tokType {
		case LParen, LeftSBrace:
			depth++
		case RParen, RightSBrace:
			if depth > 0 {
				depth--
			}
		}
		if depth == 0 {
			switch t.tokType {
			case O_Assign, SYM_PLE, SYM_MIE, SYM_MUE, SYM_DIE, SYM_MOE:
				eq = i
			}
			if eq >= 0 {
				break
			}
		}
	}
	if eq <= 0 {
		return staticLockHandle{}
	}
	if _, _, _, ok := p.staticTargetTokens(tks[:eq], p.ident); ok {
		return staticAcquireWrite(p.staticState)
	}
	return staticLockHandle{}
}

// prepareStaticAssignee rewrites a root static binding reference to use the
// module scope's ident array and slot index. Returns updated tokens and ident.
func (p *leparser) prepareStaticAssignee(assignee []Token, lident *[]Variable) ([]Token, *[]Variable, bool) {
	sc, name, bin, ok := p.staticTargetTokens(assignee, lident)
	if !ok {
		return assignee, lident, false
	}
	if bin >= uint64(len(sc.ident)) || !sc.ident[bin].declared {
		panic(fmt.Errorf("static variable '%s' used before initialization", name))
	}
	// Qualified form rx::name is handled separately for direct assignment.
	if len(assignee) >= 2 && assignee[1].tokType == SYM_DoubleColon {
		return assignee, lident, false
	}
	ntoks := make([]Token, len(assignee))
	copy(ntoks, assignee)
	ntoks[0].bindpos = bin
	return ntoks, &sc.ident, true
}

func (p *leparser) lookupStaticScopeAndVar(name string) (*moduleScope, Variable, bool) {
	if atomic.LoadInt32(&hasAnyModuleScopes) == 0 {
		return nil, Variable{}, false
	}
	if sc := p.moduleScope; sc != nil && sc.hasStatics {
		if v, ok := sc.get(name, p.staticState); ok {
			return sc, v, true
		}
	}
	chainlock.RLock()
	chain := append([]string(nil), uchain...)
	chainlock.RUnlock()
	for _, alias := range chain {
		if sc := scopeForAlias(alias); sc != nil && sc.hasStatics {
			if v, ok := sc.get(name, p.staticState); ok {
				return sc, v, true
			}
		}
	}
	return nil, Variable{}, false
}
