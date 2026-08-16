package models

// ListParams represents query parameters for the list endpoint.
type ListParams struct {
	Size   *int    `form:"size"`
	Cursor *string `form:"cursor"`

	// price
	MinPrice *int64 `form:"min_price"`
	MaxPrice *int64 `form:"max_price"`

	BrandID  []string `form:"brand_id"`
	Category []string `form:"category"`

	Gender        []string `form:"gender"`
	SizeLetter    []string `form:"size_letter"`
	SizeNumberMin *int16   `form:"size_number_min"`
	SizeNumberMax *int16   `form:"size_number_max"`

	Condition []uint8 `form:"condition"`

	// geo
	Lat          *float64 `form:"lat"`
	Lon          *float64 `form:"lon"`
	RadiusMeters *uint32  `form:"radius_meters"`

	// text search
	Q *string `form:"q"`
}

func (p *ListParams) GetSize() int {
	if p.Size == nil {
		return 20
	}
	return *p.Size
}

// AdvertDto is the list response item.
type AdvertDto struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Price       int64     `json:"price"`
	Gender      string    `json:"gender"`
	Condition   *uint8    `json:"condition,omitempty"`
	CreatedTime *string   `json:"created_time,omitempty"`
	Address     *Address  `json:"address,omitempty"`
	Brand       *Brand    `json:"brand,omitempty"`
	Pictures    []Picture `json:"pictures,omitempty"`
	SizeLetter  *string   `json:"size_letter,omitempty"`
	SizeNumber  *int16    `json:"size_number,omitempty"`
	Subways     []Subway  `json:"subways,omitempty"`
}

// AdvertDtoDetails is the detailed response item.
type AdvertDtoDetails struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Price       int64           `json:"price"`
	Gender      string          `json:"gender"`
	Condition   *uint8          `json:"condition,omitempty"`
	CreatedTime *string         `json:"created_time,omitempty"`
	Address     *AddressDetails `json:"address,omitempty"`
	Brand       *Brand          `json:"brand,omitempty"`
	Categories  []Category      `json:"categories,omitempty"`
	Colors      []Color         `json:"colors,omitempty"`
	Pictures    []Picture       `json:"pictures,omitempty"`
	SizeLetter  *string         `json:"size_letter,omitempty"`
	SizeNumber  *int16          `json:"size_number,omitempty"`
	Subways     []Subway        `json:"subways,omitempty"`
}

type Address struct {
	City string `json:"city"`
}

type AddressDetails struct {
	City        string   `json:"city"`
	Housenumber string   `json:"housenumber"`
	Street      string   `json:"street"`
	Location    Location `json:"location"`
}

type Location struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type Brand struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Color struct {
	ColorID string `json:"color_id"`
	Order   int32  `json:"order"`
}

type Picture struct {
	Order int32  `json:"order"`
	URL   string `json:"url"`
}

type Subway struct {
	DistanceMeters int32  `json:"distance_meters"`
	LineColor      string `json:"line_color"`
	StationName    string `json:"station_name"`
}

// CursorResponse is a generic paginated response.
type CursorResponse[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor,omitempty"`
}

// OpenSearch response DTOs.
type OsResponse[T any] struct {
	Hits OsHits[T] `json:"hits"`
}

type OsHits[T any] struct {
	Hits []OsHit[T] `json:"hits"`
}

type OsHit[T any] struct {
	Source T           `json:"_source"`
	Sort   []interface{} `json:"sort"`
}

// Embedding DTOs.
type OpenRouterEmbeddingResponse struct {
	Data []EmbeddingData `json:"data"`
}

type EmbeddingData struct {
	Embedding []float32 `json:"embedding"`
}
