package linkedin

import (
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"os"

	"golang.org/x/image/webp"
)

// uploadFeedImage runs the LinkedIn image sequence: reserve a slot, PUT the
// binary, and return the asset URN the share must reference.
func (c *Client) uploadFeedImage(ctx context.Context, owner, imgPath string) (string, error) {
	path, cleanup, err := ensureUploadable(imgPath)
	if err != nil {
		return "", err
	}
	defer cleanup()

	uploadURL, asset, err := c.RegisterImageUpload(ctx, owner)
	if err != nil {
		return "", err
	}
	if err := c.uploadBinary(ctx, uploadURL, path); err != nil {
		return "", err
	}
	return asset, nil
}

// RegisterImageUpload reserves an image slot for the feedshare-image recipe
// and returns the one-time upload URL plus the asset URN.
func (c *Client) RegisterImageUpload(ctx context.Context, owner string) (uploadURL, asset string, err error) {
	payload, err := json.Marshal(registerUploadRequest{
		RegisterUploadRequest: registerUpload{
			Recipes:              []string{"urn:li:digitalmediaRecipe:feedshare-image"},
			Owner:                owner,
			ServiceRelationships: []serviceRelationship{{RelationshipType: "OWNER", Identifier: "urn:li:userGeneratedContent"}},
		},
	})
	if err != nil {
		return "", "", fmt.Errorf("linkedin: encoding registerUpload payload: %w", err)
	}

	resp, err := c.do(ctx, "registerUpload", http.MethodPost, APIBase+"/v2/assets?action=registerUpload", map[string]string{
		"X-Restli-Protocol-Version": restliVersion,
		"Content-Type":              "application/json",
	}, payload)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	var out registerUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", fmt.Errorf("linkedin: decoding registerUpload response: %w", err)
	}
	uploadURL = out.Value.UploadMechanism[mediaUploadKey].UploadURL
	asset = out.Value.Asset
	if uploadURL == "" || asset == "" {
		return "", "", fmt.Errorf("linkedin: registerUpload returned no upload URL or asset")
	}
	return uploadURL, asset, nil
}

type registerUploadRequest struct {
	RegisterUploadRequest registerUpload `json:"registerUploadRequest"`
}

type registerUpload struct {
	Recipes              []string              `json:"recipes"`
	Owner                string                `json:"owner"`
	ServiceRelationships []serviceRelationship `json:"serviceRelationships"`
}

type serviceRelationship struct {
	RelationshipType string `json:"relationshipType"`
	Identifier       string `json:"identifier"`
}

// The upload mechanism key is LinkedIn's restli namespacing again.
const mediaUploadKey = "com.linkedin.digitalmedia.uploading.MediaUploadHttpRequest"

type registerUploadResponse struct {
	Value struct {
		UploadMechanism map[string]struct {
			UploadURL string `json:"uploadUrl"`
		} `json:"uploadMechanism"`
		Asset string `json:"asset"`
	} `json:"value"`
}

// uploadBinary PUTs the raw image to the one-time upload URL. The Bearer
// header is harmless here even though the URL embeds its own authorization.
func (c *Client) uploadBinary(ctx context.Context, uploadURL, path string) error {
	resp, err := c.do(ctx, "imageUpload", http.MethodPut, uploadURL, map[string]string{
		"Content-Type": "application/octet-stream",
	}, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

// ensureUploadable returns a path LinkedIn accepts (JPEG/PNG/GIF). The blog
// emits webp og_images, which the upload endpoint rejects; webp is transcoded
// to PNG in a temp file that the returned cleanup removes. Detection is by
// magic bytes, not extension, because extensions lie.
func ensureUploadable(path string) (string, func(), error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, fmt.Errorf("linkedin: opening image: %w", err)
	}
	defer f.Close()

	head := make([]byte, 12)
	if _, err := io.ReadFull(f, head); err != nil {
		return "", nil, fmt.Errorf("linkedin: reading image header of %s: %w", path, err)
	}

	switch {
	case isWebp(head):
		img, err := webp.Decode(f)
		if err != nil {
			return "", nil, fmt.Errorf("linkedin: decoding webp %s: %w", path, err)
		}
		tmp, err := os.CreateTemp("", "fugupost-*.png")
		if err != nil {
			return "", nil, fmt.Errorf("linkedin: creating temp png: %w", err)
		}
		if err := png.Encode(tmp, img); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			return "", nil, fmt.Errorf("linkedin: encoding png: %w", err)
		}
		tmp.Close()
		return tmp.Name(), func() { os.Remove(tmp.Name()) }, nil

	case isJPEG(head), isPNG(head), isGIF(head):
		return path, func() {}, nil

	default:
		return "", nil, fmt.Errorf("linkedin: unsupported image format for %s (jpeg/png/gif only; webp is converted automatically)", path)
	}
}

func isWebp(h []byte) bool { return string(h[0:4]) == "RIFF" && string(h[8:12]) == "WEBP" }
func isJPEG(h []byte) bool { return h[0] == 0xFF && h[1] == 0xD8 && h[2] == 0xFF }
func isPNG(h []byte) bool  { return h[0] == 0x89 && h[1] == 0x50 && h[2] == 0x4E && h[3] == 0x47 }
func isGIF(h []byte) bool  { return string(h[0:4]) == "GIF8" }
