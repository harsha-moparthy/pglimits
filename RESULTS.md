# pglimits results

Generated from `results/*.json`.

## fts

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| elasticsearch | workers=4 | 54934 | 1831 | 2.00 | 2.98 | 5.99 | 14.13 | 158.8 | 0 |  |
| elasticsearch | workers=16 | 219069 | 7302 | 2.00 | 3.08 | 5.55 | 18.21 | 158.7 | 0 |  |
| elasticsearch | workers=32 | 106954 | 3565 | 5.24 | 17.83 | 55.59 | 190.11 | 595.2 | 0 |  |
| postgres | rate_qps=0 workers=4 | 130901 | 4363 | 0.81 | 1.41 | 2.38 | 5.61 | 17.3 | 0 |  |
| postgres | rate_qps=0 workers=16 | 347551 | 11585 | 1.23 | 2.21 | 3.71 | 7.03 | 33.9 | 0 |  |
| postgres | rate_qps=0 workers=32 | 376792 | 12560 | 2.06 | 4.30 | 9.63 | 27.69 | 389.1 | 0 |  |

## mixed_fts

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 1.51 | 2.76 | 18.03 | 184.28 | 248.9 | 0 | phase=solo |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 1.20 | 2.98 | 10.03 | 64.16 | 126.8 | 0 | phase=under_queue_churn |
| postgres | rate_qps=500 workers=32 | 22498 | 500 | 1.79 | 3.89 | 11.82 | 47.83 | 129.9 | 0 | phase=solo |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 4.61 | 47.22 | 182.58 | 349.49 | 619.2 | 0 | phase=under_queue_churn |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 1.50 | 5.27 | 33.88 | 87.21 | 125.9 | 0 | phase=solo |
| postgres | rate_qps=500 workers=32 | 22499 | 500 | 1.98 | 5.21 | 47.89 | 145.59 | 260.7 | 0 | phase=under_queue_churn |

## mixed_fts_bgqueue

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 1045340 | 17422 | 6702.50 | 10861.37 | 12365.06 | 12417.27 | 12427.6 | 0 | phase=background_churn_during_fts produced=1.29996e+06 backlog_at_end=254700 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 484800 | 8080 | 4236.62 | 9604.13 | 10680.31 | 10788.90 | 10851.1 | 0 | phase=background_churn_during_fts produced=552200 backlog_at_end=67480 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 863880 | 14398 | 2198.63 | 6899.54 | 8546.99 | 9249.27 | 9262.3 | 0 | phase=background_churn_during_fts produced=1.00176e+06 backlog_at_end=137960 |

## mixed_pubsub

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 413516 | 9189 | 1.08 | 3.07 | 10.50 | 35.46 | 186.0 | 0 | phase=solo published=41352 expected_deliveries=413520 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 337877 | 7508 | 1.83 | 7.08 | 31.73 | 75.63 | 148.9 | 0 | phase=under_queue_churn published=33788 expected_deliveries=337880 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 443830 | 9863 | 0.79 | 1.34 | 2.54 | 10.51 | 69.2 | 0 | phase=solo published=44383 expected_deliveries=443830 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 400850 | 8908 | 1.42 | 3.75 | 10.04 | 23.09 | 91.1 | 0 | phase=under_queue_churn published=40085 expected_deliveries=400850 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 359206 | 7982 | 1.72 | 5.52 | 13.46 | 34.62 | 116.7 | 0 | phase=solo published=35921 expected_deliveries=359210 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=1000 publishers=2 subscribers=10 | 230929 | 5132 | 2.60 | 10.40 | 49.68 | 129.98 | 266.2 | 0 | phase=under_queue_churn published=23093 expected_deliveries=230930 |

## mixed_pubsub_bgqueue

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 590280 | 9838 | 1976.09 | 6270.85 | 6470.53 | 6514.60 | 6554.5 | 0 | phase=background_churn_during_pubsub produced=652560 backlog_at_end=62360 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 857680 | 14295 | 5468.93 | 9387.38 | 13539.04 | 13635.45 | 13681.4 | 0 | phase=background_churn_during_pubsub produced=1.03458e+06 backlog_at_end=176980 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 392760 | 6546 | 2296.70 | 6593.73 | 8285.56 | 8361.80 | 8404.1 | 0 | phase=background_churn_during_pubsub produced=426160 backlog_at_end=33480 |

## mixed_vector

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | ef_search=64 rate_qps=400 workers=32 | 17997 | 400 | 7.15 | 45.46 | 162.21 | 261.37 | 364.6 | 0 | phase=solo recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17540 | 390 | 3.62 | 396.02 | 2674.09 | 2774.59 | 2799.4 | 0 | phase=under_queue_churn recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17998 | 400 | 3.84 | 6.60 | 16.43 | 44.62 | 100.5 | 0 | phase=solo recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17998 | 400 | 6.15 | 40.13 | 246.10 | 405.83 | 663.6 | 0 | phase=under_queue_churn recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17999 | 400 | 3.74 | 6.78 | 38.39 | 98.75 | 161.7 | 0 | phase=solo recall_at_10=0.893 |
| postgres | ef_search=64 rate_qps=400 workers=32 | 17999 | 400 | 5.60 | 124.12 | 461.64 | 645.16 | 750.6 | 0 | phase=under_queue_churn recall_at_10=0.893 |

## mixed_vector_bgqueue

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 850680 | 14178 | 2358.54 | 8037.88 | 9333.91 | 9673.01 | 9705.7 | 0 | phase=background_churn_during_vector produced=973940 backlog_at_end=123300 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 470860 | 7848 | 3001.21 | 7052.66 | 8576.36 | 8835.36 | 8861.8 | 0 | phase=background_churn_during_vector produced=509440 backlog_at_end=38660 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 304340 | 5072 | 3664.61 | 8788.94 | 12894.80 | 13113.75 | 13129.7 | 0 | phase=background_churn_during_vector produced=336120 backlog_at_end=31860 |

## pubsub

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | payload_bytes=64 publish_rate_msgs_sec=2000 publishers=16 subscribers=10 | 386251 | 19313 | 1.01 | 3.14 | 13.95 | 46.18 | 305.3 | 0 | published=38625 expected_deliveries=386250 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=5000 publishers=16 subscribers=10 | 545101 | 27255 | 3.98 | 12.98 | 36.67 | 104.83 | 160.1 | 0 | published=54512 expected_deliveries=545120 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=10000 publishers=16 subscribers=10 | 1485460 | 74273 | 1.54 | 2.99 | 7.16 | 18.59 | 75.4 | 0 | published=148547 expected_deliveries=1.48547e+06 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=20000 publishers=16 subscribers=10 | 1620742 | 81037 | 1.84 | 3.04 | 5.30 | 12.88 | 44.6 | 0 | published=162077 expected_deliveries=1.62077e+06 |
| postgres | payload_bytes=64 publish_rate_msgs_sec=5000 publishers=16 subscribers=10 | 996813 | 49841 | 0.56 | 0.75 | 1.03 | 2.07 | 8.3 | 0 | published=99681 expected_deliveries=996810 |
| redis | payload_bytes=64 publish_rate_msgs_sec=500 publishers=16 subscribers=10 | 97590 | 4880 | 1.04 | 2.54 | 19.38 | 42.59 | 56.3 | 0 | published=9759 expected_deliveries=97590 |
| redis | payload_bytes=64 publish_rate_msgs_sec=2000 publishers=16 subscribers=10 | 377790 | 18890 | 1.88 | 5.64 | 14.10 | 24.15 | 48.7 | 0 | published=37795 expected_deliveries=377950 |
| redis | payload_bytes=64 publish_rate_msgs_sec=5000 publishers=16 subscribers=10 | 896270 | 44814 | 1.14 | 3.43 | 7.91 | 17.30 | 31.3 | 0 | published=89631 expected_deliveries=896310 |
| redis | payload_bytes=64 publish_rate_msgs_sec=10000 publishers=16 subscribers=10 | 1385070 | 69254 | 1.46 | 3.72 | 8.86 | 19.10 | 61.9 | 0 | published=138518 expected_deliveries=1.38518e+06 |
| redis | payload_bytes=64 publish_rate_msgs_sec=20000 publishers=16 subscribers=10 | 2846198 | 142310 | 1.04 | 1.57 | 2.37 | 5.40 | 13.6 | 0 | published=284637 expected_deliveries=2.84637e+06 |

## queue

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 1020860 | 22686 | 5082.37 | 11071.27 | 15648.72 | 15727.52 | 15734.4 | 0 | produced=1.36088e+06 backlog_at_end=340100 |
| postgres | consumer_batch=20 consumers=16 mode=twophase payload_bytes=200 producer_batch=20 producers=8 rate_jobs_sec=0 | 1377560 | 30612 | 8100.41 | 13853.57 | 14885.22 | 15242.67 | 15284.4 | 0 | produced=1.9668e+06 backlog_at_end=589400 |
| postgres | consumer_batch=20 consumers=16 mode=delete payload_bytes=200 producer_batch=20 producers=8 rate_jobs_sec=0 | 1839120 | 40869 | 6.15 | 11.81 | 25.36 | 47.57 | 660.0 | 0 | produced=1.8393e+06 backlog_at_end=160 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224920 | 4998 | 2.47 | 3.93 | 14.43 | 24.28 | 35.8 | 0 | produced=224920 backlog_at_end=0 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 195680 | 4348 | 13.97 | 26.87 | 116.82 | 677.47 | 769.5 | 0 | produced=195740 backlog_at_end=80 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224980 | 5000 | 1.67 | 2.84 | 4.59 | 11.20 | 19.9 | 0 | produced=224980 backlog_at_end=0 |
| postgres | consumer_batch=20 consumers=8 mode=twophase payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224980 | 5000 | 1.82 | 3.02 | 5.05 | 12.00 | 16.7 | 0 | produced=224980 backlog_at_end=0 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=0 | 187415 | 4165 | 19041.03 | 38987.24 | 42572.18 | 42873.10 | 42909.7 | 0 | produced=3.6188e+06 backlog_at_end=3.431385e+06 |
| redis | consumers=16 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=8 rate_jobs_sec=0 | 305071 | 6779 | 19942.00 | 38253.13 | 42264.87 | 42661.76 | 42708.6 | 0 | produced=5.95924e+06 backlog_at_end=5.654169e+06 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224875 | 4997 | 3.25 | 62.22 | 295.91 | 328.92 | 331.8 | 0 | produced=224900 backlog_at_end=25 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224380 | 4986 | 3.43 | 411.59 | 469.42 | 491.60 | 498.7 | 0 | produced=224820 backlog_at_end=440 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224980 | 5000 | 1.28 | 2.16 | 2.33 | 2.62 | 11.0 | 0 | produced=224980 backlog_at_end=0 |
| redis | consumers=8 pattern=BLMOVE+LREM ack payload_bytes=200 producer_batch=20 producers=4 rate_jobs_sec=5000 | 224980 | 5000 | 1.30 | 2.19 | 2.43 | 3.44 | 7.3 | 0 | produced=224980 backlog_at_end=0 |

## vector

| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| postgres | ef_search=40 rate_qps=0 workers=16 | 100161 | 3339 | 4.18 | 7.34 | 14.83 | 52.92 | 294.6 | 0 | recall_at_10=0.819 |
| postgres | ef_search=64 rate_qps=0 workers=16 | 89746 | 2992 | 4.81 | 8.58 | 14.66 | 27.57 | 72.0 | 0 | recall_at_10=0.893 |
| postgres | ef_search=128 rate_qps=0 workers=16 | 59873 | 1996 | 6.22 | 10.93 | 46.71 | 268.56 | 631.1 | 0 | recall_at_10=0.949 |
| qdrant | hnsw_ef=40 workers=16 | 33239 | 1108 | 8.92 | 26.57 | 102.60 | 251.39 | 584.1 | 0 | recall_at_10=0.968 |
| qdrant | hnsw_ef=64 workers=16 | 64503 | 2150 | 6.11 | 12.44 | 26.16 | 82.38 | 192.1 | 0 | recall_at_10=0.987 |
| qdrant | hnsw_ef=128 workers=16 | 68959 | 2299 | 6.12 | 11.06 | 20.02 | 34.96 | 76.1 | 0 | recall_at_10=0.994 |
