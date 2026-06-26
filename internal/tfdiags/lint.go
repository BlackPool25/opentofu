package tfdiags

import (
	"context"

	"github.com/opentofu/opentofu/internal/collections"
	"github.com/opentofu/opentofu/internal/linting"
)

// lintMessage represents a message describing a linting problem.
//
// Pass pointers to values of this type to [Diagnostics.Append] to include
// lint messages as part of your returned diagnostics.
type lintMessage struct {
	diagnosticBase
	// ruleID is the rule ID. This is a mandatory field since each lintMessage
	// needs to be linked directly to a specific linting rule.
	ruleID linting.RuleAddr

	// groupIDs is a set of all of the linting group IDs this message relates to.
	//
	// This is an optional field that identifies one or multiple groups this linting
	// rule is part of.
	groupIDs []linting.RuleAddr

	subject *SourceRange

	// context is an optional additional source range that must enclose
	// the range in subject but can include additional characters that provide
	// relevant context for understanding the problem. The human-oriented
	// diagnostic renderer uses this to extend the source code snippet to
	// include additional lines from the input configuration.
	context *SourceRange
}

func (lm lintMessage) Severity() Severity {
	return lintingWarning
}

func (lm lintMessage) Source() Source {
	return Source{
		Subject: lm.subject,
		Context: lm.context,
	}
}

func LintMessage(ruleID linting.RuleAddr, groupIDs []linting.RuleAddr, summary string, details string, subject *SourceRange, context *SourceRange) Diagnostic {
	return lintMessage{
		diagnosticBase: diagnosticBase{
			severity: lintingWarning,
			summary:  summary,
			detail:   details,
		},
		ruleID:   ruleID,
		groupIDs: groupIDs,
		subject:  subject,
		context:  context,
	}
}

// FilterLint modifies the backing array of the receiver so that any
// [lintMessage] diagnostics which don't match the given include and exclude rules
// are removed, and then returns a new slice over the valid part of the updated
// backing array.
//
// UI code should call this to exclude any unrequested lint rules before
// rendering the diagnostics.
func (diags Diagnostics) FilterLint(include, exclude collections.Set[linting.RuleAddr]) Diagnostics {
	if len(diags) == 0 {
		return nil
	}

	ret := make(Diagnostics, 0, len(diags))
	for _, srcDiag := range diags {
		ld, isLd := srcDiag.(lintMessage)
		if !isLd {
			ret = append(ret, srcDiag)
			continue
		}
		if lintRuleAllowed(include, exclude, ld.ruleID, ld.groupIDs) {
			ret = append(ret, srcDiag)
		}
	}

	return ret

}

type lintingRulesCtxKey struct {
}
type lintingRulesCtxValue struct {
	include collections.Set[linting.RuleAddr]
	exclude collections.Set[linting.RuleAddr]
}

// ContextWithLintFilterHints returns a new [context.Context] that's derived
// from the given parent context but also tracks the sets of lint rule IDs that
// will be used to filter any diagnostics returned from whatever function the
// resulting context was passed to.
//
// Use the returned context with [LintRuleEnabled] elsewhere in the system to
// skip expensive work to generate a lint diagnostic that is going to get
// discarded eventually anyway.
func ContextWithLintFilterHints(parent context.Context, include, exclude collections.Set[linting.RuleAddr]) context.Context {
	return context.WithValue(parent, lintingRulesCtxKey{}, lintingRulesCtxValue{
		include: include,
		exclude: exclude,
	})
}

// LintRuleEnabled returns true if the given context has lint filter hints that
// suggest that a [lintMessage] with the given ruleID or at least one groupID would survive UI-level
// filtering of lint messages, or false otherwise.
//
// TODO linting - this is from the RFC and I strongly disagree with this.
//
//		Instead of including any rule, this should disable all the rules, which can be used as a dettached way of
//		the system to know when linting is enabled or not. So in other words, the existence of lintingRulesCtxKey
//	 	in the ctx is the indication that the linting is enabled.
//
// If the given context is not derived from one previously returned by
// [ContextWithLintFilterHints] then the result is always true, suggesting that
// nothing will be filtered. This defaults to enabled because we assume that
// any codepath that isn't calling this function also won't call
// [Diagnostics.FilterLint]; this pair of functions should typically be used
// together by the same subsystem, passing the same include/exclude sets to
// both.
//
// TODO linting (end)
//
// The ruleID has priority, meaning that if that particular ruleID inclusion or exclusion will return
// once it's found.
// If the ruleID is not found as being mentioned specifically, this method checks the given groupIDs
// and applies the same logic: if the group is specifically included, that takes priority in front of its exclusion
// existence.
// If none of the groupIDs are specifically configured to be included/excluded, then this will return true
// if the inclusion contains "all".
func LintRuleEnabled(ctx context.Context, ruleID linting.RuleAddr, groupIDs ...linting.RuleAddr) bool {
	v := ctx.Value(lintingRulesCtxKey{})
	if v == nil {
		return false
	}
	val, ok := v.(lintingRulesCtxValue)
	if !ok {
		return false
	}
	return lintRuleAllowed(val.include, val.exclude, ruleID, groupIDs)
}

func lintRuleAllowed(include, exclude collections.Set[linting.RuleAddr], ruleID linting.RuleAddr, groupIDs []linting.RuleAddr) bool {
	if include.Has(ruleID) {
		return true
	}
	if exclude.Has(ruleID) {
		return false
	}
	// If at least one group is included, then include the rule
	for _, d := range groupIDs {
		if include.Has(d) {
			return true
		}
	}
	// If at least one group is exclude, then exclude the rule
	for _, d := range groupIDs {
		if exclude.Has(d) {
			return false
		}
	}
	// In the end, enable the rule only when the "all" configuration is provided
	return include.Has(linting.AllRulesGroupID)
}
