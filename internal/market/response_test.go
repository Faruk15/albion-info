package market

import "testing"

func TestItemImageURLUsesAlbionRenderEndpoint(t *testing.T) {
	got := ItemImageURL("T4_ROCK_LEVEL4@4")
	want := "https://render.albiononline.com/v1/item/T4_ROCK_LEVEL4@4.png"
	if got != want {
		t.Fatalf("ItemImageURL() = %q, want %q", got, want)
	}
}
