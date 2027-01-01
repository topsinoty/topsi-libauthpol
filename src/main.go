//go:generate go run github.com/topsinoty/topsi-lib/go/cmd/bind
package main

import (
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-libauthpol/modules/bindings/policy"
	"github.com/topsinoty/topsi-libauthpol/src/core"
)

func init() {
	policy.Exports.Check = wire.Serve4(check)
}

func check(action types.ID, roles types.Ids, rules types.Rules, target types.ID) wire.Unit {
	given := wire.Each(rules.Slice(), func(rule types.Rule) core.Rule {
		return core.Rule{Role: string(rule.Role), Target: string(rule.Target), Action: string(rule.Action)}
	})

	return wire.Done(core.Check(given, wire.Names(roles), string(target), string(action)))
}

func main() {}
