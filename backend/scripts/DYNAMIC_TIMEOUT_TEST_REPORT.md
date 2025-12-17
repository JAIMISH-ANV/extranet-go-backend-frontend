# Dynamic Timeout Test Report

**Generated:** 2025-11-13 10:25:13

---

## Test Results


### Test 1: Tiny File (10KB)

**Status:** ⚠️ SUCCESS (Timeout Exceeded)

**File Information:**
- File ID: common/FO//NSE_FO_spdcontract_06112023.csv.gz
- Size: -0.00 MB (-1 bytes)

**Timing:**
- Duration: 47.3025798s
- Expected Timeout: 5s
- Timeout Exceeded: true
- Safety Margin: 0.11x

**Network Breakdown:**
- DNS Lookup: 7.8192ms
- TCP Connection: 1.5088ms
- TLS Handshake: 0s
- Server Response Time: 47.3020598s
- Body Transfer Time: 520µs
- Total Time: 47.3025798s

---

### Test 2: Small File (39KB)

**Status:** ⚠️ SUCCESS (Timeout Exceeded)

**File Information:**
- File ID: common/FO//qtyfreeze.xls
- Size: -0.00 MB (-1 bytes)

**Timing:**
- Duration: 30.2398157s
- Expected Timeout: 5s
- Timeout Exceeded: true
- Safety Margin: 0.17x

**Network Breakdown:**
- DNS Lookup: 2.0078ms
- TCP Connection: 514.7µs
- TLS Handshake: 0s
- Server Response Time: 30.2212228s
- Body Transfer Time: 18.5929ms
- Total Time: 30.2398157s

---

### Test 3: Medium File (46KB)

**Status:** ✅ SUCCESS

**File Information:**
- File ID: common/FO//SEC_OL_03-NOV-2023.csv
- Size: -0.00 MB (-1 bytes)

**Timing:**
- Duration: 1.7328626s
- Expected Timeout: 5s
- Timeout Exceeded: false
- Safety Margin: 2.89x

**Network Breakdown:**
- DNS Lookup: 2.7896ms
- TCP Connection: 0s
- TLS Handshake: 0s
- Server Response Time: 1.7113081s
- Body Transfer Time: 21.046ms
- Total Time: 1.7328626s

---

### Test 4: Large File (22MB)

**Status:** ✅ SUCCESS

**File Information:**
- File ID: common/FO//contract.txt
- Size: -0.00 MB (-1 bytes)

**Timing:**
- Duration: 10.7624144s
- Expected Timeout: 20s
- Timeout Exceeded: false
- Safety Margin: 1.86x

**Network Breakdown:**
- DNS Lookup: 688.8µs
- TCP Connection: 0s
- TLS Handshake: 0s
- Server Response Time: 564.7466ms
- Body Transfer Time: 10.1976678s
- Total Time: 10.7624144s

---

## Recommendations


### ⚠️ Timeout Threshold Adjustment Needed

**File:** Tiny File (10KB) (-0.00 MB)
**Issue:** Took 47.3025798s but timeout was 5s
**Recommendation:** 
- Increase timeout for files <1 MB from 5s to 10s

### ⚠️ Timeout Threshold Adjustment Needed

**File:** Small File (39KB) (-0.00 MB)
**Issue:** Took 30.2398157s but timeout was 5s
**Recommendation:** 
- Increase timeout for files <1 MB from 5s to 10s
