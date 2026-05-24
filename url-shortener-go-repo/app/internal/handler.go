package shortener

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
)

type Handler struct {
	store         Store
	publicBaseURL string
	defaultTTL    int
}

func NewHandler() (*Handler, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store, err := NewDynamoStore(ctx)
	if err != nil {
		return nil, err
	}

	baseURL := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "https://example.com"
	}

	defaultTTL := 30
	if v := os.Getenv("DEFAULT_TTL_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			defaultTTL = n
		}
	}

	return &Handler{
		store:         store,
		publicBaseURL: baseURL,
		defaultTTL:    defaultTTL,
	}, nil
}

func (h *Handler) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	method := req.RequestContext.HTTP.Method
	path := req.RawPath

	if path == "/health" && method == http.MethodGet {
		return jsonResponse(http.StatusOK, map[string]string{"status": "ok"})
	}

	switch {
	case method == http.MethodGet && path == "/links":
		return h.listLinks(ctx, req)
	case method == http.MethodPost && path == "/links":
		return h.createLink(ctx, req)
	case method == http.MethodDelete && strings.HasPrefix(path, "/links/"):
		code := strings.TrimPrefix(path, "/links/")
		return h.deleteLink(ctx, req, code)
	case method == http.MethodGet:
		return h.redirect(ctx, strings.TrimPrefix(path, "/"))
	default:
		return jsonResponse(http.StatusNotFound, map[string]string{"message": "not found"})
	}
}

func (h *Handler) redirect(ctx context.Context, code string) (events.APIGatewayV2HTTPResponse, error) {
	if code == "" || strings.Contains(code, "/") {
		return jsonResponse(http.StatusNotFound, map[string]string{"message": "not found"})
	}

	item, err := h.store.GetByCode(ctx, code)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return jsonResponse(http.StatusNotFound, map[string]string{"message": "not found"})
		}
		return jsonResponse(http.StatusInternalServerError, map[string]string{"message": "failed to fetch link"})
	}

	if item.Status != "" && item.Status != "active" {
		return jsonResponse(http.StatusGone, map[string]string{"message": "link is inactive"})
	}

	if item.ExpiresAt > 0 && time.Now().UTC().Unix() > item.ExpiresAt {
		return jsonResponse(http.StatusGone, map[string]string{"message": "link expired"})
	}

	_ = h.store.IncrementClickCount(ctx, code)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusFound,
		Headers: map[string]string{
			"Location":      item.TargetURL,
			"Cache-Control": "no-store",
		},
	}, nil
}

func (h *Handler) createLink(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	ownerSub, ok := jwtClaim(req, "sub")
	if !ok || ownerSub == "" {
		return jsonResponse(http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
	}

	var body CreateLinkRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return jsonResponse(http.StatusBadRequest, map[string]string{"message": "invalid JSON"})
	}

	if err := ValidateURL(body.URL); err != nil {
		return jsonResponse(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	ttlDays := body.ExpiresDays
	if ttlDays <= 0 {
		ttlDays = h.defaultTTL
	}

	var code string
	for i := 0; i < 5; i++ {
		c, err := GenerateCode(7)
		if err != nil {
			return jsonResponse(http.StatusInternalServerError, map[string]string{"message": "failed to generate code"})
		}
		code = c

		item := LinkItem{
			Code:       code,
			TargetURL:  body.URL,
			OwnerSub:   ownerSub,
			CreatedAt:  time.Now().UTC(),
			ExpiresAt:  time.Now().AddDate(0, 0, ttlDays).Unix(),
			Status:     "active",
			ClickCount: 0,
		}

		if err := h.store.Put(ctx, item); err != nil {
			// retry on conditional collision
			continue
		}

		resp := CreateLinkResponse{
			Code:      code,
			ShortURL:  strings.TrimRight(h.publicBaseURL, "/") + "/" + code,
			TargetURL: body.URL,
		}
		return jsonResponse(http.StatusCreated, resp)
	}

	return jsonResponse(http.StatusInternalServerError, map[string]string{"message": "could not allocate unique code"})
}

func (h *Handler) listLinks(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	ownerSub, ok := jwtClaim(req, "sub")
	if !ok || ownerSub == "" {
		return jsonResponse(http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
	}

	items, err := h.store.ListByOwner(ctx, ownerSub)
	if err != nil {
		return jsonResponse(http.StatusInternalServerError, map[string]string{"message": "failed to list links"})
	}

	return jsonResponse(http.StatusOK, ListLinkResponse{Items: items})
}

func (h *Handler) deleteLink(ctx context.Context, req events.APIGatewayV2HTTPRequest, code string) (events.APIGatewayV2HTTPResponse, error) {
	ownerSub, ok := jwtClaim(req, "sub")
	if !ok || ownerSub == "" {
		return jsonResponse(http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
	}

	item, err := h.store.GetByCode(ctx, code)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return jsonResponse(http.StatusNotFound, map[string]string{"message": "not found"})
		}
		return jsonResponse(http.StatusInternalServerError, map[string]string{"message": "failed to fetch link"})
	}

	if item.OwnerSub != ownerSub {
		return jsonResponse(http.StatusForbidden, map[string]string{"message": "forbidden"})
	}

	if err := h.store.Delete(ctx, code); err != nil {
		return jsonResponse(http.StatusInternalServerError, map[string]string{"message": "failed to delete link"})
	}

	return jsonResponse(http.StatusNoContent, nil)
}

func jwtClaim(req events.APIGatewayV2HTTPRequest, key string) (string, bool) {
	if req.RequestContext.Authorizer.JWT == nil {
		return "", false
	}
	v, ok := req.RequestContext.Authorizer.JWT.Claims[key]
	return v, ok
}

func jsonResponse(status int, body any) (events.APIGatewayV2HTTPResponse, error) {
	if body == nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: status}, nil
	}

	b, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusInternalServerError}, fmt.Errorf("marshal response: %w", err)
	}

	headers := map[string]string{
		"Content-Type": "application/json",
	}
	if status == http.StatusNoContent {
		return events.APIGatewayV2HTTPResponse{StatusCode: status, Headers: headers}, nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Headers:    headers,
		Body:       string(b),
	}, nil
}
