package pointersanderrors

import "testing"

func TestWallet(t *testing.T) {
	t.Run("Transaction", func(t *testing.T) {
		wallet := Wallet{}

		wallet.Deposit(10)

		got := wallet.Balance()
		want := Bitcoin(10)

		if got != want {
			t.Errorf("Transaction: got %d want %d", got, want)
		}
	})

	t.Run("Bitcoin string", func(t *testing.T) {
		btc := Bitcoin(10)
		got := btc.String()
		want := "10 BTC"

		if got != want {
			t.Errorf("Bitcoin: got %s want %s", got, want)
		}
	})

}
