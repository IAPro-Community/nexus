package classifier

import (
	"strings"
	"time"

	sdkclassifier "github.com/IAPro-Community/IAPro-SDK/classifier"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// Classify delegates failure semantics to IAPro-SDK. The shared classifier
// owns provider diagnostics (rate limit, quota exhaustion, auth, network),
// quota-window reset parsing and the retry/reset evidence carried by a
// failure.
//
// The host keeps one rule: output captured without a process error is still
// trusted provider diagnostics, so it is classified through the SDK's
// message-classification entry point instead of fabricating an error.
func Classify(err error, output string) model.Failure {
	if err == nil {
		if strings.TrimSpace(output) == "" {
			return model.Failure{Kind: model.FailureNone}
		}
		return sdkclassifier.ClassifyMessage(output)
	}
	return sdkclassifier.Classify(err, output)
}

// ExtractRetryDuration parses provider retry and quota-window reset hints.
// The shared implementation is overflow-safe and understands both ordinary
// retry hints and provider reset windows.
func ExtractRetryDuration(s string) time.Duration {
	return sdkclassifier.ExtractRetryDuration(s)
}
