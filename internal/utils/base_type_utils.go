package utils

import (
	"github.com/microsoft/TypeScript/tsc/shim/checker"
)

func MatchesTypeOrBaseType(typeChecker *checker.Checker, t *checker.Type, predicate func(*checker.Type) bool) bool {
	return matchesTypeOrBaseType(typeChecker, t, predicate, nil)
}

func matchesTypeOrBaseType(typeChecker *checker.Checker, t *checker.Type, predicate func(*checker.Type) bool, seen map[*checker.Type]struct{}) bool {
	if predicate(t) {
		return true
	}

	if t.IsIntersection() {
		if seen == nil {
			seen = map[*checker.Type]struct{}{}
		}
		if _, ok := seen[t]; ok {
			return false
		}
		seen[t] = struct{}{}
		for _, part := range t.Types() {
			if matchesTypeOrBaseType(typeChecker, part, predicate, seen) {
				return true
			}
		}
		return false
	}

	if !IsObjectType(t) {
		return false
	}

	target := t
	if checker.Type_objectFlags(t)&checker.ObjectFlagsReference != 0 {
		target = t.Target()
	}

	if checker.Type_objectFlags(target)&checker.ObjectFlagsClassOrInterface != 0 {
		baseTypes := checker.Checker_getBaseTypes(typeChecker, target)
		if len(baseTypes) == 0 {
			return false
		}
		if seen == nil {
			seen = map[*checker.Type]struct{}{}
		}
		if _, ok := seen[target]; ok {
			return false
		}
		seen[target] = struct{}{}
		for _, baseType := range baseTypes {
			if matchesTypeOrBaseType(typeChecker, baseType, predicate, seen) {
				return true
			}
		}
	}

	return false
}
