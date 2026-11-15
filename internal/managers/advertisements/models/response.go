package models

type Photo struct {
	Id              string `json:"id,omitempty"`
	AdvertisementId string `json:"advertisement_id,omitempty"`
	Url             string `json:"url,omitempty"`
	SortOrder       int    `json:"sort_order,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
}

type PhotoResponse struct {
	Id        string `json:"id,omitempty"`
	Url       string `json:"url,omitempty"`
	SortOrder int    `json:"sort_order,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

type User struct {
	BirthDate string `json:"birth_date,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	Email     string `json:"email,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	Id        string `json:"id,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type UserResponse struct {
	BirthDate string `json:"birth_date,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	Email     string `json:"email,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	Id        string `json:"id,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type Advertisement struct {
	Id          string  `json:"id,omitempty"`
	UserId      string  `json:"user_id,omitempty"`
	Title       string  `json:"title,omitempty"`
	Description string  `json:"description,omitempty"`
	Price       float64 `json:"price,omitempty"`
	Quantity    int     `json:"quantity,omitempty"`
	CreatedAt   string  `json:"created_at,omitempty"`
	UpdatedAt   string  `json:"updated_at,omitempty"`
	Photos      []Photo `json:"photos,omitempty"`
	User        *User   `json:"user,omitempty"`
}

type AdvertisementCreateResponse struct {
	CreatedAt   string          `json:"created_at,omitempty"`
	Description string          `json:"description,omitempty"`
	Id          string          `json:"id,omitempty"`
	Photos      []PhotoResponse `json:"photos,omitempty"`
	Title       string          `json:"title,omitempty"`
	Price       float64         `json:"price,omitempty"`
	Quantity    int             `json:"quantity,omitempty"`
	UpdatedAt   string          `json:"updated_at,omitempty"`
	User        *User           `json:"user,omitempty"`
	UserId      string          `json:"user_id,omitempty"`
}

type AdvertisementsListResponse struct {
	Items      []Advertisement `json:"items"`
	HasNext    bool            `json:"has_next,omitempty"`
	NextCursor string          `json:"next_cursor,omitempty"`
	Total      int             `json:"total,omitempty"`
}

type AdvertisementResponse struct {
	CreatedAt   string          `json:"created_at,omitempty"`
	Description string          `json:"description,omitempty"`
	Id          string          `json:"id,omitempty"`
	Photos      []PhotoResponse `json:"photos,omitempty"`
	Title       string          `json:"title,omitempty"`
	Price       float64         `json:"price,omitempty"`
	Quantity    int             `json:"quantity,omitempty"`
	UpdatedAt   string          `json:"updated_at,omitempty"`
	User        *UserResponse   `json:"user,omitempty"`
	UserId      string          `json:"user_id,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	// Details ? `json:"details"`  -- неизвестный тип, в свагере не написано, но судя по всему тип string
	Details string `json:"details"`
}
