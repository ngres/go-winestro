package winestro

type RoomPrice struct {
	Name  string  `xml:"preis_name" json:"name"`
	Value float64 `xml:"preis_wert" json:"value"`
}

// Room is a bookable room. Rooms are products: Number equals the product SKU.
type Room struct {
	Number      string      `xml:"zimmer_nr" json:"number"`
	ID          int         `xml:"zimmer_id" json:"id"`
	Beds        int         `xml:"zimmer_betten" json:"beds"`
	MaxGuests   int         `xml:"zimmer_personen" json:"max_guests"`
	Name        string      `xml:"zimmer_bezeichnung" json:"name"`
	Description string      `xml:"zimmer_beschreibung" json:"description,omitempty"`
	Prices      []RoomPrice `xml:"preise>preis" json:"prices,omitempty"`
}

// ListRooms returns all active rooms (getZimmer).
func (c *Client) ListRooms() ([]Room, error) {
	return fetchList[Room](c, "getZimmer", nil)
}

// RoomBooking is a booking of a room. Bookings are orders: OrderNumber
// works with GetOrderStatus.
type RoomBooking struct {
	OrderNumber int  `xml:"buchung_nummer" json:"order_number"`
	Status      int  `xml:"buchung_status" json:"status"` // see Booking* constants
	Start       Date `xml:"buchung_start" json:"start"`
	End         Date `xml:"buchung_ende" json:"end"`
}

// ListRoomBookings returns the current and future bookings of a room (getZimmerStatus).
func (c *Client) ListRoomBookings(roomNumber string) ([]RoomBooking, error) {
	return fetchList[RoomBooking](c, "getZimmerStatus", params{"artikelnr": roomNumber})
}
