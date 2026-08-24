package albionapi

type CurrentPrice struct {
	ItemID           string `json:"item_id"`
	City             string `json:"city"`
	SellPriceMin     int    `json:"sell_price_min"`
	SellPriceMinDate string `json:"sell_price_min_date"`
	SellPriceMax     int    `json:"sell_price_max"`
	BuyPriceMax      int    `json:"buy_price_max"`
	BuyPriceMaxDate  string `json:"buy_price_max_date"`
}

type HistoryEntry struct {
	Location string          `json:"location"`
	ItemID   string          `json:"item_id"`
	Quality  int             `json:"quality"`
	Data     []HistoryBucket `json:"data"`
}

type HistoryBucket struct {
	Timestamp string `json:"timestamp"`
	AvgPrice  int    `json:"avg_price"`
	ItemCount int    `json:"item_count"`
}
