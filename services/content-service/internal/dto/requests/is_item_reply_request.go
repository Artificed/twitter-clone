package requests

// IsItemReplyRequest defines the structure for checking if an item is a reply.
type IsItemReplyRequest struct {
	ItemID string `json:"item_id"`
}
