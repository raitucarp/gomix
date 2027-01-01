package expenses

import (
	"slices"
	"sync"
	"time"
)

// Ledger keeps every expense in memory, behind a mutex.
type Ledger struct {
	mutex    sync.Mutex
	expenses []Expense
}

// Record adds an expense.
func (ledger *Ledger) Record(expense Expense) {
	ledger.mutex.Lock()
	defer ledger.mutex.Unlock()
	ledger.expenses = append(ledger.expenses, expense)
}

// In is the month's expenses, the latest first.
func (ledger *Ledger) In(month Month) []Expense {
	ledger.mutex.Lock()
	defer ledger.mutex.Unlock()
	var found []Expense
	for _, expense := range ledger.expenses {
		if month.Holds(expense.Spent) {
			found = append(found, expense)
		}
	}
	slices.SortStableFunc(found, func(first, second Expense) int { return second.Spent.Compare(first.Spent) })
	return found
}

// ledger is the app's ledger, started with a few weeks of spending up to
// today, so the charts have something to show.
var ledger = startingLedger(time.Now())

// startingLedger records some expenses on the days before today.
func startingLedger(today time.Time) *Ledger {
	day := func(daysAgo int) time.Time {
		return time.Date(today.Year(), today.Month(), today.Day()-daysAgo, 0, 0, 0, 0, time.UTC)
	}
	started := &Ledger{}
	for _, expense := range []Expense{
		{day(0), "Bread and cheese", Groceries, 865},
		{day(1), "Bus pass top-up", Transport, 2000},
		{day(2), "Cinema", Leisure, 1250},
		{day(4), "Weekly shop", Groceries, 6420},
		{day(6), "Light bulbs", Home, 990},
		{day(8), "Pharmacy", Health, 1475},
		{day(11), "Weekly shop", Groceries, 5810},
		{day(13), "Train to the coast", Transport, 3460},
		{day(15), "Paint for the hall", Home, 4200},
		{day(18), "Weekly shop", Groceries, 6035},
		{day(20), "Concert tickets", Leisure, 4800},
		{day(25), "Weekly shop", Groceries, 5590},
		{day(29), "Dentist", Health, 6000},
		{day(33), "Weekly shop", Groceries, 6170},
		{day(38), "Taxi home", Transport, 2350},
		{day(41), "New kettle", Home, 3499},
	} {
		started.Record(expense)
	}
	return started
}
