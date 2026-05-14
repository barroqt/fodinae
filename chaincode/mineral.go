package main

import (
    "encoding/json"
    "time"
    "github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type MineralContract struct {
    contractapi.Contract
}

type MineralCertificate struct {
    CertificateID   string `json:"certificateID"`
    MineID          string `json:"mineID"`
    MineralType     string `json:"mineralType"`
    WeightKg        int    `json:"weightKg"`
    ClaimedPurity   string `json:"claimedPurity"`
    AuditedPurity   string `json:"auditedPurity"`
    SmelterReceived bool   `json:"smelterReceived"`
    Status          string `json:"status"`
    CreatedBy       string `json:"createdBy"`
    CreatedAt       string `json:"createdAt"`
    UpdatedAt       string `json:"updatedAt"`
}

func (cc *MineralContract) CreateCertificate(ctx contractapi.TransactionContextInterface, certificateID, mineID, mineralType string, weightKg int, claimedPurity string) error {
    creator, err := ctx.GetClientIdentity().GetMSPID()
    if err != nil {
        return err
    }

    now := time.Now().Format(time.RFC3339)
    cert := MineralCertificate{
        CertificateID:   certificateID,
        MineID:          mineID,
        MineralType:     mineralType,
        WeightKg:        weightKg,
        ClaimedPurity:   claimedPurity,
        AuditedPurity:   "",
        SmelterReceived: false,
        Status:          "MINED",
        CreatedBy:       creator,
        CreatedAt:       now,
        UpdatedAt:       now,
    }

    certJSON, err := json.Marshal(cert)
    if err != nil {
        return err
    }
    return ctx.GetStub().PutState(certificateID, certJSON)
}

func main() {
    cc, err := contractapi.NewChaincode(&MineralContract{})
    if err != nil {
        panic(err)
    }
    if err := cc.Start(); err != nil {
        panic(err)
    }
}