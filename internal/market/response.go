package market

import "fmt"

const albionRenderItemURL = "https://render.albiononline.com/v1/item/%s.png"

type Response struct {
	Content  string
	ImageURL string
}

func ItemImageURL(itemID string) string {
	return fmt.Sprintf(albionRenderItemURL, itemID)
}

func textResponse(content string) Response {
	return Response{Content: content}
}

func responseWithItemImage(content string, itemID string) Response {
	return Response{Content: content, ImageURL: ItemImageURL(itemID)}
}

func responsesWithItemImage(messages []string, itemID string) []Response {
	responses := make([]Response, 0, len(messages))
	imageURL := ItemImageURL(itemID)
	for i, message := range messages {
		response := Response{Content: message}
		if i == 0 {
			response.ImageURL = imageURL
		}
		responses = append(responses, response)
	}
	return responses
}
