package api

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/kasa-kasa-kasa/ft_xrpl2026/backend/internal/settlement"
)

// Reconcile advances durable reservations. Slow settlement calls do not hold the API lock.
func (api *API) Reconcile(ctx context.Context) error {
	api.workerMu.Lock()
	defer api.workerMu.Unlock()
	api.mu.Lock()
	count := len(api.data.Allocations)
	api.mu.Unlock()

	var reconcileErr error
	for index := range count {
		if ctx.Err() != nil {
			return errors.Join(reconcileErr, ctx.Err())
		}
		api.mu.Lock()
		original := *api.data.Allocations[index]
		blocked := api.ineligibleEmergencyGrant(&original)
		api.mu.Unlock()

		next := original
		next.Results = maps.Clone(original.Results)
		if next.Results == nil {
			next.Results = make(operationStatuses)
		}
		op, ok := api.nextOperation(&next)
		if !ok {
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		var err error
		if blocked && op != settlement.Refund {
			err = api.inspectBlockedOperation(callCtx, &next, op)
		} else {
			err = api.reconcileOperation(callCtx, &next, op)
		}
		cancel()
		if err != nil {
			reconcileErr = errors.Join(reconcileErr, fmt.Errorf("grant %s %s: %w", next.ID, op, err))
		}
		if next.Status == original.Status && maps.Equal(next.Results, original.Results) {
			continue
		}

		api.mu.Lock()
		// Other handlers can only change a currently open claimable grant.
		// A claimable grant is selected here only after its deadline.
		saveErr := api.change(func() { api.data.Allocations[index] = &next })
		api.mu.Unlock()
		if saveErr != nil {
			return errors.Join(reconcileErr, saveErr)
		}
	}
	return reconcileErr
}

func (api *API) inspectBlockedOperation(ctx context.Context, a *allocation, op settlement.Operation) error {
	inspector, ok := api.service.(settlement.Inspector)
	if !ok {
		return errors.New("settlement inspection without resubmission is unavailable")
	}
	result, err := inspector.Inspect(ctx, a.ID, op)
	if errors.Is(err, settlement.ErrNotFound) {
		if _, known := a.Results[op]; known {
			return errors.New("settlement inspection lost an operation already recorded by the API")
		}
		a.Status = failed
		return nil
	}
	if err != nil {
		return err
	}
	a.Results[op] = result.Status
	switch {
	case result.Status == settlement.Pending:
		// An already submitted claim may still validate. Keep it in processing.
	case op == settlement.Claim && result.Status == settlement.Succeeded:
		a.Status = received
	default:
		// A confirmed create still reserves funds and is eligible for refund.
		a.Status = failed
	}
	return nil
}

func (api *API) nextOperation(a *allocation) (settlement.Operation, bool) {
	switch a.Status {
	case creating:
		return settlement.Create, true
	case processing:
		return settlement.Claim, true
	case claimable, expired, failed:
		if !api.now().Before(a.ClaimDeadline) && a.Results[settlement.Create] == settlement.Succeeded &&
			a.Results[settlement.Refund] != settlement.Succeeded {
			if a.Status == claimable {
				a.Status = expired
			}
			return settlement.Refund, true
		}
	}
	return "", false
}

func (api *API) reconcileOperation(ctx context.Context, a *allocation, op settlement.Operation) error {
	result, err := api.service.Lookup(ctx, a.ID, op)
	switch {
	case errors.Is(err, settlement.ErrNotFound):
		if _, known := a.Results[op]; known {
			return errors.New("settlement lookup lost an operation already recorded by the API")
		}
		if op != settlement.Refund && !api.now().Before(a.ClaimDeadline) {
			if op == settlement.Create {
				a.Status = failed
			} else {
				a.Status = expired
			}
			return nil
		}
		switch op {
		case settlement.Create:
			result, err = api.service.CreateEscrow(ctx, a.Terms)
		case settlement.Claim:
			result, err = api.service.ClaimEscrow(ctx, a.ID)
		case settlement.Refund:
			result, err = api.service.RefundEscrow(ctx, a.ID)
		}
	case err == nil && op == settlement.Refund && result.CanRetryRefund():
		result, err = api.service.RefundEscrow(ctx, a.ID)
	case err == nil && result.Status == settlement.Pending && api.demo != nil:
		result, err = api.demo.Resolve(a.ID, op, "")
	}
	if err != nil {
		return err
	}
	a.Results[op] = result.Status
	switch {
	case op == settlement.Create && result.Status == settlement.Succeeded:
		a.Status = claimable
	case op == settlement.Claim && result.Status == settlement.Succeeded:
		a.Status = received
	case op == settlement.Create && result.Status == settlement.Failed:
		a.Status = failed
	case op == settlement.Claim && result.Status == settlement.Failed:
		if api.now().Before(a.ClaimDeadline) {
			a.Status = failed
		} else {
			a.Status = expired
		}
	}
	return nil
}
