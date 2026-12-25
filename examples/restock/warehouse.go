package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	incur "github.com/smithersai/incur"
)

// exitBusy is EX_TEMPFAIL from sysexits.h: the same command may work later.
const exitBusy = 75

// errStalePlan means a plan no longer matches the stock it was drafted from.
var errStalePlan = errors.New("stale plan")

// lockWait is how long a write waits for another process before giving up.
var lockWait = 2 * time.Second

//go:embed seed.json
var seed []byte

type warehouse struct {
	Items  []item  `json:"items"`
	Orders []order `json:"orders"`
}

type item struct {
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Supplier     string `json:"supplier"`
	OnHand       int    `json:"onHand"`
	OnOrder      int    `json:"onOrder"`
	ReorderPoint int    `json:"reorderPoint"`
	Target       int    `json:"target"`
	CaseSize     int    `json:"caseSize"`
	UnitCents    int    `json:"unitCents"`
}

type order struct {
	ID         string      `json:"id"`
	PlanID     string      `json:"planId"`
	Supplier   string      `json:"supplier"`
	Lines      []orderLine `json:"lines"`
	TotalCents int         `json:"totalCents"`
}

type orderLine struct {
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
	CostCents int    `json:"costCents"`
}

// low reports whether an item needs reordering, counting stock on its way.
func (i item) low() bool { return i.OnHand+i.OnOrder <= i.ReorderPoint }

// plan drafts the order that brings a supplier's low items back to target, in
// full cases. The plan ID is a hash of the draft, so it stays valid only while
// planning again would give the same order. The hash includes how many orders
// came before, so a later order with the same lines is not taken for a retry.
func (w *warehouse) plan(supplier string) (order, error) {
	draft := order{Supplier: supplier}
	suppliers := []string{}
	for _, it := range w.Items {
		suppliers = append(suppliers, it.Supplier)
		if it.Supplier != supplier || !it.low() {
			continue
		}
		missing := it.Target - it.OnHand - it.OnOrder
		cases := (missing + it.CaseSize - 1) / it.CaseSize
		line := orderLine{SKU: it.SKU, Quantity: cases * it.CaseSize}
		line.CostCents = line.Quantity * it.UnitCents
		draft.Lines = append(draft.Lines, line)
		draft.TotalCents += line.CostCents
	}
	if !slices.Contains(suppliers, supplier) {
		slices.Sort(suppliers)
		return order{}, incur.NewIncurError(incur.IncurErrorOptions{
			Code: "UNKNOWN_SUPPLIER",
			Message: fmt.Sprintf("No supplier %q. Use one of: %s.",
				supplier, strings.Join(slices.Compact(suppliers), ", ")),
		})
	}
	content, err := json.Marshal([]any{len(w.Orders), draft})
	if err != nil {
		return order{}, err
	}
	draft.PlanID = fmt.Sprintf("plan_%x", sha256.Sum256(content))[:17]
	return draft, nil
}

// submit places a plan if it still matches the stock. Submitting a plan that was
// already placed returns the existing order, so a retry never orders twice.
func (w *warehouse) submit(supplier, planID string) (placed order, repeated bool, err error) {
	for _, existing := range w.Orders {
		if existing.PlanID == planID && existing.Supplier == supplier {
			return existing, true, nil
		}
	}
	placed, err = w.plan(supplier)
	if err != nil {
		return order{}, false, err
	}
	if len(placed.Lines) == 0 || placed.PlanID != planID {
		return order{}, false, errStalePlan
	}
	placed.ID = fmt.Sprintf("PO-%d", 1001+len(w.Orders))
	w.Orders = append(w.Orders, placed)
	for _, line := range placed.Lines {
		w.item(line.SKU).OnOrder += line.Quantity
	}
	return placed, false, nil
}

// receive books a delivery into stock, against open orders first.
func (w *warehouse) receive(sku string, quantity int) (item, error) {
	it := w.item(sku)
	if it == nil {
		return item{}, incur.NewIncurError(incur.IncurErrorOptions{
			Code:    "UNKNOWN_SKU",
			Message: fmt.Sprintf("No item %q. Run `stock list` to see every SKU.", sku),
		})
	}
	it.OnHand += quantity
	it.OnOrder -= min(it.OnOrder, quantity)
	return *it, nil
}

func (w *warehouse) item(sku string) *item {
	for i := range w.Items {
		if w.Items[i].SKU == sku {
			return &w.Items[i]
		}
	}
	return nil
}

// store keeps the warehouse in a JSON file, standing in for your database.
type store struct{ dir string }

func (s store) path() string { return filepath.Join(s.dir, "warehouse.json") }

// read returns the saved warehouse, or the seed data before the first write.
func (s store) read() (*warehouse, error) {
	data, err := os.ReadFile(s.path())
	if errors.Is(err, fs.ErrNotExist) {
		data, err = seed, nil
	}
	if err != nil {
		return nil, err
	}
	var w warehouse
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("read %s: %w", s.path(), err)
	}
	return &w, nil
}

// update applies change and saves the result, all under one lock. Without that,
// another process could move stock between submit's check and its write. With a
// database, do the same work in one transaction.
func (s store) update(change func(*warehouse) error) error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()

	w, err := s.read()
	if err != nil {
		return err
	}
	if err := change(w); err != nil {
		return err
	}
	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return err
	}
	// Rename so that readers, which take no lock, never see half a file.
	next := s.path() + ".tmp"
	if err := os.WriteFile(next, data, 0o600); err != nil {
		return err
	}
	return os.Rename(next, s.path())
}

func (s store) lock() (unlock func(), err error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return nil, err
	}
	path := s.path() + ".lock"
	for deadline := time.Now().Add(lockWait); ; time.Sleep(5 * time.Millisecond) {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_ = file.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, incur.NewIncurError(incur.IncurErrorOptions{
				Code:      "STORE_BUSY",
				Message:   fmt.Sprintf("Another restock process is writing, so nothing was changed. Try again; if none is running, delete %s.", path),
				Retryable: true,
				ExitCode:  exitBusy,
			})
		}
	}
}
