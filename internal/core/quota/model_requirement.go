package quota

import (
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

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
	groupKey, mapped := providerSpec.ResolveGroupForModel(modelName)
	if !mapped {
		if len(providerSpec.ModelGroups) == 1 && len(view.ModelGroups) > 0 {
			remaining, measured := view.ModelGroups[0].GroupRemaining()
			return measured && remaining > 0, measured
		}
		return false, false
	}
	for _, group := range view.ModelGroups {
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
	groupKey, mapped := providerSpec.ResolveGroupForModel(modelName)
	if !mapped {
		return view
	}
	for i := range view.ModelGroups {
		if strings.EqualFold(view.ModelGroups[i].Key, groupKey) {
			view.ModelGroups = view.ModelGroups[i : i+1]
			return view
		}
	}
	view.ModelGroups = nil
	return view
}
