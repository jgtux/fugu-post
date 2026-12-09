package linkedin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// The "com.linkedin.ugc.*" keys are LinkedIn's restli namespacing, not typos;
// they must match the documented payload exactly.
type ugcPost struct {
	Author          string          `json:"author"`
	LifecycleState  string          `json:"lifecycleState"`
	SpecificContent specificContent `json:"specificContent"`
	Visibility      visibility      `json:"visibility"`
}

type specificContent struct {
	ShareContent shareContent `json:"com.linkedin.ugc.ShareContent"`
}

type shareContent struct {
	ShareCommentary    commentary `json:"shareCommentary"`
	ShareMediaCategory string     `json:"shareMediaCategory"`
	Media              []media    `json:"media,omitempty"`
}

type commentary struct {
	Text string `json:"text"`
}

type media struct {
	Status   string `json:"status"`
	MediaURN string `json:"media,omitempty"`
	// Thumbnails is where an ARTICLE share carries its uploaded image URN.
	// Setting `media` with category ARTICLE fails validation with
	// "media type validation failed for category".
	Thumbnails  []thumbnail `json:"thumbnails,omitempty"`
	OriginalURL string      `json:"originalUrl,omitempty"`
	Title       *textBlock  `json:"title,omitempty"`
	Description *textBlock  `json:"description,omitempty"`
}

// thumbnail is the record shape restli requires for an article thumbnail;
// a bare URN string fails with "record type is not backed by a DataMap".
type thumbnail struct {
	Type string `json:"type"`
	URN  string `json:"urn"`
}

// textBlock is how LinkedIn wraps free text inside a media entry.
type textBlock struct {
	Text string `json:"text"`
}

type visibility struct {
	MemberNetworkVisibility string `json:"com.linkedin.ugc.MemberNetworkVisibility"`
}

// PostText publishes a text-only share and returns the post id from the
// X-RestLi-Id header.
func (c *Client) PostText(ctx context.Context, author, text, visibility string) (string, error) {
	return c.postShare(ctx, author, visibility, shareContent{
		ShareCommentary:    commentary{Text: text},
		ShareMediaCategory: "NONE",
	})
}

// PostImage publishes a share with one image attached. The image goes through
// the register → binary PUT → share sequence LinkedIn requires.
func (c *Client) PostImage(ctx context.Context, author, imgPath, caption, visibility string) (string, error) {
	asset, err := c.uploadFeedImage(ctx, author, imgPath)
	if err != nil {
		return "", err
	}
	return c.postShare(ctx, author, visibility, shareContent{
		ShareCommentary:    commentary{Text: caption},
		ShareMediaCategory: "IMAGE",
		Media:              []media{{Status: "READY", MediaURN: asset}},
	})
}

// PostArticle publishes a share with a link card. LinkedIn builds the card by
// crawling the page's Open Graph tags; the uploaded thumbPath is ignored in
// practice (ARTICLE shares reject `media` and drop `thumbnails`), so a page
// whose og:image is WebP renders a card without an image. Use PostImage when
// the image must show.
func (c *Client) PostArticle(ctx context.Context, author, text, url, title, description, thumbPath, visibility string) (string, error) {
	if url == "" {
		return "", errors.New("linkedin: article url is empty")
	}
	m := media{Status: "READY", OriginalURL: url}
	if title != "" {
		m.Title = &textBlock{Text: title}
	}
	if description != "" {
		m.Description = &textBlock{Text: description}
	}
	if thumbPath != "" {
		asset, err := c.uploadFeedImage(ctx, author, thumbPath)
		if err != nil {
			return "", err
		}
		m.Thumbnails = []thumbnail{{Type: "image", URN: asset}}
	}
	return c.postShare(ctx, author, visibility, shareContent{
		ShareCommentary:    commentary{Text: text},
		ShareMediaCategory: "ARTICLE",
		Media:              []media{m},
	})
}

func (c *Client) postShare(ctx context.Context, author, vis string, sc shareContent) (string, error) {
	if vis != "PUBLIC" && vis != "CONNECTIONS" {
		return "", fmt.Errorf("linkedin: visibility must be PUBLIC or CONNECTIONS, got %q", vis)
	}
	body, err := json.Marshal(ugcPost{
		Author:          author,
		LifecycleState:  "PUBLISHED",
		SpecificContent: specificContent{ShareContent: sc},
		Visibility:      visibility{MemberNetworkVisibility: vis},
	})
	if err != nil {
		return "", fmt.Errorf("linkedin: encoding share payload: %w", err)
	}

	resp, err := c.do(ctx, "ugcPosts", http.MethodPost, APIBase+"/v2/ugcPosts", map[string]string{
		"X-Restli-Protocol-Version": restliVersion,
		"Content-Type":              "application/json",
	}, body)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	id := resp.Header.Get("X-RestLi-Id")
	if id == "" {
		return "", errors.New("linkedin: ugcPosts returned no X-RestLi-Id — the post may not have been created")
	}
	return id, nil
}
