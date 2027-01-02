//go:build linux

package containment

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// proveNeverStarted is the durable recovery proof for a crash between
// BeginContainment and publication of the started marker. The supervisor
// protocol writes that marker before it starts a provider. A missing marker is
// accepted only after confirming no same-user process is still running the
// exact helper invocation. NewCommand arms PR_SET_PDEATHSIG in the forked
// helper, including Go's parent-already-dead check, so a helper left in the
// pre-exec window cannot survive the owner and later cross the provider start
// boundary.
func proveNeverStarted(token *Token) Verdict {
	if token == nil || token.Kind != Subreaper || token.StartedPath == "" || token.ProofPath == "" || token.Nonce == "" {
		return Verdict{Reason: "pre-start token is incomplete or unsupported"}
	}
	if _, err := os.Lstat(token.StartedPath); err == nil {
		return Verdict{Reason: "supervisor started marker exists"}
	} else if !os.IsNotExist(err) {
		return Verdict{Reason: "supervisor started marker is ambiguous: " + err.Error()}
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return Verdict{Reason: "process table is unavailable: " + err.Error()}
	}
	for _, entry := range entries {
		if _, err := strconv.Atoi(entry.Name()); err != nil {
			continue
		}
		procPath := "/proc/" + entry.Name()
		info, err := os.Stat(procPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return Verdict{Reason: "process identity is ambiguous: " + err.Error()}
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return Verdict{Reason: "process ownership cannot be verified"}
		}
		if stat.Uid != uint32(os.Geteuid()) {
			continue
		}
		cmdline, err := os.ReadFile(procPath + "/cmdline")
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return Verdict{Reason: "same-user process command line is ambiguous: " + err.Error()}
		}
		if isSupervisorCommandLine(cmdline, token) {
			return Verdict{Reason: "matching containment supervisor is still alive before publishing its started marker"}
		}
	}
	return Verdict{Empty: true, Reason: "started marker is absent and no matching supervisor remains; provider start was never reached"}
}

func isSupervisorCommandLine(raw []byte, token *Token) bool {
	args := strings.Split(strings.TrimRight(string(raw), "\x00"), "\x00")
	for i := 1; i+6 < len(args); i++ {
		if args[i] == SupervisorMode &&
			args[i+1] == supervisorProofFlag && args[i+2] == token.ProofPath &&
			args[i+3] == supervisorStartedFlag && args[i+4] == token.StartedPath &&
			args[i+5] == supervisorNonceFlag && args[i+6] == token.Nonce {
			return true
		}
	}
	return false
}

// verifySubreaper proves that the supervisor which owned the subtree drained it
// to ECHILD and is now gone. A live supervisor may still hold reparented
// descendants, and a dead one without a matching attestation died before it
// could prove anything.
//
// A token recorded before the supervisor published its identity resolves that
// identity from the started file. A missing started file is never emptiness:
// it means the supervisor never published an identity, so nothing proves that
// a provider was not started. That case stays blocked for explicit recovery.
func verifySubreaper(token *Token) Verdict {
	if token == nil {
		return Verdict{Reason: "no containment token recorded"}
	}
	if token.Nonce == "" {
		return Verdict{Reason: "subreaper token records no nonce, so a stale attestation could release a live subtree"}
	}
	if token.ProofPath == "" {
		return Verdict{Reason: "subreaper token records no emptiness attestation"}
	}
	supervisorPID := token.SupervisorPID
	supervisorGeneration := token.SupervisorGeneration
	if supervisorPID <= 0 || supervisorGeneration <= 0 {
		if token.StartedPath == "" {
			return Verdict{Reason: "subreaper token records no supervisor identity and no started record to resolve it"}
		}
		started, err := readStarted(token.StartedPath)
		if err != nil {
			return Verdict{Reason: "supervisor start record is not available: " + err.Error()}
		}
		if started.Kind != Subreaper {
			return Verdict{Reason: "start record describes kind " + string(started.Kind) + ", not a subreaper"}
		}
		if started.Nonce != token.Nonce {
			return Verdict{Reason: "start record belongs to another containment run"}
		}
		if started.SupervisorPID <= 0 || started.SupervisorGeneration <= 0 {
			return Verdict{Reason: "start record names no supervisor identity"}
		}
		supervisorPID = started.SupervisorPID
		supervisorGeneration = started.SupervisorGeneration
	}
	if !processGone(supervisorPID, supervisorGeneration) {
		return Verdict{Reason: fmt.Sprintf("subreaper supervisor %d is still alive and may still own descendants", supervisorPID)}
	}
	proof, err := readProof(token.ProofPath)
	if err != nil {
		return Verdict{Reason: "subreaper emptiness attestation is unreadable: " + err.Error()}
	}
	if proof.Kind != Subreaper {
		return Verdict{Reason: "emptiness attestation describes kind " + string(proof.Kind) + ", not a subreaper"}
	}
	if proof.Nonce != token.Nonce {
		return Verdict{Reason: "emptiness attestation belongs to another containment run"}
	}
	if proof.SupervisorPID != supervisorPID || proof.SupervisorGeneration != supervisorGeneration {
		return Verdict{Reason: "emptiness attestation names another supervisor identity"}
	}
	if proof.EmptyAt.IsZero() {
		return Verdict{Reason: "emptiness attestation carries no proof timestamp"}
	}
	return Verdict{Empty: true}
}
