package route

import "net/http"

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="invoice.pdf"`)
	w.Write(renderInvoice())
}

func renderInvoice() []byte {
	return []byte("%PDF-1.7")
}
