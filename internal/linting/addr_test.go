package linting

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseAddress(t *testing.T) {
	cases := []struct {
		in             string
		expectedAddr   RuleAddr
		expectedErrMsg string
	}{
		{
			in: "foo",
			expectedAddr: RuleAddr{
				Namespace: RuleCoreNamespace,
				Name:      "foo",
			},
		},
		{
			in: "core:foo",
			expectedAddr: RuleAddr{
				Namespace: RuleCoreNamespace,
				Name:      "foo",
			},
		},
		{
			in: "baz:foo",
			expectedAddr: RuleAddr{
				Namespace: "baz",
				Name:      "foo",
			},
		},
		{
			in:             "my_namespace:foo:bar",
			expectedAddr:   RuleAddr{},
			expectedErrMsg: `invalid lint rule id "my_namespace:foo:bar". It does not match the required format or character restriction`,
		},
		{
			in:             "",
			expectedAddr:   RuleAddr{},
			expectedErrMsg: `invalid lint rule id "". It does not match the required format or character restriction`,
		},
		{
			in:             "baz:",
			expectedAddr:   RuleAddr{},
			expectedErrMsg: `invalid lint rule id "baz:". It does not match the required format or character restriction`,
		},
		{
			in:             ":foo",
			expectedAddr:   RuleAddr{},
			expectedErrMsg: `invalid lint rule id ":foo". It does not match the required format or character restriction`,
		},
		{
			in: "023a:bar",
			expectedAddr: RuleAddr{
				Namespace: "023a",
				Name:      "bar",
			},
		},
		{
			in:             "_foo:bar",
			expectedAddr:   RuleAddr{},
			expectedErrMsg: `invalid lint rule id "_foo:bar". It does not match the required format or character restriction`,
		},
		{
			in: "fo_o:bar",
			expectedAddr: RuleAddr{
				Namespace: "fo_o",
				Name:      "bar",
			},
		},
		{
			in: "foo_:bar",
			expectedAddr: RuleAddr{
				Namespace: "foo_",
				Name:      "bar",
			},
		},
		{
			in:             "-foo:bar",
			expectedErrMsg: `invalid lint rule id "-foo:bar". It does not match the required format or character restriction`,
		},
		{
			in: "fo-o:bar",
			expectedAddr: RuleAddr{
				Namespace: "fo-o",
				Name:      "bar",
			},
		},
		{
			in: "foo-:bar",
			expectedAddr: RuleAddr{
				Namespace: "foo-",
				Name:      "bar",
			},
		},
		{
			in:             "foo:_bar",
			expectedErrMsg: `invalid lint rule id "foo:_bar". It does not match the required format or character restriction`,
		},
		{
			in: "foo:ba_r",
			expectedAddr: RuleAddr{
				Namespace: "foo",
				Name:      "ba_r",
			},
		},
		{
			in: "foo:bar_",
			expectedAddr: RuleAddr{
				Namespace: "foo",
				Name:      "bar_",
			},
		},
		{
			in:             "foo:-bar",
			expectedErrMsg: `invalid lint rule id "foo:-bar". It does not match the required format or character restriction`,
		},
		{
			in: "foo:ba-r",
			expectedAddr: RuleAddr{
				Namespace: "foo",
				Name:      "ba-r",
			},
		},
		{
			in: "foo:bar-",
			expectedAddr: RuleAddr{
				Namespace: "foo",
				Name:      "bar-",
			},
		},
		{
			in: "foo/buz:bar",
			expectedAddr: RuleAddr{
				Namespace: "foo/buz",
				Name:      "bar",
			},
		},
		{
			in: "foo/:bar",
			expectedAddr: RuleAddr{
				Namespace: "foo/",
				Name:      "bar",
			},
		},
		{
			in:             "/foo:bar",
			expectedErrMsg: `invalid lint rule id "/foo:bar". It does not match the required format or character restriction`,
		},
		{
			in:             "foo:",
			expectedErrMsg: `invalid lint rule id "foo:". It does not match the required format or character restriction`,
		},
		{
			in:             "!foo:bar",
			expectedErrMsg: `invalid lint rule id "!foo:bar". It does not match the required format or character restriction`,
		},
		{
			in:             "|foo:bar",
			expectedErrMsg: `invalid lint rule id "|foo:bar". It does not match the required format or character restriction`,
		},
		{
			in:             "foo:  ",
			expectedErrMsg: `invalid lint rule id "foo:  ". It does not match the required format or character restriction`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			res, err := ParseRuleAddr(tc.in)
			gotErrMsg := ""
			if err != nil {
				gotErrMsg = err.Error()
			}
			if diff := cmp.Diff(tc.expectedErrMsg, gotErrMsg); diff != "" {
				t.Errorf("invalid error (-want,+got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.expectedAddr, res); diff != "" {
				t.Errorf("invalid resulted rule address (-want,+got):\n%s", diff)
			}
		})
	}
}
