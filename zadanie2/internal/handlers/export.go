package handlers

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strconv"
)

// GET /expenses/export
func (h *ExpenseHandler) Export(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}

	expenses, err := h.repo.GetAll(userID)
	if err != nil {
		serverError(w, err)
		return
	}

	var buffer bytes.Buffer
	// Добавляем BOM, чтобы Excel распознал UTF-8.
	buffer.WriteString("\xEF\xBB\xBF")
	writer := csv.NewWriter(&buffer)

	writer.Comma = ';'

	// Заголовки столбцов CSV-файла.
	if err := writer.Write([]string{
		"Дата",
		"Сумма",
		"Описание",
		"Категория",
	}); err != nil {
		serverError(w, err)
		return
	}

	// Записываем каждую трату.
	for _, expense := range expenses {
		record := []string{
			expense.Date.Format("2006-01-02"),
			strconv.FormatFloat(expense.Amount, 'f', 2, 64),
			expense.Description,
			expense.CategoryName,
		}

		if err := writer.Write(record); err != nil {
			serverError(w, err)
			return
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		serverError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set(
		"Content-Disposition",
		`attachment; filename="my_expenses.csv"`,
	)

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buffer.Bytes())
}
