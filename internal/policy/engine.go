package policy

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/lease"
)

var sha256Regex = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)

type Decision string

const (
	DecisionAllow Decision = "ALLOW"
	DecisionDeny  Decision = "DENY"
)

type Request struct {
	LeaseID        string        `json:"lease_id"`
	WorkloadID     string        `json:"workload_id"`
	ArtifactDigest string        `json:"artifact_digest"`
	TTL            time.Duration `json:"-"`
	EgressTargets  []string      `json:"egress_targets"`
}

type Evaluation struct {
	Decision       Decision  `json:"decision"`
	Reason         string    `json:"reason"`
	CapabilityTok  string    `json:"capability_token,omitempty"`
	ExpiresAt      time.Time `json:"expires_at,omitempty"`
	ApprovedEgress []string  `json:"approved_egress,omitempty"`
}

type Engine struct {
	MaxTTL          time.Duration
	AllowedWorkload map[string]bool
	AllowedEgress   map[string]bool
}

func (e *Engine) Evaluate(req Request, now time.Time) (Evaluation, error) {
	if req.WorkloadID == "" || !e.AllowedWorkload[req.WorkloadID] {
		return Evaluation{Decision: DecisionDeny, Reason: "WORKLOAD_NOT_ALLOWED"}, errors.New("workload not allowed")
	}
	if !sha256Regex.MatchString(req.ArtifactDigest) {
		return Evaluation{Decision: DecisionDeny, Reason: "INVALID_SHA256_DIGEST"}, errors.New("invalid artifact sha256 digest")
	}
	if req.TTL <= 0 || req.TTL > e.MaxTTL {
		return Evaluation{Decision: DecisionDeny, Reason: "INVALID_TTL_WINDOW"}, errors.New("ttl out of allowed bounds")
	}
	approved := make([]string, 0, len(req.EgressTargets))
	for _, target := range req.EgressTargets {
		if !e.AllowedEgress[target] {
			return Evaluation{Decision: DecisionDeny, Reason: "EGRESS_TARGET_FORBIDDEN"}, errors.New("egress target not permitted")
		}
		approved = append(approved, target)
	}
	tok, err := generateToken()
	if err != nil {
		return Evaluation{Decision: DecisionDeny, Reason: "TOKEN_GEN_FAILED"}, err
	}
	return Evaluation{Decision: DecisionAllow, Reason: "POLICY_VERIFIED", CapabilityTok: tok, ExpiresAt: now.Add(req.TTL), ApprovedEgress: approved}, nil
}

func generateToken() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "eph_" + hex.EncodeToString(buf), nil
}

func NewLeaseFromEvaluation(req Request, eval Evaluation, now time.Time) *lease.Lease {
	return &lease.Lease{
		ID:             req.LeaseID,
		WorkloadID:     req.WorkloadID,
		ArtifactDigest: req.ArtifactDigest,
		Token:          eval.CapabilityTok,
		State:          lease.StateAdmitted,
		AllowedEgress:  eval.ApprovedEgress,
		CreatedAt:      now,
		ExpiresAt:      eval.ExpiresAt,
	}
}
