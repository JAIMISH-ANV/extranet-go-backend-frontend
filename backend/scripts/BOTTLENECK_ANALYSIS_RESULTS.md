# NSE Extranet API Bottleneck Analysis - Detailed Results

**Generated:** 2025-11-10 17:48:27

## All Test Results

| Test Name | Segment | Folder Path | File Name | Attempt | Status | Duration | Size | Items | Error |
|-----------|---------|-------------|-----------|---------|--------|----------|------|-------|-------|
| ListFiles | CM | Feedback |  | 1 | ✅ | 256.0539ms | 117 | 0 |  |
| ListFiles | CM | Feedback |  | 2 | ✅ | 158.0869ms | 117 | 0 |  |
| ListFiles | CM | Feedback |  | 3 | ✅ | 162.098ms | 117 | 0 |  |
| ListFiles | CM | Feedback |  | 4 | ✅ | 145.2953ms | 117 | 0 |  |
| ListFiles | CM | Feedback |  | 5 | ✅ | 136.0346ms | 117 | 0 |  |
| ListFiles | FO |  |  | 1 | ✅ | 290.3126ms | 533187 | 4629 |  |
| ListFiles | FO |  |  | 2 | ✅ | 281.7913ms | 750920 | 6541 |  |
| ListFiles | FO |  |  | 3 | ✅ | 262.8115ms | 750920 | 6541 |  |
| ListFiles | CM |  |  | 1 | ✅ | 229.8433ms | 516113 | 4546 |  |
| ListFiles | CM |  |  | 2 | ✅ | 227.9259ms | 516113 | 4546 |  |
| ListFiles | CM |  |  | 3 | ✅ | 198.1417ms | 351976 | 3112 |  |
| ListFiles | FO | Bhavcopy |  | 1 | ✅ | 207.1376ms | 256832 | 2159 |  |
| ListFiles | FO | Bhavcopy |  | 2 | ✅ | 188.236ms | 256832 | 2159 |  |
| ListFiles | FO | Bhavcopy |  | 3 | ✅ | 177.1783ms | 256594 | 2157 |  |
| ListFiles | CM | Grouping |  | 1 | ✅ | 237.4555ms | 55454 | 401 |  |
| ListFiles | CM | Grouping |  | 2 | ✅ | 136.3485ms | 55454 | 401 |  |
| ListFiles | CM | Grouping |  | 3 | ✅ | 158.8867ms | 58628 | 424 |  |
| ListFiles | CM | auction |  | 1 | ✅ | 155.0295ms | 110778 | 957 |  |
| ListFiles | CM | auction |  | 2 | ✅ | 151.2231ms | 110778 | 957 |  |
| ListFiles | CM | auction |  | 3 | ✅ | 163.2155ms | 111362 | 962 |  |
| Download | FO |  | SEC_OL_03-NOV-2023.csv | 1 | ✅ | 172.6924ms | 46533 | 0 |  |
| Download | FO |  | SEC_OL_03-NOV-2023.csv | 2 | ✅ | 170.9992ms | 46533 | 0 |  |
| Download | FO |  | SEC_OL_03-NOV-2023.csv | 3 | ✅ | 173.0894ms | 46533 | 0 |  |
| Download | FO |  | NSE_FO_spdcontract_06112023.csv.gz | 1 | ✅ | 142.7061ms | 10598 | 0 |  |
| Download | FO |  | NSE_FO_spdcontract_06112023.csv.gz | 2 | ✅ | 138.9003ms | 10598 | 0 |  |
| Download | FO |  | NSE_FO_spdcontract_06112023.csv.gz | 3 | ✅ | 136.4504ms | 10598 | 0 |  |
| Download | FO |  | qtyfreeze.xls | 1 | ❌ | 2m0.0017654s | 0 | 0 | Get "https://www.connect2nse.com/extranet-api/common/file/download/2.0?segment=FO&folderPath=&filename=qtyfreeze.xls": context deadline exceeded (Client.Timeout exceeded while awaiting headers) |
| Download | FO |  | qtyfreeze.xls | 2 | ✅ | 237.0841ms | 39936 | 0 |  |
| Download | FO |  | qtyfreeze.xls | 3 | ✅ | 277.4017ms | 39936 | 0 |  |
| Download | FO |  | contract.txt | 1 | ✅ | 4.5227682s | 22745274 | 0 |  |
| Download | FO |  | contract.txt | 2 | ✅ | 4.2222566s | 22745274 | 0 |  |
| Download | FO |  | contract.txt | 3 | ✅ | 4.2805807s | 22745274 | 0 |  |
| Download | FO | Test_Environment/Master_Files | fo_token_location_file.csv | 1 | ❌ | 131.0608ms | 117 | 0 | HTTP 404 |
| Download | FO | Test_Environment/Master_Files | fo_token_location_file.csv | 2 | ❌ | 137.0655ms | 117 | 0 | HTTP 404 |
| Download | FO | Test_Environment/Master_Files | fo_token_location_file.csv | 3 | ❌ | 79.1738ms | 120 | 0 | HTTP 401 |

## Timestamps

1. 17:45:48 - CM/Feedback - 256.0539ms
2. 17:45:49 - CM/Feedback - 158.0869ms
3. 17:45:50 - CM/Feedback - 162.098ms
4. 17:45:51 - CM/Feedback - 145.2953ms
5. 17:45:52 - CM/Feedback - 136.0346ms
6. 17:45:54 - FO/ - 290.3126ms
7. 17:45:54 - FO/ - 281.7913ms
8. 17:45:55 - FO/ - 262.8115ms
9. 17:45:56 - CM/ - 229.8433ms
10. 17:45:57 - CM/ - 227.9259ms
11. 17:45:57 - CM/ - 198.1417ms
12. 17:45:58 - FO/Bhavcopy - 207.1376ms
13. 17:45:59 - FO/Bhavcopy - 188.236ms
14. 17:46:00 - FO/Bhavcopy - 177.1783ms
15. 17:46:00 - CM/Grouping - 237.4555ms
16. 17:46:01 - CM/Grouping - 136.3485ms
17. 17:46:02 - CM/Grouping - 158.8867ms
18. 17:46:02 - CM/auction - 155.0295ms
19. 17:46:03 - CM/auction - 151.2231ms
20. 17:46:04 - CM/auction - 163.2155ms
21. 17:46:05 - FO/ - 172.6924ms
22. 17:46:05 - FO/ - 170.9992ms
23. 17:46:06 - FO/ - 173.0894ms
24. 17:46:07 - FO/ - 142.7061ms
25. 17:46:07 - FO/ - 138.9003ms
26. 17:46:08 - FO/ - 136.4504ms
27. 17:46:08 - FO/ - 2m0.0017654s
28. 17:48:09 - FO/ - 237.0841ms
29. 17:48:10 - FO/ - 277.4017ms
30. 17:48:10 - FO/ - 4.5227682s
31. 17:48:15 - FO/ - 4.2222566s
32. 17:48:20 - FO/ - 4.2805807s
33. 17:48:25 - FO/Test_Environment/Master_Files - 131.0608ms
34. 17:48:26 - FO/Test_Environment/Master_Files - 137.0655ms
35. 17:48:26 - FO/Test_Environment/Master_Files - 79.1738ms
