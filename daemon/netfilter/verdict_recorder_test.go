// SPDX-License-Identifier: GPL-3.0-or-later

package netfilter

import (
	"sync"

	"github.com/florianl/go-nfqueue/v2"
)

type recordedVerdict struct {
	packetID   uint32
	verdict    Verdict
	optionUsed bool
}

type verdictRecorder struct {
	sync.Mutex
	verdicts []recordedVerdict
}

func (r *verdictRecorder) SetVerdict(id uint32, verdict int) error {
	r.record(recordedVerdict{packetID: id, verdict: Verdict(verdict)})
	return nil
}

func (r *verdictRecorder) SetVerdictWithOption(id uint32, verdict int, options ...nfqueue.VerdictOption) error {
	r.record(recordedVerdict{packetID: id, verdict: Verdict(verdict), optionUsed: len(options) > 0})
	return nil
}

func (r *verdictRecorder) record(v recordedVerdict) {
	r.Lock()
	defer r.Unlock()
	r.verdicts = append(r.verdicts, v)
}

func (r *verdictRecorder) recorded() []recordedVerdict {
	r.Lock()
	defer r.Unlock()
	return append([]recordedVerdict(nil), r.verdicts...)
}
