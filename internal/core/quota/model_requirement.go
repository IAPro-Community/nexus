package quota

import (
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

// groupForModel names the limit a model consumes. Claude's extra limits exist
// only in the account's reading, named after the model family; the provider
// catalog knows just the account-wide group.
func groupForModel(providerSpec spec.Spec, modelName string, view QuotaView) (string, bool) {
	if len(accountWideWindows(view)) > 0 {
		name := strings.ToLower(modelName)
		for _, group := range view.ModelGroups {
			if group.Key != "" && strings.Contains(name, strings.ToLower(group.Key)) {
				return group.Key, true
			}
		}
	}
	return providerSpec.ResolveGroupForModel(modelName)
}

// ModelGroupCapacity reports whether the requested model has capacity and
// whether that conclusion has measured group evidence.
func ModelGroupCapacity(provider, modelName string, view QuotaView) (available, known bool) {
	if strings.TrimSpace(modelName) == "" {
		return true, true
	}
	providerSpec, ok := spec.Get(provider)
	if !ok {
		return false, false
	}
	groupKey, mapped := groupForModel(providerSpec, modelName, view)
	if !mapped {
		if len(providerSpec.ModelGroups) == 1 && len(view.ModelGroups) > 0 {
			remaining, measured := view.ModelGroups[0].GroupRemaining()
			return measured && remaining > 0, measured
		}
		return false, false
	}
	for _, group := range capacityGroups(view) {
		if strings.EqualFold(group.Key, groupKey) {
			remaining, measured := group.GroupRemaining()
			return measured && remaining > 0, measured
		}
	}
	return false, false
}

// ModelGroupAvailable is the availability predicate for an explicit model.
func ModelGroupAvailable(provider, modelName string, view QuotaView) bool {
	available, _ := ModelGroupCapacity(provider, modelName, view)
	return available
}

// ModelGroupView narrows ranking to the pool consumed by the requested model.
// Unknown single-pool providers retain their original view.
func ModelGroupView(provider, modelName string, view QuotaView) QuotaView {
	if strings.TrimSpace(modelName) == "" {
		return view
	}
	providerSpec, ok := spec.Get(provider)
	if !ok {
		return view
	}
	groupKey, mapped := groupForModel(providerSpec, modelName, view)
	if !mapped {
		return view
	}
	groups := capacityGroups(view)
	for i := range groups {
		if strings.EqualFold(groups[i].Key, groupKey) {
			view.ModelGroups = groups[i : i+1]
			return view
		}
	}
	view.ModelGroups = nil
	return view
}
