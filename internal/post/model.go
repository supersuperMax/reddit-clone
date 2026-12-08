package post

type Post struct {
	ID               string    `json:"id"`
	Title            string    `json:"title"`
	Category         string    `json:"category"`
	Author           Author    `json:"author"`
	Score            int       `json:"score"`
	Votes            []Vote    `json:"votes"`
	Comments         []Comment `json:"comments"`
	Created          string    `json:"created"`
	Views            int       `json:"views"`
	UpvotePercentage float32       `json:"upvotePercentage"`
	Type             string    `json:"type"`
	URL              string    `json:"url"`
}

type Author struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin"`
}

type Vote struct {
	User string `json:"user"`
	Vote int    `json:"vote"`
}

type Comment struct {
	ID      string `json:"id"`
	Author  Author `json:"author"`
	Body    string `json:"body"`
	Created string `json:"created"`
}
