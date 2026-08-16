package app

import (
	"testing"
	"time"

	"ejina-microgrid/internal/domain/battery"
	"ejina-microgrid/internal/domain/grid"
	"ejina-microgrid/internal/domain/workorder"
)

// TestFailoverEarlyInTheShiftKeepsOperationalState covers Rule 5 for a failover
// that happens before the first periodic snapshot of the shift has been taken:
// the backup controller takes over, and the dispatch state that operators
// already entered (cabins, work orders, grid state) must survive the takeover.
func TestFailoverEarlyInTheShiftKeepsOperationalState(t *testing.T) {
	a := New(testConfig(), nil)
	base := time.Now()
	a.SetClock(func() time.Time { return base })

	if err := a.RegisterCabin(battery.Cabin{
		ID: "c1", Name: "cabin-1", Capacity: 200, SOC: 80, Temperature: 25, Insulation: 5, Online: true,
	}); err != nil {
		t.Fatalf("register c1: %v", err)
	}
	if err := a.RegisterCabin(battery.Cabin{
		ID: "c2", Name: "cabin-2", Capacity: 200, SOC: 60, Temperature: 25, Insulation: 5, Online: true,
	}); err != nil {
		t.Fatalf("register c2: %v", err)
	}
	a.SetFleetDemand(150)
	order, err := a.CreateOrder("c1", battery.AnomalyTemperature, workorder.SeverityUrgent)
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if err := a.LoseExternalGrid(); err != nil {
		t.Fatalf("lose external grid: %v", err)
	}

	// No heartbeat ever arrives from the master, so the health check promotes
	// the backup controller.
	a.SetClock(func() time.Time { return base.Add(30 * time.Second) })
	if !a.CheckControllerHealth() {
		t.Fatal("expected the backup controller to take over")
	}
	if got := a.ControllerSnapshot().ActiveID; got != "backup-01" {
		t.Fatalf("active controller = %q, want backup-01", got)
	}

	if got := len(a.ListCabins()); got != 2 {
		t.Errorf("registered cabins after takeover = %d, want 2", got)
	}
	orders := a.ListOrders()
	if len(orders) != 1 {
		t.Errorf("work orders after takeover = %d, want 1", len(orders))
	} else if orders[0].ID != order.ID {
		t.Errorf("work order after takeover = %q, want %q", orders[0].ID, order.ID)
	}
	if got := a.GridSnapshot().State; got != grid.StateOffGrid {
		t.Errorf("grid state after takeover = %q, want %q", got, grid.StateOffGrid)
	}
	if got := a.Snapshot().FleetDemand; got != 150 {
		t.Errorf("fleet demand after takeover = %.1f, want 150", got)
	}
}
