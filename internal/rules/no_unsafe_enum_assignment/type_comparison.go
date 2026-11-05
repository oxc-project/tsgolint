package no_unsafe_enum_assignment

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

type typePair struct{ sender, receiver *checker.Type }

type comparisonVisit struct {
	typePair
	withinGenericMembers bool
}

const maximumTypeComparisonDepth = 5

type enumTypeChecker struct {
	checker        *checker.Checker
	genericTypes   map[*checker.Type]bool
	mismatches     map[typePair]bool
	alignedTargets map[typePair]bool
}

func (c *enumTypeChecker) constraint(t *checker.Type) *checker.Type {
	if constraint := checker.Checker_getBaseConstraintOfType(c.checker, t); constraint != nil {
		return constraint
	}
	return t
}

func (c *enumTypeChecker) typeArguments(t *checker.Type) []*checker.Type {
	if utils.IsTypeFlagSet(t, checker.TypeFlagsObject) && checker.Type_objectFlags(t)&checker.ObjectFlagsReference != 0 {
		return checker.Checker_getTypeArguments(c.checker, t)
	}
	return nil
}

// numberIndexType is the type t holds at a numeric index.
//
// For a union or an intersection it is read from the parts that are arrays or
// tuples only. Asking the checker for the index type of the whole union
// resolves its members (resolveUnionTypeMembers -> getUnionSignatures), which
// compares every signature of every member. On large generated types (an ORM
// client, say) that comparison exhausts the checker's instantiation budget,
// which only checkSourceElement and checkExpression reset, so every later
// instantiation returns the error type and the checker caches it: unrelated
// nodes linted afterwards read as `error`, and which ones depends on how files
// were spread across checkers. The other parts of a union are compared one by
// one in directMismatch, so nothing the rule reports is lost.
func (c *enumTypeChecker) numberIndexType(t *checker.Type) *checker.Type {
	if !utils.IsTypeFlagSet(t, checker.TypeFlagsUnionOrIntersection) {
		return c.checker.GetNumberIndexType(t)
	}
	var elements []*checker.Type
	for _, part := range t.Types() {
		if !checker.Checker_isArrayOrTupleType(c.checker, part) {
			continue
		}
		if element := c.checker.GetNumberIndexType(part); element != nil {
			elements = append(elements, element)
		}
	}
	switch {
	case len(elements) == 0:
		return nil
	case len(elements) == 1:
		return elements[0]
	case utils.IsTypeFlagSet(t, checker.TypeFlagsIntersection):
		return nil
	}
	return checker.Checker_getUnionTypeEx(c.checker, elements, checker.UnionReductionLiteral, nil, nil)
}

func (c *enumTypeChecker) isGeneric(t *checker.Type) bool {
	if generic, ok := c.genericTypes[t]; ok {
		return generic
	}
	c.genericTypes[t] = false
	generic := utils.IsTypeFlagSet(t, checker.TypeFlagsInstantiable)
	if !generic && utils.IsTypeFlagSet(t, checker.TypeFlagsUnionOrIntersection) {
		generic = slices.ContainsFunc(t.Types(), c.isGeneric)
	}
	if !generic && t.Alias() != nil {
		generic = slices.ContainsFunc(t.Alias().TypeArguments(), c.isGeneric)
	}
	if !generic {
		generic = slices.ContainsFunc(c.typeArguments(t), c.isGeneric)
	}
	c.genericTypes[t] = generic
	return generic
}

// typeArgumentsAligned reports whether the type arguments of instances of two
// generic types can be compared by position. For different generic types, the
// declared members are walked side by side: every type parameter of the
// receiver must meet the type parameter at the same position in the sender, and
// no type parameter may meet one at another position or another type.
func (c *enumTypeChecker) typeArgumentsAligned(senderTarget, receiverTarget *checker.Type) bool {
	if senderTarget == receiverTarget {
		return true
	}
	pair := typePair{senderTarget, receiverTarget}
	if aligned, ok := c.alignedTargets[pair]; ok {
		return aligned
	}
	walk := &alignmentWalk{
		checker:            c.checker,
		senderParameters:   senderTarget.AsInterfaceType().TypeParameters(),
		receiverParameters: receiverTarget.AsInterfaceType().TypeParameters(),
		visited:            make(map[typePair]bool),
	}
	walk.matched = make([]bool, len(walk.receiverParameters))
	walk.members(senderTarget, receiverTarget, 0)
	aligned := !walk.conflict && len(walk.senderParameters) == len(walk.receiverParameters) && !slices.Contains(walk.matched, false)
	c.alignedTargets[pair] = aligned
	return aligned
}

type alignmentWalk struct {
	checker            *checker.Checker
	senderParameters   []*checker.Type
	receiverParameters []*checker.Type
	visited            map[typePair]bool
	matched            []bool
	conflict           bool
}

func (w *alignmentWalk) members(sender, receiver *checker.Type, depth int) {
	for _, receiverProperty := range checker.Checker_getPropertiesOfType(w.checker, receiver) {
		if senderProperty := checker.Checker_getPropertyOfType(w.checker, sender, receiverProperty.Name); senderProperty != nil {
			w.types(checker.Checker_getTypeOfSymbol(w.checker, senderProperty), checker.Checker_getTypeOfSymbol(w.checker, receiverProperty), depth+1)
		}
	}
	senderElement, receiverElement := w.checker.GetNumberIndexType(sender), w.checker.GetNumberIndexType(receiver)
	if senderElement != nil && receiverElement != nil {
		w.types(senderElement, receiverElement, depth+1)
	}
}

func (w *alignmentWalk) types(sender, receiver *checker.Type, depth int) {
	if w.conflict || depth > maximumTypeComparisonDepth {
		return
	}
	senderIndex, receiverIndex := slices.Index(w.senderParameters, sender), slices.Index(w.receiverParameters, receiver)
	if senderIndex >= 0 || receiverIndex >= 0 {
		if senderIndex == receiverIndex {
			w.matched[receiverIndex] = true
		} else {
			w.conflict = true
		}
		return
	}
	pair := typePair{sender, receiver}
	if w.visited[pair] {
		return
	}
	w.visited[pair] = true
	if senderParts, receiverParts := utils.UnionTypeParts(sender), utils.UnionTypeParts(receiver); len(senderParts) > 1 || len(receiverParts) > 1 {
		if len(senderParts) == len(receiverParts) {
			for i := range senderParts {
				w.types(senderParts[i], receiverParts[i], depth)
			}
		}
		return
	}
	if senderParts, receiverParts := utils.IntersectionTypeParts(sender), utils.IntersectionTypeParts(receiver); len(senderParts) > 1 || len(receiverParts) > 1 {
		if len(senderParts) == len(receiverParts) {
			for i := range senderParts {
				w.types(senderParts[i], receiverParts[i], depth)
			}
		}
		return
	}
	if !utils.IsTypeFlagSet(sender, checker.TypeFlagsObject) || !utils.IsTypeFlagSet(receiver, checker.TypeFlagsObject) {
		return
	}
	if checker.Type_objectFlags(sender)&checker.Type_objectFlags(receiver)&checker.ObjectFlagsReference != 0 {
		if sender.Target() == receiver.Target() {
			senderArgs, receiverArgs := checker.Checker_getTypeArguments(w.checker, sender), checker.Checker_getTypeArguments(w.checker, receiver)
			for i := range min(len(senderArgs), len(receiverArgs)) {
				w.types(senderArgs[i], receiverArgs[i], depth+1)
			}
		}
		return
	}
	senderSignatures := checker.Checker_getSignaturesOfType(w.checker, sender, checker.SignatureKindCall)
	receiverSignatures := checker.Checker_getSignaturesOfType(w.checker, receiver, checker.SignatureKindCall)
	if len(senderSignatures) == len(receiverSignatures) {
		for i, receiverSignature := range receiverSignatures {
			senderParameters, receiverParameters := senderSignatures[i].Parameters(), receiverSignature.Parameters()
			for j := range min(len(senderParameters), len(receiverParameters)) {
				w.types(checker.Checker_getTypeOfSymbol(w.checker, senderParameters[j]), checker.Checker_getTypeOfSymbol(w.checker, receiverParameters[j]), depth+1)
			}
			w.types(checker.Checker_getReturnTypeOfSignature(w.checker, senderSignatures[i]), checker.Checker_getReturnTypeOfSignature(w.checker, receiverSignature), depth+1)
		}
	}
	w.members(sender, receiver, depth)
}

func (c *enumTypeChecker) mismatch(sender, receiver *checker.Type) bool {
	pair := typePair{sender, receiver}
	if mismatch, ok := c.mismatches[pair]; ok {
		return mismatch
	}
	mismatch := c.deepMismatch(sender, receiver, make(map[comparisonVisit]int), 0, false)
	c.mismatches[pair] = mismatch
	return mismatch
}

func (c *enumTypeChecker) deepMismatch(sender, receiver *checker.Type, visited map[comparisonVisit]int, depth int, withinGenericMembers bool) bool {
	if depth > maximumTypeComparisonDepth {
		return false
	}
	sender, receiver = c.constraint(sender), c.constraint(receiver)
	if sender == receiver {
		return false
	}
	visit := comparisonVisit{typePair{sender, receiver}, withinGenericMembers}
	if previousDepth, ok := visited[visit]; ok && previousDepth <= depth {
		return false
	}
	visited[visit] = depth
	if c.directMismatch(sender, receiver) {
		return true
	}
	senderArgs, receiverArgs := c.typeArguments(sender), c.typeArguments(receiver)
	if len(senderArgs) > 0 && len(senderArgs) == len(receiverArgs) && c.typeArgumentsAligned(sender.Target(), receiver.Target()) {
		for i, argument := range senderArgs {
			if c.deepMismatch(argument, receiverArgs[i], visited, depth+1, withinGenericMembers) {
				return true
			}
		}
	}
	generic := c.isGeneric(sender) || c.isGeneric(receiver)
	if generic && withinGenericMembers {
		return false
	}
	senderElement, receiverElement := c.numberIndexType(sender), c.numberIndexType(receiver)
	if senderElement != nil && receiverElement != nil && c.deepMismatch(senderElement, receiverElement, visited, depth+1, generic || withinGenericMembers) {
		return true
	}
	for _, receiverProperty := range checker.Checker_getPropertiesOfType(c.checker, receiver) {
		senderProperty := checker.Checker_getPropertyOfType(c.checker, sender, receiverProperty.Name)
		if senderProperty != nil && c.deepMismatch(checker.Checker_getTypeOfSymbol(c.checker, senderProperty), checker.Checker_getTypeOfSymbol(c.checker, receiverProperty), visited, depth+1, generic || withinGenericMembers) {
			return true
		}
	}
	return false
}

func primitiveLike(t *checker.Type, flags checker.TypeFlags) bool {
	return utils.Every(utils.UnionTypeParts(t), func(part *checker.Type) bool {
		return utils.Some(utils.IntersectionTypeParts(part), func(part *checker.Type) bool { return utils.IsTypeFlagSet(part, flags) })
	})
}

func (c *enumTypeChecker) directMismatch(sender, receiver *checker.Type) bool {
	receiverEnums := utils.GetEnumTypes(c.checker, receiver)
	var nonEnums []*checker.Type
	var numberEnum, stringEnum bool
	for _, part := range utils.UnionTypeParts(receiver) {
		if utils.IsTypeFlagSet(part, checker.TypeFlagsEnumLike) {
			if utils.IsTypeFlagSet(part, checker.TypeFlagsNumberLiteral) {
				numberEnum = true
			} else {
				stringEnum = true
			}
		}
		if len(utils.GetEnumTypes(c.checker, part)) == 0 {
			nonEnums = append(nonEnums, part)
		}
	}
	for _, part := range utils.UnionTypeParts(sender) {
		if !(numberEnum && primitiveLike(part, checker.TypeFlagsNumberLike) || stringEnum && primitiveLike(part, checker.TypeFlagsStringLike)) {
			continue
		}
		shared := false
		for _, senderEnum := range utils.GetEnumTypes(c.checker, part) {
			if slices.Contains(receiverEnums, senderEnum) {
				shared = true
				break
			}
		}
		if !shared && !slices.ContainsFunc(nonEnums, func(receiver *checker.Type) bool {
			return checker.Checker_isTypeAssignableTo(c.checker, part, receiver)
		}) {
			return true
		}
	}
	return false
}

func (c *enumTypeChecker) describe(types []*checker.Type) string {
	names := make(map[string]bool)
	visited := make(map[*checker.Type]int)
	var visit func(*checker.Type, int)
	visit = func(t *checker.Type, depth int) {
		if depth > maximumTypeComparisonDepth {
			return
		}
		t = c.constraint(t)
		if previousDepth, ok := visited[t]; ok && previousDepth <= depth {
			return
		}
		visited[t] = depth
		for _, enum := range utils.GetEnumTypes(c.checker, t) {
			names[c.checker.TypeToString(enum)] = true
		}
		for _, argument := range c.typeArguments(t) {
			visit(argument, depth+1)
		}
		if element := c.numberIndexType(t); element != nil {
			visit(element, depth+1)
		}
		for _, property := range checker.Checker_getPropertiesOfType(c.checker, t) {
			visit(checker.Checker_getTypeOfSymbol(c.checker, property), depth+1)
		}
	}
	for _, t := range types {
		visit(t, 0)
	}
	result := make([]string, 0, len(names))
	for name := range names {
		result = append(result, "'"+name+"'")
	}
	slices.Sort(result)
	return strings.Join(result, ", ")
}

func mappedKeyConstraintTypes(typeChecker *checker.Checker, declaration *ast.Node) []*checker.Type {
	switch declaration.Kind {
	case ast.KindGetAccessor, ast.KindParameter, ast.KindPropertyDeclaration, ast.KindPropertySignature, ast.KindVariableDeclaration:
	default:
		return nil
	}
	typeNode := declaration.Type()
	if typeNode == nil {
		return nil
	}
	if ast.IsTypeReferenceNode(typeNode) {
		t := checker.Checker_getTypeFromTypeNode(typeChecker, typeNode)
		if utils.IsObjectType(t) && checker.Type_objectFlags(t)&checker.ObjectFlagsMapped != 0 {
			if symbol := checker.Type_symbol(t); symbol != nil {
				for _, declaration := range symbol.Declarations {
					if ast.IsMappedTypeNode(declaration) && declaration.AsMappedTypeNode().NameType != nil {
						return nil
					}
				}
			}
			checker.Checker_getPropertiesOfType(typeChecker, t)
			constraint := checker.MappedType_constraintType(t.AsMappedType())
			if constraint != nil {
				constrained := checker.Checker_getBaseConstraintOfType(typeChecker, constraint)
				if constrained == nil {
					constrained = constraint
				}
				if len(utils.GetEnumTypes(typeChecker, constrained)) > 0 {
					return []*checker.Type{constraint}
				}
			}
		}
	}
	if ast.IsMappedTypeNode(typeNode) {
		constraint := typeNode.AsMappedTypeNode().TypeParameter.AsTypeParameterDeclaration().Constraint
		if constraint != nil {
			return []*checker.Type{checker.Checker_getTypeFromTypeNode(typeChecker, constraint)}
		}
	}
	var result []*checker.Type
	if ast.IsTypeLiteralNode(typeNode) {
		for _, member := range typeNode.AsTypeLiteralNode().Members.Nodes {
			if name := member.Name(); name != nil && ast.IsComputedPropertyName(name) {
				result = append(result, typeChecker.GetTypeAtLocation(name.Expression()))
			}
		}
	}
	return result
}
