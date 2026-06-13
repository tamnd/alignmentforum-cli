package alignmentforum

import (
	"strings"
	"time"
)

// Post is the record emitted for Alignment Forum posts.
type Post struct {
	Rank     int    `json:"rank"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Score    int    `json:"score"`
	Comments int    `json:"comments"`
	Words    int    `json:"words"`
	Tags     string `json:"tags"`
	Posted   string `json:"posted"`
	URL      string `json:"url"`
}

// User is the record emitted for Alignment Forum user profiles.
type User struct {
	Username     string `json:"username"`
	DisplayName  string `json:"display_name"`
	Karma        int    `json:"karma"`
	PostCount    int    `json:"post_count"`
	CommentCount int    `json:"comment_count"`
	Bio          string `json:"bio"`
	URL          string `json:"url"`
}

// Tag is the record emitted by the tags command.
type Tag struct {
	Rank int    `json:"rank"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ─── wire types from GraphQL ──────────────────────────────────────────────────

type gqlPostsResp struct {
	Posts struct {
		Results []gqlPost `json:"results"`
	} `json:"posts"`
}

type gqlPostResp struct {
	Post struct {
		Result *gqlPost `json:"result"`
	} `json:"post"`
}

type gqlUserResp struct {
	User struct {
		Result *gqlUser `json:"result"`
	} `json:"user"`
}

type gqlPost struct {
	ID           string   `json:"_id"`
	Title        string   `json:"title"`
	PageURL      string   `json:"pageUrl"`
	PostedAt     string   `json:"postedAt"`
	Score        float64  `json:"score"`
	BaseScore    float64  `json:"baseScore"`
	CommentCount int      `json:"commentCount"`
	WordCount    int      `json:"wordCount"`
	User         gqlUser  `json:"user"`
	Tags         []gqlTag `json:"tags"`
}

type gqlUser struct {
	ID           string `json:"_id"`
	Username     string `json:"username"`
	DisplayName  string `json:"displayName"`
	Bio          string `json:"bio"`
	Karma        int    `json:"karma"`
	PostCount    int    `json:"postCount"`
	CommentCount int    `json:"commentCount"`
}

type gqlTag struct {
	Name string `json:"name"`
}

type gqlError struct {
	Message string `json:"message"`
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func gqlPostToPost(p *gqlPost, rank int) Post {
	author := p.User.DisplayName
	if author == "" {
		author = p.User.Username
	}

	var tagNames []string
	for i, t := range p.Tags {
		if i >= 3 {
			break
		}
		tagNames = append(tagNames, t.Name)
	}
	tags := strings.Join(tagNames, ", ")

	posted := parseDate(p.PostedAt)

	return Post{
		Rank:     rank,
		Title:    p.Title,
		Author:   author,
		Score:    int(p.Score),
		Comments: p.CommentCount,
		Words:    p.WordCount,
		Tags:     tags,
		Posted:   posted,
		URL:      p.PageURL,
	}
}

func gqlUserToUser(u *gqlUser, slug, baseURL string) User {
	profileURL := strings.TrimRight(baseURL, "/") + "/users/" + slug
	return User{
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		Karma:        u.Karma,
		PostCount:    u.PostCount,
		CommentCount: u.CommentCount,
		Bio:          u.Bio,
		URL:          profileURL,
	}
}

func parseDate(s string) string {
	if s == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		// try without sub-seconds
		t, err = time.Parse("2006-01-02T15:04:05Z", s)
		if err != nil {
			return s
		}
	}
	return t.UTC().Format("2006-01-02")
}
