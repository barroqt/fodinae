package main

import (
    "encoding/json"
    "testing"
)

// Test 1: Verify the struct exists and can be created
func TestMineralCertificateStruct(t *testing.T) {
    cert := MineralCertificate{
        CertificateID: "CERT-001",
        MineID:        "Mine Congo",
        MineralType:   "Tin",
        WeightKg:      5000,
        ClaimedPurity: "72%",
        Status:        "MINED",
        CreatedBy:     "MineCorpMSP",
    }
    if cert.CertificateID != "CERT-001" {
        t.Errorf("expected CERT-001, got %s", cert.CertificateID)
    }
    if cert.WeightKg != 5000 {
        t.Errorf("expected 5000, got %d", cert.WeightKg)
    }
}

// Test 2: Test JSON serialization (core of what Fabric does)
func TestMineralCertificateJSON(t *testing.T) {
    cert := MineralCertificate{
        CertificateID: "CERT-001",
        MineID:        "Mine Congo",
        MineralType:   "Tin",
        WeightKg:      5000,
        ClaimedPurity: "72%",
        Status:        "MINED",
        CreatedBy:     "MineCorpMSP",
    }

    // Convert to JSON (what PutState does)
    jsonData, err := json.Marshal(cert)
    if err != nil {
        t.Fatalf("JSON marshal failed: %v", err)
    }

    // Convert back from JSON (what GetState does)
    var restored MineralCertificate
    err = json.Unmarshal(jsonData, &restored)
    if err != nil {
        t.Fatalf("JSON unmarshal failed: %v", err)
    }

    // Verify round-trip worked
    if restored.CertificateID != cert.CertificateID {
        t.Errorf("CertificateID mismatch: %s vs %s", restored.CertificateID, cert.CertificateID)
    }
    if restored.WeightKg != cert.WeightKg {
        t.Errorf("WeightKg mismatch: %d vs %d", restored.WeightKg, cert.WeightKg)
    }
}