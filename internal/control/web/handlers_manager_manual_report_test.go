package web

import (
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"testing"
)

func TestManualReportAccountsAvoidsDoubleCountAndUsesCurrentPrice(t *testing.T) {
	old, current := int64(100), int64(200)
	items := []store.ManualSubscription{
		{Name: "active", Subscription: store.ManagerSubscription{MonthlyCostMinor: &old, Currency: "USD"}},
		{Name: "archived", Archived: true},
		{Name: "connected", Archived: true, LinkedScope: "scope/connected", Subscription: store.ManagerSubscription{MonthlyCostMinor: &old, Currency: "USD"}},
		{Name: "offline", Archived: true, LinkedScope: "scope/offline", Subscription: store.ManagerSubscription{MonthlyCostMinor: &old, Currency: "USD"}},
	}
	assignments := map[string]store.ManagerAssignment{"scope/offline": {AssignedTo: "Ana", Subscription: &store.ManagerSubscription{MonthlyCostMinor: &current, Currency: "USD"}}}
	rows := manualReportAccounts(items, assignments, map[string]bool{"scope/connected": true})
	if len(rows) != 2 || rows[0].Name != "active" || rows[1].Name != "offline" || rows[1].Person != "Ana" || rows[1].Subscription == nil || *rows[1].Subscription.MonthlyCostMinor != 200 {
		t.Fatalf("incorrect report: %+v", rows)
	}
	rows = manualReportAccounts(items, nil, map[string]bool{"scope/connected": true})
	if rows[1].Subscription != nil {
		t.Fatal("missing current assignment must not resurrect historical cost")
	}
}
