# Random Timeout Deep Analysis - Detailed Results

**Generated:** 2025-11-10 18:40:41

## Executive Summary

| Metric | Value |
|--------|-------|
| Total Requests | 96 |
| Successful | 92 (95.8%) |
| Timeouts | 4 (4.2%) |
| Other Failures | 0 |

## Per-File Timeout Patterns

### qtyfreeze.xls

- **Total Attempts:** 39
- **Success Rate:** 97.4% (38/39)
- **Timeout Rate:** 2.6% (1/39)
- **Avg Success Duration:** 150.453313ms
- **Avg Timeout Duration:** 2m0.0003283s
- **Timeout Occurred At:** [18:30:11]

### SEC_OL_03-NOV-2023.csv

- **Total Attempts:** 37
- **Success Rate:** 94.6% (35/37)
- **Timeout Rate:** 5.4% (2/37)
- **Avg Success Duration:** 155.862074ms
- **Avg Timeout Duration:** 2m0.0010187s
- **Timeout Occurred At:** [18:36:19 18:38:22]

### NSE_FO_spdcontract_06112023.csv.gz

- **Total Attempts:** 10
- **Success Rate:** 100.0% (10/10)
- **Timeout Rate:** 0.0% (0/10)
- **Avg Success Duration:** 182.188375ms

### contract.txt

- **Total Attempts:** 10
- **Success Rate:** 90.0% (9/10)
- **Timeout Rate:** 10.0% (1/10)
- **Avg Success Duration:** 4.496988737s
- **Avg Timeout Duration:** 2m0.002157s
- **Timeout Occurred At:** [18:33:19]

## Detailed Request Log

| # | Test Type | File | Attempt | Time | Duration | Size | Status | Error |
|---|-----------|------|---------|------|----------|------|--------|-------|
| 1 | Download | qtyfreeze.xls | 1 | 18:30:04 | 659.0953ms | 39936 | ✅ |  |
| 2 | Download | qtyfreeze.xls | 2 | 18:30:06 | 180.6869ms | 39936 | ✅ |  |
| 3 | Download | qtyfreeze.xls | 3 | 18:30:09 | 442.7871ms | 39936 | ✅ |  |
| 4 | Download | qtyfreeze.xls | 4 | 18:30:11 | 2m0.0003283s | 0 | ❌ | TIMEOUT: Get "https://www.connect2nse.com/extra... |
| 5 | Download | qtyfreeze.xls | 5 | 18:32:13 | 264.2129ms | 39936 | ✅ |  |
| 6 | Download | qtyfreeze.xls | 6 | 18:32:15 | 179.6724ms | 39936 | ✅ |  |
| 7 | Download | qtyfreeze.xls | 7 | 18:32:17 | 144.8009ms | 39936 | ✅ |  |
| 8 | Download | qtyfreeze.xls | 8 | 18:32:20 | 139.77ms | 39936 | ✅ |  |
| 9 | Download | qtyfreeze.xls | 9 | 18:32:22 | 155.9813ms | 39936 | ✅ |  |
| 10 | Download | qtyfreeze.xls | 10 | 18:32:24 | 157.4865ms | 39936 | ✅ |  |
| 11 | Download | qtyfreeze.xls | 11 | 18:32:26 | 188.8022ms | 39936 | ✅ |  |
| 12 | Download | qtyfreeze.xls | 12 | 18:32:28 | 1.4816968s | 39936 | ✅ |  |
| 13 | Download | qtyfreeze.xls | 13 | 18:32:32 | 238.9412ms | 39936 | ✅ |  |
| 14 | Download | qtyfreeze.xls | 14 | 18:32:34 | 171.8977ms | 39936 | ✅ |  |
| 15 | Download | qtyfreeze.xls | 15 | 18:32:36 | 149.3643ms | 39936 | ✅ |  |
| 16 | Download | qtyfreeze.xls | 16 | 18:32:38 | 210.0311ms | 39936 | ✅ |  |
| 17 | Download | qtyfreeze.xls | 17 | 18:32:41 | 221.4328ms | 39936 | ✅ |  |
| 18 | Download | qtyfreeze.xls | 18 | 18:32:43 | 142.9014ms | 39936 | ✅ |  |
| 19 | Download | qtyfreeze.xls | 19 | 18:32:45 | 136.6984ms | 39936 | ✅ |  |
| 20 | Download | qtyfreeze.xls | 20 | 18:32:47 | 407.827ms | 39936 | ✅ |  |
| 21 | Download | SEC_OL_03-NOV-2023.csv | 1 | 18:32:49 | 155.1872ms | 46533 | ✅ |  |
| 22 | Download | SEC_OL_03-NOV-2023.csv | 2 | 18:32:51 | 155.8254ms | 46533 | ✅ |  |
| 23 | Download | SEC_OL_03-NOV-2023.csv | 3 | 18:32:52 | 235.1348ms | 46533 | ✅ |  |
| 24 | Download | SEC_OL_03-NOV-2023.csv | 4 | 18:32:53 | 363.9153ms | 46533 | ✅ |  |
| 25 | Download | SEC_OL_03-NOV-2023.csv | 5 | 18:32:54 | 181.8702ms | 46533 | ✅ |  |
| 26 | Download | SEC_OL_03-NOV-2023.csv | 6 | 18:32:56 | 177.1644ms | 46533 | ✅ |  |
| 27 | Download | SEC_OL_03-NOV-2023.csv | 7 | 18:32:57 | 149.5242ms | 46533 | ✅ |  |
| 28 | Download | SEC_OL_03-NOV-2023.csv | 8 | 18:32:58 | 149.8872ms | 46533 | ✅ |  |
| 29 | Download | SEC_OL_03-NOV-2023.csv | 9 | 18:32:59 | 149.3872ms | 46533 | ✅ |  |
| 30 | Download | SEC_OL_03-NOV-2023.csv | 10 | 18:33:00 | 240.0061ms | 46533 | ✅ |  |
| 31 | Download | NSE_FO_spdcontract_06112023.csv.gz | 1 | 18:33:01 | 169.3314ms | 10598 | ✅ |  |
| 32 | Download | NSE_FO_spdcontract_06112023.csv.gz | 2 | 18:33:03 | 343.2875ms | 10598 | ✅ |  |
| 33 | Download | NSE_FO_spdcontract_06112023.csv.gz | 3 | 18:33:04 | 177.8753ms | 10598 | ✅ |  |
| 34 | Download | NSE_FO_spdcontract_06112023.csv.gz | 4 | 18:33:05 | 160.3531ms | 10598 | ✅ |  |
| 35 | Download | NSE_FO_spdcontract_06112023.csv.gz | 5 | 18:33:06 | 190.2617ms | 10598 | ✅ |  |
| 36 | Download | NSE_FO_spdcontract_06112023.csv.gz | 6 | 18:33:07 | 172.8244ms | 10598 | ✅ |  |
| 37 | Download | NSE_FO_spdcontract_06112023.csv.gz | 7 | 18:33:09 | 199.1703ms | 10598 | ✅ |  |
| 38 | Download | NSE_FO_spdcontract_06112023.csv.gz | 8 | 18:33:10 | 166.8809ms | 10598 | ✅ |  |
| 39 | Download | NSE_FO_spdcontract_06112023.csv.gz | 9 | 18:33:11 | 191.3019ms | 10598 | ✅ |  |
| 40 | Download | NSE_FO_spdcontract_06112023.csv.gz | 10 | 18:33:12 | 179.4545ms | 10598 | ✅ |  |
| 41 | Download | contract.txt | 1 | 18:33:13 | 4.3853346s | 22745274 | ✅ |  |
| 42 | Download | contract.txt | 2 | 18:33:19 | 2m0.002157s | 0 | ❌ | TIMEOUT: Get "https://www.connect2nse.com/extra... |
| 43 | Download | contract.txt | 3 | 18:35:20 | 4.4770989s | 22745274 | ✅ |  |
| 44 | Download | contract.txt | 4 | 18:35:25 | 4.2347814s | 22745274 | ✅ |  |
| 45 | Download | contract.txt | 5 | 18:35:30 | 4.9068513s | 22745274 | ✅ |  |
| 46 | Download | contract.txt | 6 | 18:35:36 | 4.369942s | 22745274 | ✅ |  |
| 47 | Download | contract.txt | 7 | 18:35:42 | 4.6719698s | 22745274 | ✅ |  |
| 48 | Download | contract.txt | 8 | 18:35:47 | 4.327688s | 22745274 | ✅ |  |
| 49 | Download | contract.txt | 9 | 18:35:53 | 4.4407185s | 22745274 | ✅ |  |
| 50 | Download | contract.txt | 10 | 18:35:58 | 4.5458333s | 22745274 | ✅ |  |
| 51 | Download | qtyfreeze.xls | 1 | 18:36:04 | 244.7478ms | 39936 | ✅ |  |
| 52 | Download | qtyfreeze.xls | 2 | 18:36:05 | 165.4339ms | 39936 | ✅ |  |
| 53 | Download | qtyfreeze.xls | 3 | 18:36:06 | 147.0473ms | 39936 | ✅ |  |
| 54 | Download | qtyfreeze.xls | 4 | 18:36:07 | 147.3566ms | 39936 | ✅ |  |
| 55 | Download | qtyfreeze.xls | 5 | 18:36:08 | 147.8013ms | 39936 | ✅ |  |
| 56 | Download | qtyfreeze.xls | 6 | 18:36:10 | 138.7899ms | 39936 | ✅ |  |
| 57 | Download | qtyfreeze.xls | 7 | 18:36:11 | 374.9767ms | 39936 | ✅ |  |
| 58 | Download | qtyfreeze.xls | 8 | 18:36:12 | 145.4974ms | 39936 | ✅ |  |
| 59 | Download | qtyfreeze.xls | 9 | 18:36:13 | 140.7209ms | 39936 | ✅ |  |
| 60 | Download | qtyfreeze.xls | 10 | 18:36:14 | 151.6087ms | 39936 | ✅ |  |
| 61 | Download | SEC_OL_03-NOV-2023.csv | 1 | 18:36:16 | 150.641ms | 46533 | ✅ |  |
| 62 | Download | SEC_OL_03-NOV-2023.csv | 2 | 18:36:16 | 245.1257ms | 46533 | ✅ |  |
| 63 | Download | SEC_OL_03-NOV-2023.csv | 1 | 18:36:19 | 229.7316ms | 46533 | ✅ |  |
| 64 | Download | SEC_OL_03-NOV-2023.csv | 2 | 18:36:19 | 174.7105ms | 46533 | ✅ |  |
| 65 | Download | SEC_OL_03-NOV-2023.csv | 3 | 18:36:19 | 249.9015ms | 46533 | ✅ |  |
| 66 | Download | SEC_OL_03-NOV-2023.csv | 4 | 18:36:19 | 2m0.001316s | 0 | ❌ | TIMEOUT: Get "https://www.connect2nse.com/extra... |
| 67 | Download | SEC_OL_03-NOV-2023.csv | 5 | 18:36:19 | 156.102ms | 46533 | ✅ |  |
| 68 | Download | SEC_OL_03-NOV-2023.csv | 1 | 18:38:22 | 263.9909ms | 46533 | ✅ |  |
| 69 | Download | SEC_OL_03-NOV-2023.csv | 2 | 18:38:22 | 236.4128ms | 46533 | ✅ |  |
| 70 | Download | SEC_OL_03-NOV-2023.csv | 3 | 18:38:22 | 238.1706ms | 46533 | ✅ |  |
| 71 | Download | SEC_OL_03-NOV-2023.csv | 4 | 18:38:22 | 222.8091ms | 46533 | ✅ |  |
| 72 | Download | SEC_OL_03-NOV-2023.csv | 5 | 18:38:22 | 2m0.0007214s | 0 | ❌ | TIMEOUT: Get "https://www.connect2nse.com/extra... |
| 73 | Download | SEC_OL_03-NOV-2023.csv | 6 | 18:38:22 | 254.2215ms | 46533 | ✅ |  |
| 74 | Download | SEC_OL_03-NOV-2023.csv | 7 | 18:38:22 | 193.5219ms | 46533 | ✅ |  |
| 75 | Download | SEC_OL_03-NOV-2023.csv | 8 | 18:38:22 | 241.9406ms | 46533 | ✅ |  |
| 76 | Download | SEC_OL_03-NOV-2023.csv | 9 | 18:38:22 | 237.5012ms | 46533 | ✅ |  |
| 77 | Download | SEC_OL_03-NOV-2023.csv | 10 | 18:38:22 | 224.5276ms | 46533 | ✅ |  |
| 78 | Download | qtyfreeze.xls | 1 | 18:40:26 | 164.3985ms | 39936 | ✅ |  |
| 79 | Download | qtyfreeze.xls | 2 | 18:40:27 | 161.0113ms | 39936 | ✅ |  |
| 80 | Download | qtyfreeze.xls | 3 | 18:40:28 | 143.3845ms | 39936 | ✅ |  |
| 81 | Download | qtyfreeze.xls | 1 | 18:40:29 | 161.6637ms | 39936 | ✅ |  |
| 82 | Download | qtyfreeze.xls | 2 | 18:40:31 | 168.889ms | 39936 | ✅ |  |
| 83 | Download | qtyfreeze.xls | 3 | 18:40:32 | 159.9664ms | 39936 | ✅ |  |
| 84 | Download | qtyfreeze.xls | 1 | 18:40:36 | 165.0864ms | 39936 | ✅ |  |
| 85 | Download | qtyfreeze.xls | 2 | 18:40:37 | 143.165ms | 39936 | ✅ |  |
| 86 | Download | qtyfreeze.xls | 3 | 18:40:38 | 147.6766ms | 39936 | ✅ |  |
| 87 | Download | SEC_OL_03-NOV-2023.csv | 1 | 18:40:39 | 151.3045ms | 46533 | ✅ |  |
| 88 | Download | SEC_OL_03-NOV-2023.csv | 2 | 18:40:40 | 149.6483ms | 46533 | ✅ |  |
| 89 | Download | SEC_OL_03-NOV-2023.csv | 3 | 18:40:40 | 172.9679ms | 46533 | ✅ |  |
| 90 | Download | SEC_OL_03-NOV-2023.csv | 4 | 18:40:40 | 146.0213ms | 46533 | ✅ |  |
| 91 | Download | SEC_OL_03-NOV-2023.csv | 5 | 18:40:40 | 155.6977ms | 46533 | ✅ |  |
| 92 | Download | SEC_OL_03-NOV-2023.csv | 6 | 18:40:40 | 145.7632ms | 46533 | ✅ |  |
| 93 | Download | SEC_OL_03-NOV-2023.csv | 7 | 18:40:40 | 172.4659ms | 46533 | ✅ |  |
| 94 | Download | SEC_OL_03-NOV-2023.csv | 8 | 18:40:41 | 146.9087ms | 46533 | ✅ |  |
| 95 | Download | SEC_OL_03-NOV-2023.csv | 9 | 18:40:41 | 159.178ms | 46533 | ✅ |  |
| 96 | Download | SEC_OL_03-NOV-2023.csv | 10 | 18:40:41 | 154.9136ms | 46533 | ✅ |  |
