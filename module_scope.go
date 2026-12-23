package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

// moduleScope holds persistent variables declared with `static` / `static const`.
// Static bindings are owned by a namespace; modules that place themselves into
// a shared namespace share that namespace's static scope.
type moduleScope struct {
	namespace  string // namespace owning these static bindings
	ident      []Variable
	bindings   map[string]uint64
	bindMu     sync.RWMutex
	hasStatics bool
}

var moduleScopesMu sync.RWMutex
var moduleScopes = make(map[string]*moduleScope) // namespace -> persistent static scope
var moduleRootFS = make(map[uint32]bool)         // module load root functionspaces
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

func getOrCreateNamespaceScope(ns string) *moduleScope {
	if ns == "" {
		ns = "main"
	}
	moduleScopesMu.Lock()
	defer moduleScopesMu.Unlock()
	sc := moduleScopes[ns]
	if sc == nil {
		sc = &moduleScope{
			namespace: ns,
			ident:     make([]Variable, identInitialSize),
			bindings:  make(map[string]uint64),
		}
		moduleScopes[ns] = sc
	}
	return sc
}

func registerModuleRootFS(fs uint32) {
	moduleScopesMu.Lock()
	moduleRootFS[fs] = true
	moduleScopesMu.Unlock()
}

func isModuleRootFS(fs uint32) bool {
	moduleScopesMu.RLock()
	ok := moduleRootFS[fs]
	moduleScopesMu.RUnlock()
	return ok
}

func scopeForNamespace(ns string) *moduleScope {
	if ns == "" {
		return nil
	}
	moduleScopesMu.RLock()
	sc := moduleScopes[ns]
	moduleScopesMu.RUnlock()
	if sc != nil {
		return sc
	}
	// Only module aliases can redirect to a module scope. Built-in category
	// namespaces and "main" have no module static scope, so avoid snapshot/map
	// work on the VM expression hot path when no module aliases are installed.
	snap := currentUseSnapshot()
	if len(snap.moduleAliases) == 0 {
		return nil
	}
	canonical, ok := snap.moduleAliases[ns]
	if !ok || canonical == ns {
		return nil
	}
	moduleScopesMu.RLock()
	sc = moduleScopes[canonical]
	moduleScopesMu.RUnlock()
	return sc
}

// bindName ensures a slot exists for name and returns its index.
func (ms *moduleScope) bindName(name string) uint64 {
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
	ms.bindMu.RLock()
	bin, ok := ms.bindings[name]
	ms.bindMu.RUnlock()
	return bin, ok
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

// unset clears a mutable static binding, allowing a later static declaration
// in the same namespace. Const bindings cannot be unset.
func (ms *moduleScope) unset(name string, st *staticLockState) error {
	unlock := staticAcquireWrite(st)
	defer unlock.release()
	bin, ok := ms.slot(name)
	if !ok || bin >= uint64(len(ms.ident)) || !ms.ident[bin].declared {
		return nil
	}
	if ms.ident[bin].readonly {
		return fmt.Errorf("cannot unset const binding '%s'", name)
	}
	ms.ident[bin] = Variable{declared: false}
	return nil
}

func (ms *moduleScope) setReadonly(name string) {
	if bin, ok := ms.slot(name); ok && bin < uint64(len(ms.ident)) {
		ms.ident[bin].readonly = true
	}
}

// discoverModuleStatics scans module top-level phrases for `static` and
// `static const` declarations so slots are known before module functions are
// compiled. Top-level NAMESPACE statements are tracked in order.
func discoverModuleStatics(startNamespace string, phrases []Phrase) error {
	curNS := startNamespace
	if curNS == "" {
		curNS = "main"
	}
	inDef := 0
	for _, phrase := range phrases {
		if len(phrase.Tokens) == 0 {
			continue
		}
		switch phrase.Tokens[0].tokType {
		case C_Define:
			inDef++
			continue
		case C_Enddef:
			if inDef > 0 {
				inDef--
			}
			continue
		}
		if inDef > 0 {
			continue
		}
		if phrase.Tokens[0].tokType == C_Namespace && len(phrase.Tokens) >= 2 {
			curNS = phrase.Tokens[1].tokText
			continue
		}
		if phrase.Tokens[0].tokType != C_Static {
			continue
		}
		ms := getOrCreateNamespaceScope(curNS)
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
	sc := scopeForNamespace(alias)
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
		sc = scopeForNamespace(namespace)
	}
	if sc != nil && sc.hasStatics {
		if v, ok := sc.get(name, st); ok {
			return v, true
		}
	}
	chain := currentUseChain()
	for _, alias := range chain {
		if alias == namespace {
			continue
		}
		if cs := scopeForNamespace(alias); cs != nil && cs.hasStatics {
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
		canonicalNS, ok := canonicalNamespaceForSourceFrom(lhs[0].tokText, p.namespace)
		if !ok {
			return nil, "", 0, false
		}
		sc := scopeForNamespace(canonicalNS)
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
		sc = scopeForNamespace(p.namespace)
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
	chain := currentUseChain()
	for _, alias := range chain {
		if sc := scopeForNamespace(alias); sc != nil && sc.hasStatics {
			if v, ok := sc.get(name, p.staticState); ok {
				return sc, v, true
			}
		}
	}
	return nil, Variable{}, false
}
