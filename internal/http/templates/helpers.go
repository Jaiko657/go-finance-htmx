package templates

import (
	"encoding/json"
	"fmt"
)

type IncomeExpenseSummary struct {
	Year         int
	Month        int
	IncomeCents  int64
	ExpenseCents int64
}

func FormatCents(cents int64) string {
	return fmt.Sprintf("$%.2f", float64(cents)/100)
}

func FormatInt(i int) string {
	return fmt.Sprintf("%d", i)
}

func CSRFHeaderJSON(csrfToken string) string {
	b, _ := json.Marshal(map[string]string{"X-CSRF-Token": csrfToken})
	return string(b)
}
