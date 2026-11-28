package service

import (
	"reflect"
	"testing"

	"github.com/amiraminb/coinwarrior/internal/model"
)

func TestManualBalancesSurviveTransactionsAndFailedCheckIn(t *testing.T) {
	// A legacy account has a live balance but no record of how it was set.
	r := &fakeRepo{accounts: []model.Account{{Name: "Checking", Currency: "CAD", BalanceMinor: 12300}}}
	s := New(r)
	if _, err := s.AddAccount("Savings", "USD", "300"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateAccountBalances([]AccountBalanceInput{{"Checking", "111"}, {"Savings", "350"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateAccountBalance("checking", "-20.55"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddTransaction("expense", "5", "CAD", "", "Dining", "Checking", "", ""); err != nil {
		t.Fatal(err)
	}
	for i, want := range [][]int64{{11100, -2055}, {30000, 35000}} {
		var got []int64
		for _, record := range r.accounts[i].BalanceHistory {
			if record.RecordedAt.IsZero() {
				t.Fatal("missing check-in timestamp")
			}
			got = append(got, record.BalanceMinor)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s history = %v, want %v", r.accounts[i].Name, got, want)
		}
	}
	if r.accounts[0].BalanceMinor != -2555 || r.accounts[1].BalanceMinor != 35000 {
		t.Fatalf("unexpected live balances: %+v", r.accounts)
	}
	before := cloneAccounts(r.accounts)
	if _, err := s.UpdateAccountBalances([]AccountBalanceInput{{"Checking", "999"}, {"Savings", "invalid"}}); err == nil {
		t.Fatal("accepted invalid second balance")
	}
	if !reflect.DeepEqual(r.accounts, before) {
		t.Fatal("failed check-in partially changed account balances or history")
	}
}
