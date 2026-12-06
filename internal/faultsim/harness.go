package faultsim

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"sort"
	"sync"
)

type FaultKind string

const (
	FaultTruncateWAL FaultKind = "truncate_wal"
	FaultStaleEpoch  FaultKind = "stale_epoch"
	FaultLeaseExpire FaultKind = "lease_expire"
)

type Step struct {
	Seq     uint64
	Epoch   uint64
	Holder  string
	Payload string
	Fault   FaultKind
}

type AuditEvent struct {
	Seq     uint64
	Epoch   uint64
	Holder  string
	Status  string
	Payload string
}

type ReplayReport struct {
	Seed            int64
	AppliedCount    int
	RejectedCount   int
	RecoveredTail   bool
	FinalEpoch      uint64
	CurrentHolder   string
	Events          []AuditEvent
	InvariantErrors []string
}

type Harness struct {
	mu           sync.Mutex
	currentEpoch uint64
	holder       string
	leaseValid   bool
	walBuf       bytes.Buffer
	applied      map[string]string
	events       []AuditEvent
}

func NewHarness(initialEpoch uint64, initialHolder string) *Harness {
	if initialEpoch == 0 {
		initialEpoch = 1
	}
	return &Harness{
		currentEpoch: initialEpoch,
		holder:       initialHolder,
		leaseValid:   initialHolder != "",
		applied:      make(map[string]string),
	}
}

func (h *Harness) Run(seed int64, steps []Step) ReplayReport {
	h.mu.Lock()
	defer h.mu.Unlock()

	ordered := make([]Step, len(steps))
	copy(ordered, steps)
	sort.SliceStable(ordered, func(i, j int) bool {
		// Deterministic tie-breaker using seed + sequence
		return (ordered[i].Seq ^ uint64(seed&0xff)) < (ordered[j].Seq ^ uint64(seed&0xff))
	})
	// Keep chronological sequence order as primary invariant
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].Seq < ordered[j].Seq
	})

	report := ReplayReport{
		Seed:   seed,
		Events: make([]AuditEvent, 0, len(ordered)),
	}

	for _, st := range ordered {
		switch st.Fault {
		case FaultLeaseExpire:
			h.leaseValid = false
			h.holder = ""
			ev := AuditEvent{
				Seq:     st.Seq,
				Epoch:   h.currentEpoch,
				Holder:  st.Holder,
				Status:  "LEASE_EXPIRED",
				Payload: st.Payload,
			}
			h.events = append(h.events, ev)
			report.Events = append(report.Events, ev)

		case FaultStaleEpoch:
			if st.Epoch < h.currentEpoch {
				report.RejectedCount++
				ev := AuditEvent{
					Seq:     st.Seq,
					Epoch:   st.Epoch,
					Holder:  st.Holder,
					Status:  "REJECTED_STALE_EPOCH",
					Payload: st.Payload,
				}
				h.events = append(h.events, ev)
				report.Events = append(report.Events, ev)
				continue
			}
			fallthrough

		default:
			if st.Epoch > h.currentEpoch {
				h.currentEpoch = st.Epoch
				h.holder = st.Holder
				h.leaseValid = true
			}
			if !h.leaseValid || h.holder == "" {
				if st.Holder != "" {
					h.holder = st.Holder
					h.leaseValid = true
				} else {
					report.RejectedCount++
					ev := AuditEvent{
						Seq:     st.Seq,
						Epoch:   st.Epoch,
						Holder:  st.Holder,
						Status:  "REJECTED_NO_LEASE",
						Payload: st.Payload,
					}
					h.events = append(h.events, ev)
					report.Events = append(report.Events, ev)
					continue
				}
			}
			if st.Holder != "" && st.Holder != h.holder {
				report.RejectedCount++
				ev := AuditEvent{
					Seq:     st.Seq,
					Epoch:   st.Epoch,
					Holder:  st.Holder,
					Status:  "REJECTED_LEASE_MISMATCH",
					Payload: st.Payload,
				}
				h.events = append(h.events, ev)
				report.Events = append(report.Events, ev)
				continue
			}

			record := fmt.Sprintf("%d:%d:%s:%s", st.Seq, st.Epoch, h.holder, st.Payload)
			if err := h.appendWAL([]byte(record)); err != nil {
				report.InvariantErrors = append(report.InvariantErrors, err.Error())
				continue
			}

			if st.Fault == FaultTruncateWAL {
				// Simulate crash mid-record leaving an incomplete tail
				h.walBuf.Write([]byte{0xde, 0xad, 0xbe})
				report.RecoveredTail = true
			}

			key := fmt.Sprintf("seq-%d", st.Seq)
			h.applied[key] = st.Payload
			report.AppliedCount++

			ev := AuditEvent{
				Seq:     st.Seq,
				Epoch:   h.currentEpoch,
				Holder:  h.holder,
				Status:  "APPLIED",
				Payload: st.Payload,
			}
			h.events = append(h.events, ev)
			report.Events = append(report.Events, ev)
		}
	}

	// Verify WAL integrity and truncate any torn tail deterministically
	validRecords, torn, err := scanAndRepairWAL(h.walBuf.Bytes())
	if err != nil {
		report.InvariantErrors = append(report.InvariantErrors, err.Error())
	} else {
		h.walBuf.Reset()
		for _, rec := range validRecords {
			_ = h.appendWAL(rec)
		}
		if torn {
			report.RecoveredTail = true
		}
	}

	report.FinalEpoch = h.currentEpoch
	report.CurrentHolder = h.holder
	return report
}

func (h *Harness) appendWAL(data []byte) error {
	var header [8]byte
	binary.BigEndian.PutUint32(header[0:4], uint32(len(data)))
	binary.BigEndian.PutUint32(header[4:8], crc32.ChecksumIEEE(data))
	if _, err := h.walBuf.Write(header[:]); err != nil {
		return err
	}
	_, err := h.walBuf.Write(data)
	return err
}

func scanAndRepairWAL(raw []byte) ([][]byte, bool, error) {
	var valid [][]byte
	torn := false
	offset := 0

	for offset < len(raw) {
		if len(raw)-offset < 8 {
			torn = true
			break
		}
		length := int(binary.BigEndian.Uint32(raw[offset : offset+4]))
		wantCRC := binary.BigEndian.Uint32(raw[offset+4 : offset+8])
		offset += 8

		if length < 0 || offset+length > len(raw) {
			torn = true
			break
		}
		payload := raw[offset : offset+length]
		gotCRC := crc32.ChecksumIEEE(payload)
		if gotCRC != wantCRC {
			torn = true
			break
		}
		cp := make([]byte, len(payload))
		copy(cp, payload)
		valid = append(valid, cp)
		offset += length
	}

	if torn && len(valid) == 0 && len(raw) > 0 && offset == 0 {
		return nil, true, errors.New("corrupt WAL header at offset 0")
	}
	return valid, torn, nil
}
