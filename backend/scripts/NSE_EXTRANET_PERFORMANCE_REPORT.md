# NSE Extranet API In-Depth Performance Test Report

**Generated:** 2025-11-10 17:33:17

**Total Requests:** 40
**Success Rate:** 85.0%

## 🔬 Performance Patterns Detected

### Slow Requests (>500ms)

- **Occurrences:** 1
- **Avg Duration:** 10.6796268s
- **Min Duration:** 10.6796268s
- **Max Duration:** 10.6796268s

**Affected Paths:**

- CMFeedback (10.6796268s)

### Very Slow Requests (>1s)

- **Occurrences:** 1
- **Avg Duration:** 10.6796268s
- **Min Duration:** 10.6796268s
- **Max Duration:** 10.6796268s

**Affected Paths:**

- CMFeedback (10.6796268s)

### Large Responses (>500KB)

- **Occurrences:** 1
- **Avg Duration:** 288.4669ms
- **Min Duration:** 288.4669ms
- **Max Duration:** 288.4669ms

**Affected Paths:**

- FO (0.72MB, 288.4669ms)

### High Item Count (>5000)

- **Occurrences:** 1
- **Avg Duration:** 288.4669ms
- **Min Duration:** 288.4669ms
- **Max Duration:** 288.4669ms

**Affected Paths:**

- FO (6541 items, 288.4669ms)

## 📈 Performance Metrics

### Request Summary

| Metric | Value |
|--------|-------|
| Total Requests | 40 |
| Successful | 34 (85.0%) |
| Failed | 6 (15.0%) |

### Response Time Percentiles

| Percentile | Duration |
|------------|----------|
| Min | 78.2491ms |
| p50 | 152.0675ms |
| p95 | 369.1896ms |
| p99 | 10.6796268s |
| Max | 10.6796268s |

## 📥 Download Performance Results

### Download Summary

| Metric | Value |
|--------|-------|
| Total Downloads | 14 |
| Successful | 0 (0.0%) |
| Failed | 14 |
| Total Data Downloaded | 0 B |

### Download Details

| File Name | Extension | Size | Duration | Speed (MB/s) | Status |
|-----------|-----------|------|----------|--------------|--------|
| SEC_OL_03-NOV-2023.csv | .csv | 0 B | 110.6212ms | - | ❌ HTTP 401 |
| NSE_FO_spdcontract_06112023.csv.gz | .gz | 0 B | 139.736ms | - | ❌ HTTP 401 |
| NSE_FO_contract_20112023.csv.gz | .gz | 0 B | 193.4221ms | - | ❌ HTTP 401 |
| MF_OL_06-NOV-2023.csv | .csv | 0 B | 130.1925ms | - | ❌ HTTP 401 |
| NSE_CM_security_06112023.csv.gz | .gz | 0 B | 129.4958ms | - | ❌ HTTP 401 |
| Applicable_Contract_FO_06112023.csv | .csv | 0 B | 139.6892ms | - | ❌ HTTP 401 |
| qtyfreeze.xls | .xls | 0 B | 136.398ms | - | ❌ HTTP 401 |
| fo_cnt_mstr_06112023.trg | .trg | 0 B | 145.4316ms | - | ❌ HTTP 401 |
| cm_index_token_mstr.txt | .txt | 0 B | 136.884ms | - | ❌ HTTP 401 |
| fo_cnt_mstr_08122023.trg | .trg | 0 B | 134.0101ms | - | ❌ HTTP 401 |
| contract.txt | .txt | 0 B | 393.9292ms | - | ❌ HTTP 401 |
| SEC_HAIRCUT_10032025.DAT | .dat | 0 B | 132.2469ms | - | ❌ HTTP 401 |
| test_ftp.tmp | .tmp | 0 B | 140.7929ms | - | ❌ HTTP 401 |
| General_Guidelines_Trading.pdf | .pdf | 0 B | 161.7781ms | - | ❌ HTTP 401 |

## 📄 File Type Analysis

### File Type Distribution

| Extension | Count | Total Size | Avg Size |
|-----------|-------|------------|----------|
| .csv | 7317 | 0 B | 0 B |
| .gz | 1525 | 0 B | 0 B |
| .trg | 936 | 0 B | 0 B |
| .txt | 470 | 0 B | 0 B |
| .xlsx | 441 | 0 B | 0 B |
| .gz_10sep25 | 4 | 0 B | 0 B |
| .dat | 4 | 0 B | 0 B |
| .pem | 3 | 0 B | 0 B |
| .zip | 3 | 0 B | 0 B |
| .pdf | 1 | 0 B | 0 B |
| .xls | 1 | 0 B | 0 B |
| .no_extension | 1 | 0 B | 0 B |
| .exe | 1 | 0 B | 0 B |
| .out | 1 | 0 B | 0 B |
| .tmp | 1 | 0 B | 0 B |
| **TOTAL** | **10709** | **0 B** | - |

### Sample Files by Type

#### .csv files (7317 total)

- `SEC_OL_03-NOV-2023.csv` (0 B) - 
- `MF_OL_06-NOV-2023.csv` (0 B) - 
- `Applicable_Contract_FO_06112023.csv` (0 B) - 
- `SEC_OL_06-NOV-2023.csv` (0 B) - 
- `APPSEC_COLLVAL_07112023.csv` (0 B) - 
- `CB_OL_06-NOV-2023.csv` (0 B) - 
- `CB_Haircut_06112023.CSV` (0 B) - 
- `CB_OL_03-NOV-2023.csv` (0 B) - 
- `MF_OL_03-NOV-2023.csv` (0 B) - 
- `CB_Bhavcopy06112023.CSV` (0 B) - 
- ... and 7307 more

#### .gz files (1525 total)

- `NSE_FO_spdcontract_06112023.csv.gz` (0 B) - 
- `NSE_FO_contract_20112023.csv.gz` (0 B) - 
- `NSE_CM_security_06112023.csv.gz` (0 B) - 
- `NSE_FO_contract_31102023.csv.gz` (0 B) - 
- `NSE_FO_spdcontract_31102023.csv.gz` (0 B) - 
- `NSE_FO_spdcontract_01112023.csv.gz` (0 B) - 
- `NSE_FO_contract_01112023.csv.gz` (0 B) - 
- `NSE_FO_contract_06112023.csv.gz` (0 B) - 
- `NSE_FO_spdcontract_02012024.csv.gz` (0 B) - 
- `NSE_CM_security_07112023.csv.gz` (0 B) - 
- ... and 1515 more

#### .trg files (936 total)

- `fo_cnt_mstr_06112023.trg` (0 B) - 
- `fo_cnt_mstr_08122023.trg` (0 B) - 
- `fo_token_location_file_04122023.trg` (0 B) - 
- `fo_contract_stream_info_04122023.trg` (0 B) - 
- `fo_cnt_mstr_04122023.trg` (0 B) - 
- `fo_cnt_mstr_05122023.trg` (0 B) - 
- `fo_contract_stream_info_05122023.trg` (0 B) - 
- `fo_cnt_mstr_06122023.trg` (0 B) - 
- `fo_contract_stream_info_06122023.trg` (0 B) - 
- `fo_cnt_mstr_07122023.trg` (0 B) - 
- ... and 926 more

#### .txt files (470 total)

- `cm_index_token_mstr.txt` (0 B) - 
- `contract.txt` (0 B) - 
- `AUBA23235.txt` (0 B) - auction/
- `AUBA23242.txt` (0 B) - auction/
- `AUBA23244.txt` (0 B) - auction/
- `AUBA23218.txt` (0 B) - auction/
- `AUBA24008.txt` (0 B) - auction/
- `AUBA24013.txt` (0 B) - auction/
- `AUBA23221.txt` (0 B) - auction/
- `AUBA23239.txt` (0 B) - auction/
- ... and 460 more

#### .xlsx files (441 total)

- `Grouping_of_Listed_Entities_29082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_20082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_21082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_23082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_22082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_24082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_26082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_30082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_27082024.xlsx` (0 B) - 
- `Grouping_of_Listed_Entities_28082024.xlsx` (0 B) - 
- ... and 431 more

#### .gz_10sep25 files (4 total)

- `contract.gz_10sep25` (0 B) - 
- `spd_contract.gz_10sep25` (0 B) - 
- `fo_participant.gz_10sep25` (0 B) - 
- `security.gz_10sep25` (0 B) - 

#### .dat files (4 total)

- `SEC_HAIRCUT_10032025.DAT` (0 B) - 
- `SEC_HAIRCUT_20032025.DAT` (0 B) - 
- `SEC_HAIRCUT_20032025 - Copy.DAT` (0 B) - 
- `AUT06122023_01.DAT` (0 B) - auction/

#### .pem files (3 total)

- `gr_cafo_cert3.pem` (0 B) - Encryption_CA_Certificate/
- `gr_cafo_cert5.pem` (0 B) - Encryption_CA_Certificate/2024_Certificate/
- `gr_cafo_cert6.pem` (0 B) - Encryption_CA_Certificate/2025_Certificate/

#### .zip files (3 total)

- `nupr201123.zip` (0 B) - 
- `fo03052024.zip` (0 B) - 
- `nupr030524.zip` (0 B) - 

#### .pdf files (1 total)

- `General_Guidelines_Trading.pdf` (0 B) - 

## 🗂️ Directory Structure

### FO

- **Folders:** 138
- **Files:** 6403

**Subfolders:**

- `04Dec2023/` - 0 subfolders, 0 files
- `BasePrice/` - 0 subfolders, 0 files
- `Baseprice/` - 0 subfolders, 0 files
- `Bhavcopy/` - 0 subfolders, 0 files
- `C2N/` - 0 subfolders, 0 files
- `C2N_10Oct2023/` - 0 subfolders, 0 files
- `C2N_16052022/` - 0 subfolders, 0 files
- `Colo_F&O_Setup/` - 0 subfolders, 0 files
- `Commodity_Mock_01Sep18/` - 0 subfolders, 0 files
- `Commodity_Mock_22Sep18/` - 0 subfolders, 0 files
- `Contracts/` - 0 subfolders, 0 files
- `Deliverysettlement/` - 0 subfolders, 0 files
- `Encryption_CA_Certificate/` - 2 subfolders, 3 files
  - `2024_Certificate/` - 1 files
  - `2025_Certificate/` - 1 files
- `FAOdocuments/` - 0 subfolders, 0 files
- `FPI/` - 0 subfolders, 0 files
- `HelpDesk/` - 0 subfolders, 0 files
- `Installation_Procedure/` - 0 subfolders, 0 files
- `IntegratedTAP/` - 3 subfolders, 0 files
  - `FIX/` - 0 files
  - `Linux/` - 0 files
  - `Windows/` - 0 files
- `Limit Files/` - 0 subfolders, 0 files
- `Limit_File_Sebi_Backup_01Sep2016/` - 0 subfolders, 0 files
- `LinuxUDPSRVR/` - 0 subfolders, 0 files
- `MOCK_13JULY2019/` - 0 subfolders, 0 files
- `MOCK_27072019/` - 0 subfolders, 0 files
- `MOCK_28JULY2019/` - 0 subfolders, 0 files
- `MarketReports/` - 0 subfolders, 0 files
- `Marketreports/` - 0 subfolders, 0 files
- `NA_Analysis_tool/` - 0 subfolders, 0 files
- `NEATPlus/` - 0 subfolders, 0 files
- `NEATPlus601/` - 0 subfolders, 0 files
- `NEATPlus602/` - 0 subfolders, 0 files
- `NEATPlus709/` - 0 subfolders, 0 files
- `NEATPlus713/` - 0 subfolders, 0 files
- `NEATPlus719/` - 0 subfolders, 0 files
- `NEATPlus720/` - 0 subfolders, 0 files
- `NEATPlus721/` - 0 subfolders, 0 files
- `NEATPlus722/` - 0 subfolders, 0 files
- `NEATPlus723/` - 0 subfolders, 0 files
- `NEATPlus724/` - 0 subfolders, 0 files
- `NEATPlus725/` - 0 subfolders, 0 files
- `NEATPlus726/` - 0 subfolders, 0 files
- `NEATPlus727/` - 0 subfolders, 0 files
- `NEATPlus728/` - 0 subfolders, 0 files
- `NEATPlus729/` - 0 subfolders, 0 files
- `NEATPlus730/` - 0 subfolders, 0 files
- `NEATPlus732/` - 0 subfolders, 0 files
- `NEATPlus736/` - 0 subfolders, 0 files
- `NEATPlus737/` - 0 subfolders, 0 files
- `NEATPlus738/` - 0 subfolders, 0 files
- `NEATPlus739/` - 0 subfolders, 0 files
- `NEATPlus740/` - 0 subfolders, 0 files
- `NEATPlus741/` - 0 subfolders, 0 files
- `NEATPlus742/` - 0 subfolders, 0 files
- `NEATPlus743/` - 0 subfolders, 0 files
- `NEATPlus744/` - 0 subfolders, 0 files
- `NEATPlus745/` - 0 subfolders, 0 files
- `NEATPlus746/` - 0 subfolders, 0 files
- `NEATPlus747/` - 0 subfolders, 0 files
- `NEATPlus748/` - 0 subfolders, 0 files
- `NEATPlus749/` - 0 subfolders, 0 files
- `NEATPlus750/` - 0 subfolders, 0 files
- `NEATPlus751/` - 0 subfolders, 0 files
- `NEATPlus752/` - 0 subfolders, 0 files
- `NEATPlus753/` - 0 subfolders, 0 files
- `NEATPlus754/` - 0 subfolders, 0 files
- `NEATPlus755/` - 0 subfolders, 0 files
- `NEATPlus756/` - 0 subfolders, 0 files
- `NEATPlus758/` - 0 subfolders, 0 files
- `NEATPlus759/` - 0 subfolders, 0 files
- `NEATPlus760/` - 0 subfolders, 0 files
- `NEATPlus761/` - 0 subfolders, 0 files
- `NEATPlus762/` - 0 subfolders, 0 files
- `NEATPlus763/` - 0 subfolders, 0 files
- `NEATPlus764/` - 0 subfolders, 0 files
- `NEATPlus765/` - 0 subfolders, 0 files
- `NEATPlus766/` - 0 subfolders, 0 files
- `NEATPlus767/` - 0 subfolders, 0 files
- `NEATPlus768/` - 0 subfolders, 0 files
- `NEATPlus769/` - 0 subfolders, 0 files
- `NEATPlus770/` - 0 subfolders, 0 files
- `NEATPlus771/` - 0 subfolders, 0 files
- `NEATPlus772/` - 0 subfolders, 0 files
- `NEATPlus773/` - 0 subfolders, 0 files
- `NEATPlus774/` - 0 subfolders, 0 files
- `NEATPlus775/` - 0 subfolders, 0 files
- `NEATPlus776/` - 0 subfolders, 0 files
- `NEATPlus777/` - 0 subfolders, 0 files
- `NEATPlus778/` - 0 subfolders, 0 files
- `NEATPlus779/` - 0 subfolders, 0 files
- `NEATPlus780/` - 0 subfolders, 0 files
- `NEATPlus781/` - 0 subfolders, 0 files
- `NEATPlus782/` - 0 subfolders, 0 files
- `NEATPlus783/` - 0 subfolders, 0 files
- `NEATPlus784/` - 0 subfolders, 0 files
- `NEATPlus785/` - 0 subfolders, 0 files
- `NEATPro107/` - 0 subfolders, 0 files
- `NEATplus731/` - 0 subfolders, 0 files
- `NEATplus733/` - 0 subfolders, 0 files
- `NEATplus734/` - 0 subfolders, 0 files
- `NEATplus735/` - 0 subfolders, 0 files
- `NOW/` - 0 subfolders, 0 files
- `NeatAdapter/` - 0 subfolders, 0 files
- `New folder/` - 0 subfolders, 0 files
- `New folder (2)/` - 0 subfolders, 0 files
- `Now/` - 0 subfolders, 0 files
- `Parameter/` - 0 subfolders, 0 files
- `SOLACE_API/` - 0 subfolders, 0 files
- `Simulated_Environment/` - 0 subfolders, 0 files
- `Software/` - 0 subfolders, 0 files
- `Surveillance/` - 0 subfolders, 0 files
- `TAP Analysis/` - 0 subfolders, 0 files
- `TAP Analysis_Old/` - 2 subfolders, 0 files
  - `Linux/` - 0 files
  - `Windows/` - 0 files
- `TAPforFIX5.0.5/` - 0 subfolders, 0 files
- `TBT_Linux/` - 0 subfolders, 0 files
- `TBT_Windows/` - 0 subfolders, 0 files
- `Test_Environment/` - 0 subfolders, 0 files
- `Trimmed NNF TAP/` - 0 subfolders, 0 files
- `UDP4/` - 0 subfolders, 0 files
- `UDP402/` - 0 subfolders, 0 files
- `Ver924/` - 0 subfolders, 0 files
- `Ver925/` - 0 subfolders, 0 files
- `Ver933/` - 0 subfolders, 0 files
- `Ver936/` - 0 subfolders, 0 files
- `Ver940/` - 0 subfolders, 0 files
- `Ver941/` - 0 subfolders, 0 files
- `Ver942/` - 0 subfolders, 0 files
- `Ver943/` - 0 subfolders, 0 files
- `Ver944/` - 0 subfolders, 0 files
- `Ver945/` - 0 subfolders, 0 files
- `Volatility/` - 0 subfolders, 0 files
- `WindowsDll/` - 0 subfolders, 0 files
- `mock/` - 0 subfolders, 0 files
- `neatplus782/` - 0 subfolders, 0 files
- `tbt_masters/` - 0 subfolders, 0 files
- `ver946/` - 0 subfolders, 0 files
- `ver947/` - 0 subfolders, 0 files
- `ver948/` - 0 subfolders, 0 files
- `ver949/` - 0 subfolders, 0 files
- `volatility/` - 0 subfolders, 0 files

**Sample Files in Root** (showing 10 of 6403):

- `SEC_OL_03-NOV-2023.csv` (0 B)
- `NSE_FO_spdcontract_06112023.csv.gz` (0 B)
- `NSE_FO_contract_20112023.csv.gz` (0 B)
- `MF_OL_06-NOV-2023.csv` (0 B)
- `NSE_CM_security_06112023.csv.gz` (0 B)
- `Applicable_Contract_FO_06112023.csv` (0 B)
- `NSE_FO_contract_31102023.csv.gz` (0 B)
- `NSE_FO_spdcontract_31102023.csv.gz` (0 B)
- `qtyfreeze.xls` (0 B)
- `NSE_FO_spdcontract_01112023.csv.gz` (0 B)

### CM

- **Folders:** 191
- **Files:** 2921

**Subfolders:**

- `BSE/` - 0 subfolders, 0 files
- `C2N/` - 0 subfolders, 0 files
- `C2NProxy/` - 0 subfolders, 0 files
- `C2N_16052022/` - 0 subfolders, 0 files
- `C2N_29042022/` - 0 subfolders, 0 files
- `CTCL/` - 0 subfolders, 0 files
- `Circulars/` - 0 subfolders, 0 files
- `Colo_F&O_Setup/` - 0 subfolders, 0 files
- `Cpcode/` - 0 subfolders, 0 files
- `Encryption_CA_Certificate/` - 0 subfolders, 0 files
- `FPI/` - 0 subfolders, 0 files
- `FTPHelp/` - 0 subfolders, 0 files
- `Feedback/` - 0 subfolders, 0 files
- `Grouping/` - 0 subfolders, 424 files
- `HelpDesk/` - 0 subfolders, 0 files
- `ICCL/` - 0 subfolders, 0 files
- `INVG_details/` - 0 subfolders, 0 files
- `IPO/` - 0 subfolders, 0 files
- `IPO-OFS/` - 0 subfolders, 0 files
- `IRRA/` - 0 subfolders, 0 files
- `Index_ff/` - 0 subfolders, 0 files
- `Installation_Procedure/` - 0 subfolders, 0 files
- `IntegratedTAP/` - 0 subfolders, 0 files
- `LinuxUDPSRVR/` - 0 subfolders, 0 files
- `MCCIL/` - 0 subfolders, 0 files
- `MFSS/` - 0 subfolders, 0 files
- `MFSS_EXE/` - 0 subfolders, 0 files
- `MOCK_07032020/` - 0 subfolders, 0 files
- `MOCK_08062019/` - 0 subfolders, 0 files
- `MOCK_13072019/` - 0 subfolders, 0 files
- `MOCK_15062019/` - 0 subfolders, 0 files
- `MOCK_2/` - 0 subfolders, 0 files
- `MOCK_20072019/` - 0 subfolders, 0 files
- `MOCK_21092019/` - 3 subfolders, 0 files
  - `CD/` - 0 files
  - `CM/` - 0 files
  - `FO/` - 0 files
- `MOCK_22062019/` - 0 subfolders, 0 files
- `MOCK_28092019/` - 0 subfolders, 0 files
- `MOCK_29062019/` - 0 subfolders, 0 files
- `MSE/` - 0 subfolders, 0 files
- `Margins/` - 0 subfolders, 0 files
- `Marketplace/` - 0 subfolders, 0 files
- `Membership/` - 0 subfolders, 0 files
- `Mock_08NOV2020/` - 0 subfolders, 0 files
- `Multiplier/` - 0 subfolders, 0 files
- `NA_Analysis_tool/` - 0 subfolders, 0 files
- `NCMSSetup_419_5Jul2024/` - 0 subfolders, 0 files
- `NCMSSetup_420_20Sep2024/` - 0 subfolders, 1 files
- `NCMSSetup_421_26Jun2025/` - 0 subfolders, 0 files
- `NEAT921/` - 0 subfolders, 0 files
- `NEAT924/` - 0 subfolders, 0 files
- `NEAT928/` - 0 subfolders, 0 files
- `NEAT929/` - 0 subfolders, 0 files
- `NEAT930/` - 0 subfolders, 0 files
- `NEAT931/` - 0 subfolders, 0 files
- `NEAT932/` - 0 subfolders, 0 files
- `NEAT933/` - 0 subfolders, 0 files
- `NEAT934/` - 0 subfolders, 0 files
- `NEAT935/` - 0 subfolders, 0 files
- `NEAT936/` - 0 subfolders, 0 files
- `NEAT937/` - 0 subfolders, 0 files
- `NEAT938/` - 0 subfolders, 0 files
- `NEAT939/` - 0 subfolders, 0 files
- `NEAT940/` - 0 subfolders, 0 files
- `NEAT941/` - 0 subfolders, 0 files
- `NEAT942/` - 0 subfolders, 0 files
- `NEATPLUS708/` - 0 subfolders, 0 files
- `NEATPLUS732/` - 0 subfolders, 0 files
- `NEATPlus707/` - 0 subfolders, 0 files
- `NEATPlus713/` - 0 subfolders, 0 files
- `NEATPlus718/` - 0 subfolders, 0 files
- `NEATPlus719/` - 0 subfolders, 0 files
- `NEATPlus720/` - 0 subfolders, 0 files
- `NEATPlus721/` - 0 subfolders, 0 files
- `NEATPlus722/` - 0 subfolders, 0 files
- `NEATPlus723/` - 0 subfolders, 0 files
- `NEATPlus724/` - 0 subfolders, 0 files
- `NEATPlus725/` - 0 subfolders, 0 files
- `NEATPlus726/` - 0 subfolders, 0 files
- `NEATPlus727/` - 0 subfolders, 0 files
- `NEATPlus728/` - 0 subfolders, 0 files
- `NEATPlus729/` - 0 subfolders, 0 files
- `NEATPlus730/` - 0 subfolders, 0 files
- `NEATPlus731/` - 0 subfolders, 0 files
- `NEATPlus733/` - 0 subfolders, 0 files
- `NEATPlus734/` - 0 subfolders, 0 files
- `NEATPlus735/` - 0 subfolders, 0 files
- `NEATPlus736/` - 0 subfolders, 0 files
- `NEATPlus737/` - 0 subfolders, 0 files
- `NEATPlus738/` - 0 subfolders, 0 files
- `NEATPlus739/` - 0 subfolders, 0 files
- `NEATPlus740/` - 0 subfolders, 0 files
- `NEATPlus741/` - 0 subfolders, 0 files
- `NEATPlus742/` - 0 subfolders, 0 files
- `NEATPlus743/` - 0 subfolders, 0 files
- `NEATPlus744/` - 0 subfolders, 0 files
- `NEATPlus745/` - 0 subfolders, 0 files
- `NEATPlus746/` - 0 subfolders, 0 files
- `NEATPlus747/` - 0 subfolders, 0 files
- `NEATPlus748/` - 0 subfolders, 0 files
- `NEATPlus749/` - 0 subfolders, 0 files
- `NEATPlus750/` - 0 subfolders, 0 files
- `NEATPlus751/` - 0 subfolders, 0 files
- `NEATPlus752/` - 0 subfolders, 0 files
- `NEATPlus753/` - 0 subfolders, 0 files
- `NEATPlus754/` - 0 subfolders, 0 files
- `NEATPlus755/` - 0 subfolders, 0 files
- `NEATPlus756/` - 0 subfolders, 0 files
- `NEATPlus757/` - 0 subfolders, 0 files
- `NEATPlus758/` - 0 subfolders, 0 files
- `NEATPlus759/` - 0 subfolders, 0 files
- `NEATPlus760/` - 0 subfolders, 0 files
- `NEATPlus761/` - 0 subfolders, 0 files
- `NEATPlus762/` - 0 subfolders, 0 files
- `NEATPlus763/` - 0 subfolders, 0 files
- `NEATPlus764/` - 0 subfolders, 0 files
- `NEATPlus765/` - 0 subfolders, 0 files
- `NEATPlus766/` - 0 subfolders, 0 files
- `NEATPlus767/` - 0 subfolders, 0 files
- `NEATPlus768/` - 0 subfolders, 0 files
- `NEATPlus769/` - 0 subfolders, 0 files
- `NEATPlus770/` - 0 subfolders, 0 files
- `NEATPlus771/` - 0 subfolders, 0 files
- `NEATPlus772/` - 0 subfolders, 0 files
- `NEATPlus773/` - 0 subfolders, 0 files
- `NEATPlus774/` - 0 subfolders, 0 files
- `NEATPlus775/` - 0 subfolders, 0 files
- `NEATPlus776/` - 0 subfolders, 0 files
- `NEATPlus777/` - 0 subfolders, 0 files
- `NEATPlus778/` - 0 subfolders, 0 files
- `NEATPlus779/` - 0 subfolders, 0 files
- `NEATPlus780/` - 0 subfolders, 0 files
- `NEATPlus781/` - 0 subfolders, 0 files
- `NEATPlus782/` - 0 subfolders, 0 files
- `NEATPlus783/` - 0 subfolders, 0 files
- `NEATPlus784/` - 0 subfolders, 0 files
- `NEATPlus785/` - 0 subfolders, 0 files
- `NLABS/` - 0 subfolders, 0 files
- `NOW/` - 0 subfolders, 0 files
- `Ncfm/` - 0 subfolders, 0 files
- `NeatAdapter/` - 0 subfolders, 0 files
- `OFS/` - 0 subfolders, 0 files
- `OTC/` - 2 subfolders, 0 files
  - `WIN311/` - 0 files
  - `WINNT/` - 0 files
- `SOLACE_API/` - 0 subfolders, 0 files
- `Simulated Env/` - 0 subfolders, 0 files
- `Simulated_Environment/` - 0 subfolders, 0 files
- `Surveillance/` - 0 subfolders, 0 files
- `TAP Analysis/` - 0 subfolders, 0 files
- `TAP Analysis_Old/` - 0 subfolders, 0 files
- `TAP2.1/` - 0 subfolders, 0 files
- `TAP3.1/` - 0 subfolders, 0 files
- `TAP3.1.1/` - 0 subfolders, 0 files
- `TAP4.0.18/` - 0 subfolders, 0 files
- `TAP4.0.20/` - 0 subfolders, 0 files
- `TAPforFIX5.0.7/` - 0 subfolders, 0 files
- `TAPforFIX5.0.8/` - 0 subfolders, 0 files
- `TAPforFIX5.0.9/` - 0 subfolders, 0 files
- `TBT_Linux/` - 0 subfolders, 0 files
- `TBT_Windows/` - 0 subfolders, 0 files
- `Test_Environment/` - 0 subfolders, 0 files
- `Trimmed NNF TAP/` - 0 subfolders, 0 files
- `UCIMARCH2002/` - 0 subfolders, 0 files
- `UCIapplication/` - 0 subfolders, 0 files
- `UDP4/` - 0 subfolders, 0 files
- `UDP401/` - 0 subfolders, 0 files
- `UDP402/` - 0 subfolders, 0 files
- `WDMAnnouncements/` - 0 subfolders, 0 files
- `WDMResults/` - 0 subfolders, 0 files
- `WindowsDll/` - 0 subfolders, 0 files
- `auction/` - 0 subfolders, 957 files
- `bhavcopy/` - 0 subfolders, 0 files
- `categoryforvar/` - 0 subfolders, 0 files
- `clearing/` - 0 subfolders, 0 files
- `clearingreports/` - 0 subfolders, 0 files
- `cmmkt/` - 0 subfolders, 0 files
- `corporateactions/` - 0 subfolders, 0 files
- `corporateannouncements/` - 0 subfolders, 0 files
- `digi_sign/` - 0 subfolders, 0 files
- `faocommon/` - 0 subfolders, 0 files
- `ipmigration/` - 0 subfolders, 0 files
- `lpm/` - 0 subfolders, 0 files
- `mfsstemp/` - 0 subfolders, 0 files
- `ncmscm_uat_setup/` - 0 subfolders, 0 files
- `ncmscmexe_version_4.2.1/` - 0 subfolders, 0 files
- `notestoaccounts/` - 0 subfolders, 0 files
- `ntneat/` - 0 subfolders, 0 files
- `rdm/` - 0 subfolders, 0 files
- `slbmtemp/` - 0 subfolders, 0 files
- `steady state_4.1.4/` - 0 subfolders, 0 files
- `steady state_4.1.5/` - 0 subfolders, 0 files
- `tbt_masters/` - 0 subfolders, 0 files
- `varrate/` - 0 subfolders, 0 files
- `wap/` - 0 subfolders, 0 files

**Sample Files in Root** (showing 10 of 2921):

- `CB_Bhavcopy08122023.CSV` (0 B)
- `CB_Bhavcopy15122023.CSV` (0 B)
- `CB_OL_23-NOV-2023.csv` (0 B)
- `Red_Flag_List_15122023063235.csv` (0 B)
- `Breach_List_24112023064126.csv` (0 B)
- `CB_Bhavcopy22122023.CSV` (0 B)
- `Red_Flag_List_24112023064126.csv` (0 B)
- `SEC_OL_22-DEC-2023.csv` (0 B)
- `CB_Bhavcopy24112023.CSV` (0 B)
- `Red_Flag_List_21122023002442.csv` (0 B)

## 📋 Detailed Request Log

| Endpoint | Segment | Path | Duration | Header Wait | Body Read | Status | Size | Items | Error |
|----------|---------|------|----------|-------------|-----------|--------|------|-------|-------|
| login |  | / | 268.4452ms | 0s | 0s | 200 | 391 B | 0 | ✅ |
| content | FO | / | 288.4669ms | 251.8523ms | 36.6146ms | 200 | 733.32 KB | 6541 | ✅ |
| content | FO | WindowsDll | 162.5923ms | 162.5923ms | 0s | 200 | 117 B | 0 | ✅ |
| content | FO | Encryption_CA_Certificate | 184.3582ms | 184.3582ms | 0s | 200 | 511 B | 3 | ✅ |
| content | FO | Encryption_CA_Certificate/2024_Certificate | 146.0166ms | 146.0166ms | 0s | 200 | 264 B | 1 | ✅ |
| content | FO | Encryption_CA_Certificate/2025_Certificate | 129.1033ms | 129.1033ms | 0s | 200 | 264 B | 1 | ✅ |
| content | FO | Commodity_Mock_01Sep18 | 138.4917ms | 138.4917ms | 0s | 200 | 117 B | 0 | ✅ |
| content | FO | IntegratedTAP | 155.6328ms | 155.6328ms | 0s | 200 | 443 B | 3 | ✅ |
| content | FO | IntegratedTAP/Windows | 154.9027ms | 154.9027ms | 0s | 200 | 117 B | 0 | ✅ |
| content | FO | IntegratedTAP/FIX | 151.5852ms | 151.5852ms | 0s | 200 | 117 B | 0 | ✅ |
| content | FO | IntegratedTAP/Linux | 130.1295ms | 129.6274ms | 502.1µs | 200 | 117 B | 0 | ✅ |
| content | FO | Ver936 | 141.7883ms | 141.2839ms | 504.4µs | 200 | 117 B | 0 | ✅ |
| content | FO | mock | 141.7652ms | 141.7652ms | 0s | 200 | 117 B | 0 | ✅ |
| content | FO | neatplus782 | 149.5418ms | 149.5418ms | 0s | 404 | 117 B | 0 | ❌ |
| content | FO | Ver941 | 144.0599ms | 144.0599ms | 0s | 200 | 117 B | 0 | ✅ |
| content | FO | HelpDesk | 141.3017ms | 141.3017ms | 0s | 200 | 117 B | 0 | ✅ |
| content | FO | TAP Analysis_Old | 159.8476ms | 159.8476ms | 0s | 200 | 342 B | 2 | ✅ |
| content | FO | TAP Analysis_Old/Linux | 135.2124ms | 135.2124ms | 0s | 200 | 117 B | 0 | ✅ |
| content | FO | TAP Analysis_Old/Windows | 369.1896ms | 369.1896ms | 0s | 200 | 117 B | 0 | ✅ |
| content | CM | / | 209.7781ms | 204.7504ms | 5.0277ms | 200 | 343.73 KB | 3112 | ✅ |
| content | CM | SOLACE_API | 193.1184ms | 192.5707ms | 547.7µs | 200 | 117 B | 0 | ✅ |
| content | CM | Grouping | 203.7823ms | 203.2667ms | 515.6µs | 200 | 57.25 KB | 424 | ✅ |
| content | CM | auction | 179.0198ms | 178.5294ms | 490.4µs | 200 | 108.18 KB | 957 | ✅ |
| content | CM | NEAT932 | 145.5318ms | 145.5318ms | 0s | 200 | 117 B | 0 | ✅ |
| content | CM | NEAT941 | 155.798ms | 155.798ms | 0s | 200 | 117 B | 0 | ✅ |
| content | CM | MOCK_21092019 | 146.8074ms | 146.8074ms | 0s | 200 | 434 B | 3 | ✅ |
| content | CM | MOCK_21092019/CD | 197.6602ms | 197.6602ms | 0s | 200 | 117 B | 0 | ✅ |
| content | CM | MOCK_21092019/CM | 148.5991ms | 148.5991ms | 0s | 200 | 117 B | 0 | ✅ |
| content | CM | MOCK_21092019/FO | 145.7365ms | 145.2334ms | 503.1µs | 200 | 117 B | 0 | ✅ |
| content | CM | NEAT934 | 152.0675ms | 151.5528ms | 514.7µs | 200 | 117 B | 0 | ✅ |
| content | CM | OTC | 165.1648ms | 164.656ms | 508.8µs | 200 | 315 B | 2 | ✅ |
| content | CM | OTC/WIN311 | 156.1936ms | 156.1936ms | 0s | 200 | 117 B | 0 | ✅ |
| content | CM | OTC/WINNT | 163.1858ms | 163.1858ms | 0s | 200 | 117 B | 0 | ✅ |
| content | CM | NCMSSetup_420_20Sep2024 | 155.0349ms | 155.0349ms | 0s | 200 | 241 B | 1 | ✅ |
| content | CM | Feedback | 10.6796268s | 10.6796268s | 0s | 200 | 117 B | 0 | ✅ |
| content | CD | / | 78.2491ms | 78.2491ms | 0s | 401 | 120 B | 0 | ❌ |
| content | IRD | / | 79.2544ms | 79.2544ms | 0s | 401 | 120 B | 0 | ❌ |
| content | MFSS | / | 82.3494ms | 82.3494ms | 0s | 401 | 120 B | 0 | ❌ |
| content | SLBM | / | 84.5809ms | 84.5809ms | 0s | 401 | 120 B | 0 | ❌ |
| content | SME | / | 83.0295ms | 83.0295ms | 0s | 401 | 120 B | 0 | ❌ |
