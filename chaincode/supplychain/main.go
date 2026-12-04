package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

type SupplyChainContract struct {
	contractapi.Contract
}

type SupplyItem struct {
	DocType         string `json:"docType"`
	ItemID          string `json:"itemId"`
	Name            string `json:"name"`
	SKU             string `json:"sku"`
	Quantity        int    `json:"quantity"`
	Unit            string `json:"unit"`
	Origin          string `json:"origin"`
	CurrentLocation string `json:"currentLocation"`
	OwnerOrg        string `json:"ownerOrg"`
	Status          string `json:"status"`
	IPFSCID         string `json:"ipfsCid"`
	DocHash         string `json:"docHash"`
	UpdatedBy       string `json:"updatedBy"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

type HistoryRecord struct {
	TxID      string      `json:"txId"`
	Timestamp string      `json:"timestamp"`
	IsDelete  bool        `json:"isDelete"`
	Value     *SupplyItem `json:"value,omitempty"`
}

func getTxTime(ctx contractapi.TransactionContextInterface) (string, error) {
	ts, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return "", err
	}
	return time.Unix(ts.Seconds, int64(ts.Nanos)).UTC().Format(time.RFC3339), nil
}

func (s *SupplyChainContract) ItemExists(ctx contractapi.TransactionContextInterface, itemID string) (bool, error) {
	data, err := ctx.GetStub().GetState(itemID)
	if err != nil {
		return false, fmt.Errorf("failed to read state: %v", err)
	}
	return data != nil, nil
}

func (s *SupplyChainContract) CreateItem(ctx contractapi.TransactionContextInterface, itemID, name, sku string, quantity int, unit, origin, ipfsCid, docHash string) error {
	exists, err := s.ItemExists(ctx, itemID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("item %s already exists", itemID)
	}
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return err
	}
	now, err := getTxTime(ctx)
	if err != nil {
		return err
	}
	item := SupplyItem{
		DocType:         "item",
		ItemID:          itemID,
		Name:            name,
		SKU:             sku,
		Quantity:        quantity,
		Unit:            unit,
		Origin:          origin,
		CurrentLocation: origin,
		OwnerOrg:        mspID,
		Status:          "CREATED",
		IPFSCID:         ipfsCid,
		DocHash:         docHash,
		UpdatedBy:       mspID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	b, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(itemID, b)
}

func (s *SupplyChainContract) ReadItem(ctx contractapi.TransactionContextInterface, itemID string) (*SupplyItem, error) {
	b, err := ctx.GetStub().GetState(itemID)
	if err != nil {
		return nil, fmt.Errorf("failed to read item %s: %v", itemID, err)
	}
	if b == nil {
		return nil, fmt.Errorf("item %s does not exist", itemID)
	}
	var item SupplyItem
	if err := json.Unmarshal(b, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *SupplyChainContract) TransferItem(ctx contractapi.TransactionContextInterface, itemID, newOwnerOrg, newLocation, ipfsCid, docHash string) error {
	item, err := s.ReadItem(ctx, itemID)
	if err != nil {
		return err
	}
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return err
	}
	now, err := getTxTime(ctx)
	if err != nil {
		return err
	}
	item.OwnerOrg = newOwnerOrg
	item.CurrentLocation = newLocation
	item.Status = "IN_TRANSIT"
	if ipfsCid != "" {
		item.IPFSCID = ipfsCid
	}
	if docHash != "" {
		item.DocHash = docHash
	}
	item.UpdatedBy = mspID
	item.UpdatedAt = now
	b, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(itemID, b)
}

func (s *SupplyChainContract) UpdateStatus(ctx contractapi.TransactionContextInterface, itemID, status, location, ipfsCid, docHash string) error {
	item, err := s.ReadItem(ctx, itemID)
	if err != nil {
		return err
	}
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return err
	}
	now, err := getTxTime(ctx)
	if err != nil {
		return err
	}
	item.Status = status
	if location != "" {
		item.CurrentLocation = location
	}
	if ipfsCid != "" {
		item.IPFSCID = ipfsCid
	}
	if docHash != "" {
		item.DocHash = docHash
	}
	item.UpdatedBy = mspID
	item.UpdatedAt = now
	b, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(itemID, b)
}

func (s *SupplyChainContract) querySelector(ctx contractapi.TransactionContextInterface, query string) ([]*SupplyItem, error) {
	iter, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, err
	}
	defer iter.Close()
	items := []*SupplyItem{}
	for iter.HasNext() {
		res, err := iter.Next()
		if err != nil {
			return nil, err
		}
		var item SupplyItem
		if err := json.Unmarshal(res.Value, &item); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, nil
}

func (s *SupplyChainContract) GetAllItems(ctx contractapi.TransactionContextInterface) ([]*SupplyItem, error) {
	return s.querySelector(ctx, `{"selector":{"docType":"item"}}`)
}

func (s *SupplyChainContract) QueryByStatus(ctx contractapi.TransactionContextInterface, status string) ([]*SupplyItem, error) {
	q := fmt.Sprintf(`{"selector":{"docType":"item","status":"%s"}}`, status)
	return s.querySelector(ctx, q)
}

func (s *SupplyChainContract) GetItemHistory(ctx contractapi.TransactionContextInterface, itemID string) ([]*HistoryRecord, error) {
	iter, err := ctx.GetStub().GetHistoryForKey(itemID)
	if err != nil {
		return nil, err
	}
	defer iter.Close()
	history := []*HistoryRecord{}
	for iter.HasNext() {
		resp, err := iter.Next()
		if err != nil {
			return nil, err
		}
		rec := &HistoryRecord{
			TxID:      resp.TxId,
			Timestamp: time.Unix(resp.Timestamp.Seconds, int64(resp.Timestamp.Nanos)).UTC().Format(time.RFC3339),
			IsDelete:  resp.IsDelete,
		}
		if !resp.IsDelete && len(resp.Value) > 0 {
			var item SupplyItem
			if err := json.Unmarshal(resp.Value, &item); err == nil {
				rec.Value = &item
			}
		}
		history = append(history, rec)
	}
	return history, nil
}

func main() {
	cc, err := contractapi.NewChaincode(&SupplyChainContract{})
	if err != nil {
		panic(fmt.Sprintf("error creating supplychain chaincode: %v", err))
	}
	server := &shim.ChaincodeServer{
		CCID:     os.Getenv("CHAINCODE_ID"),
		Address:  os.Getenv("CHAINCODE_SERVER_ADDRESS"),
		CC:       cc,
		TLSProps: shim.TLSProperties{Disabled: true},
	}
	if err := server.Start(); err != nil {
		panic(fmt.Sprintf("error starting chaincode server: %v", err))
	}
}

