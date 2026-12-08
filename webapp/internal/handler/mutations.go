package handler

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"

	"supplychain-webapp/internal/model"
	"supplychain-webapp/internal/validate"
)

// CreateItem handles POST /api/items.
func (h *APIHandler) CreateItem(c *fiber.Ctx) error {
	actorOrg, err := h.resolveActorOrg(c)
	if err != nil {
		return h.writeError(c, err)
	}
	input, err := h.parseCreateInput(c, actorOrg)
	if err != nil {
		return h.writeError(c, err)
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	res, err := h.service.CreateItem(ctx, input)
	if err != nil {
		return h.writeError(c, err)
	}
	h.logger.Info("item created", "itemId", res.ItemID, "hasFile", input.File != nil, "ipfsCid", res.IPFSCID)
	return c.Status(fiber.StatusCreated).JSON(res)
}

func (h *APIHandler) parseCreateInput(c *fiber.Ctx, actorOrg string) (model.CreateItemInput, error) {
	itemID, err := validate.ItemID(c.FormValue("itemId"))
	if err != nil {
		return model.CreateItemInput{}, err
	}
	name, err := validate.SafeText("name", c.FormValue("name"), 2, 120)
	if err != nil {
		return model.CreateItemInput{}, err
	}
	sku, err := validate.SKU(c.FormValue("sku"))
	if err != nil {
		return model.CreateItemInput{}, err
	}
	qty, err := validate.Quantity(c.FormValue("quantity"))
	if err != nil {
		return model.CreateItemInput{}, err
	}
	unit, err := validate.SafeText("unit", c.FormValue("unit"), 1, 32)
	if err != nil {
		return model.CreateItemInput{}, err
	}
	origin, err := validate.SafeText("origin", c.FormValue("origin"), 2, 120)
	if err != nil {
		return model.CreateItemInput{}, err
	}
	doc, err := h.readOptionalUpload(c, false)
	if err != nil {
		return model.CreateItemInput{}, err
	}
	return model.CreateItemInput{
		ItemID:   itemID,
		Name:     name,
		SKU:      sku,
		Quantity: qty,
		Unit:     unit,
		Origin:   origin,
		ActorOrg: actorOrg,
		File:     doc,
	}, nil
}

// TransferItem handles POST /api/items/:id/transfer.
func (h *APIHandler) TransferItem(c *fiber.Ctx) error {
	actorOrg, err := h.resolveActorOrg(c)
	if err != nil {
		return h.writeError(c, err)
	}
	itemID, err := validate.ItemID(c.Params("id"))
	if err != nil {
		return h.writeError(c, err)
	}
	newOwnerOrg, err := validate.OrgMSP("newOwnerOrg", c.FormValue("newOwnerOrg"))
	if err != nil {
		return h.writeError(c, err)
	}
	newLocation, err := validate.SafeText("newLocation", c.FormValue("newLocation"), 2, 120)
	if err != nil {
		return h.writeError(c, err)
	}
	doc, err := h.readOptionalUpload(c, false)
	if err != nil {
		return h.writeError(c, err)
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	res, err := h.service.TransferItem(ctx, model.TransferItemInput{
		ItemID:      itemID,
		NewOwnerOrg: newOwnerOrg,
		NewLocation: newLocation,
		ActorOrg:    actorOrg,
		File:        doc,
	})
	if err != nil {
		return h.writeError(c, err)
	}
	h.logger.Info("item transferred", "itemId", res.ItemID, "hasFile", doc != nil, "ipfsCid", res.IPFSCID)
	return c.JSON(res)
}

// UpdateStatus handles POST /api/items/:id/status.
func (h *APIHandler) UpdateStatus(c *fiber.Ctx) error {
	actorOrg, err := h.resolveActorOrg(c)
	if err != nil {
		return h.writeError(c, err)
	}
	itemID, err := validate.ItemID(c.Params("id"))
	if err != nil {
		return h.writeError(c, err)
	}
	statusVal, err := validate.Status(c.FormValue("status"), false)
	if err != nil {
		return h.writeError(c, err)
	}
	location := strings.TrimSpace(c.FormValue("location"))
	if location != "" {
		location, err = validate.SafeText("location", location, 2, 120)
		if err != nil {
			return h.writeError(c, err)
		}
	}
	doc, err := h.readOptionalUpload(c, false)
	if err != nil {
		return h.writeError(c, err)
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	res, err := h.service.UpdateStatus(ctx, model.UpdateStatusInput{
		ItemID:   itemID,
		Status:   statusVal,
		Location: location,
		ActorOrg: actorOrg,
		File:     doc,
	})
	if err != nil {
		return h.writeError(c, err)
	}
	h.logger.Info("item status updated", "itemId", res.ItemID, "status", statusVal, "hasFile", doc != nil, "ipfsCid", res.IPFSCID)
	return c.JSON(res)
}

// VerifyItem handles POST /api/items/:id/verify.
func (h *APIHandler) VerifyItem(c *fiber.Ctx) error {
	doc, err := h.readOptionalUpload(c, true)
	if err != nil {
		return h.writeError(c, err)
	}

	ctx, cancel := h.requestContext(c)
	defer cancel()

	res, err := h.service.VerifyDocument(ctx, c.Params("id"), doc)
	if err != nil {
		return h.writeError(c, err)
	}
	return c.JSON(res)
}

func (h *APIHandler) readOptionalUpload(c *fiber.Ctx, required bool) (*model.UploadedDocument, error) {
	fh, err := c.FormFile("file")
	if err != nil {
		if errors.Is(err, fasthttp.ErrMissingFile) {
			if !required {
				return nil, nil
			}
			return nil, &validate.ValidationError{Field: "file", Message: "a verification file is required"}
		}
		return nil, &validate.ValidationError{Field: "file", Message: fmt.Sprintf("invalid file upload: %v", err)}
	}
	if fh.Size > h.cfg.MaxUploadBytes {
		return nil, &validate.ValidationError{
			Field:   "file",
			Message: fmt.Sprintf("file exceeds maximum size of %d bytes", h.cfg.MaxUploadBytes),
		}
	}

	f, err := fh.Open()
	if err != nil {
		return nil, fmt.Errorf("open uploaded file: %w", err)
	}
	defer f.Close()

	// Read 1 extra byte to detect oversized payloads accurately even when Size metadata lies.
	data, err := io.ReadAll(io.LimitReader(f, h.cfg.MaxUploadBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read uploaded file: %w", err)
	}
	return validate.Document(fh.Filename, data, h.cfg.MaxUploadBytes, h.cfg.AllowedUploadExtensions)
}
