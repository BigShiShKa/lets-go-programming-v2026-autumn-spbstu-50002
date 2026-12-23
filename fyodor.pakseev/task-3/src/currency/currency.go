package currency

type Rate float64

type Currency struct {
	NumCode  int    `json:"num_code"`
	CharCode string `json:"char_code"`
	Value    Rate   `json:"value"`
}
