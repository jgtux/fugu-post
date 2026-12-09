package linkedin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"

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
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("linkedin: reading %s for upload: %w", path, err)
	}
	if len(data) == 0 {
		return fmt.Errorf("linkedin: %s is empty, nothing to upload", path)
	}
	// The signed URL authorizes the PUT; the MIME type must match the bytes or
	// LinkedIn answers 400 with an empty body.
	resp, err := c.do(ctx, "imageUpload", http.MethodPut, uploadURL, map[string]string{
		"Content-Type": http.DetectContentType(data),
	}, data)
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

	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return "", nil, fmt.Errorf("linkedin: reading image header of %s: %w", path, err)
	}
	head = head[:n]
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", nil, fmt.Errorf("linkedin: rewinding %s: %w", path, err)
	}

	switch {
	case isSVG(head):
		// Charts on fugu.cafe are SVG; LinkedIn only accepts raster, so the
		// chart is rendered at 2x (a 619pt chart becomes ~1238px wide).
		return convertSVG(path)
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

// convertSVG rasterizes an SVG with the first converter available. rsvg is
// preferred because it renders text; magick is the fallback.
func convertSVG(path string) (string, func(), error) {
	tmp, err := os.CreateTemp("", "fugupost-*.png")
	if err != nil {
		return "", nil, fmt.Errorf("linkedin: creating temp png: %w", err)
	}
	out := tmp.Name()
	tmp.Close()

	var cmd *exec.Cmd
	if bin, err := exec.LookPath("rsvg-convert"); err == nil {
		cmd = exec.Command(bin, "-z", "2", "-o", out, path)
	} else if bin, err := exec.LookPath("magick"); err == nil {
		cmd = exec.Command(bin, "-density", "144", "-background", "none", path, out)
	} else {
		os.Remove(out)
		return "", nil, errors.New("linkedin: svg needs rsvg-convert or magick installed")
	}
	if msg, err := cmd.CombinedOutput(); err != nil {
		os.Remove(out)
		return "", nil, fmt.Errorf("linkedin: rasterizing svg: %w: %s", err, strings.TrimSpace(string(msg)))
	}
	return out, func() { os.Remove(out) }, nil
}

func isSVG(h []byte) bool {
	return strings.Contains(strings.ToLower(string(h)), "<svg")
}

func isWebp(h []byte) bool {
	return len(h) >= 12 && string(h[0:4]) == "RIFF" && string(h[8:12]) == "WEBP"
}
func isJPEG(h []byte) bool {
	return len(h) >= 3 && h[0] == 0xFF && h[1] == 0xD8 && h[2] == 0xFF
}
func isPNG(h []byte) bool {
	return len(h) >= 4 && h[0] == 0x89 && h[1] == 0x50 && h[2] == 0x4E && h[3] == 0x47
}
func isGIF(h []byte) bool { return len(h) >= 4 && string(h[0:4]) == "GIF8" }
