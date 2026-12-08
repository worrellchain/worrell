package app

import (
	"context"

	upgradetypes "cosmossdk.io/x/upgrade/types"

	"github.com/cosmos/cosmos-sdk/types/module"
)

// UpgradeName is the name of the software upgrade handled by this binary.
// It must match the plan name of the governance software-upgrade proposal.
//
// v0.2.1 is a security patch of worrell-testnet-2: it only updates CometBFT
// (GHSA-xhmq-g59g-c4cv) and the Cosmos SDK (GHSA-m5cv-cwvp-25hg). Both fixes
// are consensus-breaking, so every validator must switch at the same height.
const UpgradeName = "v0.2.1"

// setupUpgradeHandlers registers the handlers of the software upgrades supported by this binary.
func (app *App) setupUpgradeHandlers() {
	app.UpgradeKeeper.SetUpgradeHandler(
		UpgradeName,
		func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
			// this upgrade carries no state changes and no store changes: it only runs
			// the pending module migrations (none of the modules changes version)
			return app.ModuleManager.RunMigrations(ctx, app.Configurator(), fromVM)
		},
	)
}
