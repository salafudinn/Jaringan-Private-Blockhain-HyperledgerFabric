package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"supplychain-webapp/internal/config"
	"supplychain-webapp/internal/ipfs"
	"supplychain-webapp/internal/ledger"
	"supplychain-webapp/internal/service"
	"supplychain-webapp/internal/validate"
)

// APIHandler implements HTTP endpoints for SupplyChain Ledger operations.
type APIHandler struct {
	cfg     config.Config
	service *service.SupplyChainService
	logger  *slog.Logger
}

// NewAPIHandler initializes APIHandler with validated configuration and service layer.
func NewAPIHandler(cfg config.Config, svc *service.SupplyChainService, logger *slog.Logger) *APIHandler {
	return &APIHandler{
		cfg:     cfg,
		service: svc,
		logger:  logger,
	}
}

// Health handles GET /api/health.
func (h *APIHandler) Health(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 5*time.Second)
	defer cancel()

	res := h.service.Health(ctx)
	code := fiber.StatusOK
	if !res.LedgerOK {
		code = fiber.StatusServiceUnavailable
	}
	return c.Status(code).JSON(res)
}

// Meta handles GET /api/meta.
func (h *APIHandler) Meta(c *fiber.Ctx) error {
	return c.JSON(h.service.Meta())
}

// ListItems handles GET /api/items with optional ?status= filtering.
func (h *APIHandler) ListItems(c *fiber.Ctx) error {
	ctx, cancel := h.requestContext(c)
	defer cancel()

	items, err := h.service.ListItems(ctx, c.Query("status"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(items)
}

// GetItem handles GET /api/items/:id.
func (h *APIHandler) GetItem(c *fiber.Ctx) error {
	ctx, cancel := h.requestContext(c)
	defer cancel()

	item, err := h.service.GetItem(ctx, c.Params("id"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(item)
}

// GetItemHistory handles GET /api/items/:id/history.
func (h *APIHandler) GetItemHistory(c *fiber.Ctx) error {
	ctx, cancel := h.requestContext(c)
	defer cancel()

	history, err := h.service.GetItemHistory(ctx, c.Params("id"))
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(history)
}

// GetIPFSObject handles GET /api/ipfs/:cid with strict download safety headers.
func (h *APIHandler) GetIPFSObject(c *fiber.Ctx) error {
	ctx, cancel := h.requestContext(c)
	defer cancel()

	data, sha256Hex, err := h.service.FetchIPFSObject(ctx, c.Params("cid"))
	if err != nil {
		return h.writeError(c, err)
	}
	cid := strings.TrimSpace(c.Params("cid"))
	c.Set("X-Content-SHA256", sha256Hex)
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Content-Security-Policy", "sandbox")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", cid+".bin"))
	c.Set("Content-Type", "application/octet-stream")
	return c.Send(data)
}

func (h *APIHandler) resolveActorOrg(c *fiber.Ctx) (string, error) {
	// Never permit header-based org spoofing when connected to real Fabric cryptographic identities.
	if h.cfg.AppMode == config.ModeFabric {
		return h.cfg.FabricMSPID, nil
	}
	headerOrg := strings.TrimSpace(c.Get("X-Actor-Org"))
	if headerOrg == "" {
		return h.cfg.FabricMSPID, nil
	}
	return validate.OrgMSP("X-Actor-Org", headerOrg)
}

func (h *APIHandler) requestContext(c *fiber.Ctx) (context.Context, context.CancelFunc) {
	timeout := h.cfg.FabricTimeout
	if h.cfg.IPFSTimeout > timeout {
		timeout = h.cfg.IPFSTimeout
	}
	return context.WithTimeout(c.UserContext(), timeout+5*time.Second)
}

func (h *APIHandler) writeError(c *fiber.Ctx, err error) error {
	var valErr *validate.ValidationError
	switch {
	case errors.As(err, &valErr):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": valErr.Error(),
			"code":  "VALIDATION_ERROR",
		})
	case errors.Is(err, ledger.ErrNotFound), errors.Is(err, ipfs.ErrNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "requested resource was not found",
			"code":  "NOT_FOUND",
		})
	case errors.Is(err, ledger.ErrAlreadyExists):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "item with this ID already exists on the ledger",
			"code":  "ALREADY_EXISTS",
		})
	case errors.Is(err, ledger.ErrForbidden):
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": err.Error(),
			"code":  "FORBIDDEN",
		})
	case errors.Is(err, ledger.ErrUnavailable), errors.Is(err, ipfs.ErrUnavailable):
		h.logger.Error("upstream dependency unavailable", "path", c.Path(), "error", err)
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "blockchain or IPFS service is temporarily unavailable",
			"code":  "SERVICE_UNAVAILABLE",
		})
	default:
		h.logger.Error("unexpected API error", "method", c.Method(), "path", c.Path(), "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
			"code":  "INTERNAL_ERROR",
		})
	}
}
