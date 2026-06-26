package core

import (
	"context"
	"fmt"

	"github.com/opentofu/opentofu/internal/configs"
	"github.com/opentofu/opentofu/internal/linting"
	"github.com/opentofu/opentofu/internal/tfdiags"
	"github.com/zclconf/go-cty/cty"
)

var variableWithNoTypeRuleID = linting.MustParseRuleAddr("no-type-variable")

func RootVariableWithNoType(ctx context.Context, vc *configs.Variable) tfdiags.Diagnostic {
	if !tfdiags.LintRuleEnabled(ctx, variableWithNoTypeRuleID) { // TODO linting - add group ids
		return nil
	}
	if vc.Type == cty.DynamicPseudoType {
		return tfdiags.LintMessage(
			variableWithNoTypeRuleID,
			nil,
			"Variable with no type",
			fmt.Sprintf("Variable %q has no type specified.", vc.Name),
			new(tfdiags.SourceRangeFromHCL(vc.DeclRange)),
			nil,
		)
	}
	return nil
}
