package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"supplychain-webapp/internal/config"
)

func TestResolveActorOrgAntiSpoofing(t *testing.T) {
	app := fiber.New()

	fabricHandler := &APIHandler{
		cfg: config.Config{
			AppMode:     config.ModeFabric,
			FabricMSPID: "Org1MSP",
		},
	}
	mockHandler := &APIHandler{
		cfg: config.Config{
			AppMode:     config.ModeMock,
			FabricMSPID: "Org1MSP",
		},
	}

	app.Get("/fabric", func(c *fiber.Ctx) error {
		org, err := fabricHandler.resolveActorOrg(c)
		if err != nil {
			return c.Status(400).SendString(err.Error())
		}
		return c.SendString(org)
	})
	app.Get("/mock", func(c *fiber.Ctx) error {
		org, err := mockHandler.resolveActorOrg(c)
		if err != nil {
			return c.Status(400).SendString(err.Error())
		}
		return c.SendString(org)
	})

	// In fabric mode, X-Actor-Org header must NEVER override FabricMSPID.
	reqFabric := httptest.NewRequest(http.MethodGet, "/fabric", nil)
	reqFabric.Header.Set("X-Actor-Org", "Org3MSP")
	respFabric, err := app.Test(reqFabric)
	if err != nil {
		t.Fatalf("app.Test fabric: %v", err)
	}
	buf := make([]byte, 32)
	n, _ := respFabric.Body.Read(buf)
	if string(buf[:n]) != "Org1MSP" {
		t.Fatalf("fabric mode allowed org spoofing: got %q; want Org1MSP", string(buf[:n]))
	}

	// In mock mode, valid X-Actor-Org switches simulated actor.
	reqMock := httptest.NewRequest(http.MethodGet, "/mock", nil)
	reqMock.Header.Set("X-Actor-Org", "Org2MSP")
	respMock, err := app.Test(reqMock)
	if err != nil {
		t.Fatalf("app.Test mock: %v", err)
	}
	n, _ = respMock.Body.Read(buf)
	if string(buf[:n]) != "Org2MSP" {
		t.Fatalf("mock mode did not switch actor: got %q; want Org2MSP", string(buf[:n]))
	}
}
