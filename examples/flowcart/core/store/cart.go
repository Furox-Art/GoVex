package store

import (
	"fmt"
	"strings"

	"github.com/newoxanamerym/GoVex/pkg/flow"
)

type Product struct {
	ID       string
	Name     string
	Category string
	Price    int
	InStock  bool
}

var Categories = []string{"All", "Hardware", "Accessories", "Audio"}

var Products = []Product{
	{ID: "kb-mech", Name: "Tactile Mechanical Keyboard", Category: "Hardware", Price: 129, InStock: true},
	{ID: "mouse-ergo", Name: "Precision Wireless Mouse", Category: "Hardware", Price: 79, InStock: true},
	{ID: "stand-alu", Name: "Anodized Laptop Stand", Category: "Accessories", Price: 54, InStock: true},
	{ID: "dac-amp", Name: "Studio USB-C DAC", Category: "Audio", Price: 145, InStock: false},
	{ID: "cable-coil", Name: "Braided Coiled Cable", Category: "Accessories", Price: 29, InStock: true},
	{ID: "mon-arm", Name: "Desk Monitor Arm", Category: "Hardware", Price: 110, InStock: false},
}

func FilterProducts(query, category string, inStockOnly bool) []Product {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]Product, 0, len(Products))
	for _, p := range Products {
		if category != "" && category != "All" && p.Category != category {
			continue
		}
		if inStockOnly && !p.InStock {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.Category), q) {
			continue
		}
		out = append(out, p)
	}
	return out
}

type CartItem struct {
	ID    string
	Name  string
	Price int
	Qty   int
}

type CartState struct {
	Items []CartItem
}

type CartActions struct {
	Add       func(p Product)
	UpdateQty func(id string, delta int)
	Remove    func(id string)
	Reset     func()
}

// Cart is session-isolated: each browser tab owns an independent Vault while sharing
// reactive access across Main.gox, Catalog.gox, and Cart.gox without prop drilling.
var Cart = flow.DefineWithActions("cart", CartState{}, func(ctrl flow.Controller[CartState]) CartActions {
	return CartActions{
		Add: func(p Product) {
			ctrl.Mutate(func(s *CartState) {
				for i := range s.Items {
					if s.Items[i].ID == p.ID {
						s.Items[i].Qty++
						return
					}
				}
				s.Items = append(s.Items, CartItem{
					ID:    p.ID,
					Name:  p.Name,
					Price: p.Price,
					Qty:   1,
				})
			})
		},
		UpdateQty: func(id string, delta int) {
			ctrl.Mutate(func(s *CartState) {
				for i := range s.Items {
					if s.Items[i].ID == id {
						next := s.Items[i].Qty + delta
						if next <= 0 {
							s.Items = append(s.Items[:i], s.Items[i+1:]...)
						} else {
							s.Items[i].Qty = next
						}
						return
					}
				}
			})
		},
		Remove: func(id string) {
			ctrl.Mutate(func(s *CartState) {
				for i := range s.Items {
					if s.Items[i].ID == id {
						s.Items = append(s.Items[:i], s.Items[i+1:]...)
						return
					}
				}
			})
		},
		Reset: func() {
			ctrl.Reset()
		},
	}
})

// Derived flows automatically recompute from Cart when bound via `derived flow`.
var CartCount = flow.Derived(Cart, func(s CartState) int {
	total := 0
	for _, it := range s.Items {
		total += it.Qty
	}
	return total
})

var CartTotal = flow.Derived(Cart, func(s CartState) int {
	sum := 0
	for _, it := range s.Items {
		sum += it.Price * it.Qty
	}
	return sum
})

type ActivityState struct {
	TotalAdded int
	LastEvent  string
}

// Activity is a real-time shared flow: updates from any open tab fan out to all connected tabs.
var Activity = flow.DefineShared("activity", ActivityState{
	TotalAdded: 0,
	LastEvent:  "Storefront ready",
})

func RecordActivity(ctrl flow.Controller[ActivityState], label string) {
	ctrl.Mutate(func(a *ActivityState) {
		a.TotalAdded++
		a.LastEvent = fmt.Sprintf("Added %s", label)
	})
}
