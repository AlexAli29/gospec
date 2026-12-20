-- name: ReadInvoice :one
SELECT * FROM invoices WHERE id = $1;
