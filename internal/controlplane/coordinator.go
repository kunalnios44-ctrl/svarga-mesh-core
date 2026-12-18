package controlplane

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/audit"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/lease"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/policy"
)

var ErrDuplicateLease = errors.New("lease ID already exists")

type Coordinator struct {
	mu     sync.Mutex
	Policy *policy.Engine
	Audit  *audit.Log
	leases map[string]*lease.Lease
}

func NewCoordinator(pol *policy.Engine, aud *audit.Log) *Coordinator {
	return &Coordinator{
		Policy: pol,
		Audit:  aud,
		leases: make(map[string]*lease.Lease),
	}
}

func (c *Coordinator) Evaluate(req policy.Request, now time.Time) (policy.Evaluation, error) {
	return c.Policy.Evaluate(req, now)
}

func (c *Coordinator) AuditRecords() []audit.Record {
	return c.Audit.Records()
}

func (c *Coordinator) Leases() []*lease.Lease {
	c.mu.Lock()
	defer c.mu.Unlock()

	out := make([]*lease.Lease, 0, len(c.leases))
	for _, item := range c.leases {
		copy := *item
		copy.AllowedEgress = append([]string(nil), item.AllowedEgress...)
		out = append(out, &copy)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (c *Coordinator) Admit(req policy.Request, now time.Time) (*lease.Lease, policy.Evaluation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if req.LeaseID == "" {
		eval := policy.Evaluation{Decision: policy.DecisionDeny, Reason: "INVALID_LEASE_ID"}
		c.Audit.Append(req.LeaseID, "ADMIT", "DENY:"+eval.Reason, now)
		return nil, eval, errors.New("lease ID is required")
	}
	if _, exists := c.leases[req.LeaseID]; exists {
		eval := policy.Evaluation{Decision: policy.DecisionDeny, Reason: "DUPLICATE_LEASE_ID"}
		c.Audit.Append(req.LeaseID, "ADMIT", "DENY:"+eval.Reason, now)
		return nil, eval, ErrDuplicateLease
	}

	eval, err := c.Policy.Evaluate(req, now)
	if err != nil {
		c.Audit.Append(req.LeaseID, "ADMIT", "DENY:"+eval.Reason, now)
		return nil, eval, err
	}

	l := policy.NewLeaseFromEvaluation(req, eval, now)
	c.leases[l.ID] = l
	c.Audit.Append(l.ID, "ADMIT", "ALLOW", now)
	return l, eval, nil
}

func (c *Coordinator) Activate(leaseID string, now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	l, ok := c.leases[leaseID]
	if !ok {
		c.Audit.Append(leaseID, "ACTIVATE", "ERR:NOT_FOUND", now)
		return fmt.Errorf("lease %s not found", leaseID)
	}

	if err := l.Transition(lease.StateActive, now); err != nil {
		c.Audit.Append(leaseID, "ACTIVATE", "ERR:"+err.Error(), now)
		return err
	}

	c.Audit.Append(leaseID, "ACTIVATE", "ACTIVE", now)
	return nil
}

func (c *Coordinator) Revoke(leaseID string, now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	l, ok := c.leases[leaseID]
	if !ok {
		c.Audit.Append(leaseID, "REVOKE", "ERR:NOT_FOUND", now)
		return fmt.Errorf("lease %s not found", leaseID)
	}

	if err := l.Transition(lease.StateRevoked, now); err != nil {
		c.Audit.Append(leaseID, "REVOKE", "ERR:"+err.Error(), now)
		return err
	}

	c.Audit.Append(leaseID, "REVOKE", "REVOKED", now)
	return nil
}

func (c *Coordinator) VerifyAudit() error {
	return c.Audit.VerifyChain()
}
