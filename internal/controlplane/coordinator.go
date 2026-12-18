package controlplane

import (
	"fmt"
	"sync"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/audit"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/lease"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/policy"
)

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

func (c *Coordinator) Admit(req policy.Request, now time.Time) (*lease.Lease, policy.Evaluation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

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
